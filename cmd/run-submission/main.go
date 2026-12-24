// Command run-submission executes untrusted code as an unprivileged user inside
// an evaluator sandbox, isolated from the evaluator's files and output.
package main

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

const (
	unprivileged = 65534
	workDir      = "/work"
	exitRefused  = 125

	// Not defined in the syscall package.
	sysCloseRange        = 436
	closeRangeCloexec    = 4
	prSetChildSubreaper  = 36
	firstExtraDescriptor = 3
)

func main() {
	if len(os.Args) < 2 {
		refuse("usage: run-submission command [args]")
	}
	for fd := 1; fd <= 2; fd++ {
		if sharesOutput(fd) {
			refuse("stdout and stderr must be redirected, because the submission could write to the evaluator's output")
		}
	}

	// Prevent inheritance of the evaluator's file descriptors.
	if _, _, errno := syscall.RawSyscall(sysCloseRange, firstExtraDescriptor, math.MaxUint32, closeRangeCloexec); errno != 0 {
		refuse("close_range: " + errno.Error())
	}
	// Orphaned descendants are reparented to this process.
	if _, _, errno := syscall.RawSyscall(syscall.SYS_PRCTL, prSetChildSubreaper, 1, 0); errno != 0 {
		refuse("set child subreaper: " + errno.Error())
	}

	cmd := exec.Command(os.Args[1], os.Args[2:]...) //nolint:gosec,noctx
	cmd.Dir = workDir
	cmd.Env = append(os.Environ(), "HOME=/tmp")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	// The evaluator's own stdin is replaced by /dev/null.
	if !sameFile(0, 0) {
		cmd.Stdin = os.Stdin
	}
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid:     true,
		Pdeathsig:  syscall.SIGKILL,
		Credential: &syscall.Credential{Uid: unprivileged, Gid: unprivileged},
	}
	if err := cmd.Start(); err != nil {
		refuse(err.Error())
	}
	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT)
	go func() {
		<-signals
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
	}()

	err := cmd.Wait()
	killDescendants()
	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		refuse(err.Error())
	}
	status, _ := cmd.ProcessState.Sys().(syscall.WaitStatus)
	if status.Signaled() {
		os.Exit(128 + int(status.Signal()))
	}
	os.Exit(status.ExitStatus())
}

// killDescendants kills all remaining descendants. Children of a killed process
// are reparented to this process, so the scan repeats until none remain.
func killDescendants() {
	self := strconv.Itoa(os.Getpid())
	for {
		stats, _ := filepath.Glob("/proc/[0-9]*/stat")
		for _, path := range stats {
			data, err := os.ReadFile(path) //nolint:gosec
			if err != nil {
				continue
			}
			// The process name can contain spaces and parentheses.
			fields := strings.Fields(string(data[bytes.LastIndexByte(data, ')')+1:]))
			if len(fields) < 2 || fields[1] != self {
				continue
			}
			if pid, err := strconv.Atoi(filepath.Base(filepath.Dir(path))); err == nil {
				_ = syscall.Kill(pid, syscall.SIGKILL)
			}
		}
		if _, err := syscall.Wait4(-1, nil, 0, nil); errors.Is(err, syscall.ECHILD) {
			return
		}
	}
}

// sharesOutput reports whether fd refers to the evaluator's stdout or stderr.
// The evaluator is PID 1 in its sandbox.
func sharesOutput(fd int) bool {
	return sameFile(fd, 1) || sameFile(fd, 2)
}

// sameFile compares a descriptor of this process with one of the evaluator.
func sameFile(fd, evaluatorFD int) bool {
	own, err := os.Stat(fmt.Sprintf("/proc/self/fd/%d", fd))
	if err != nil {
		return false
	}
	evaluator, err := os.Stat(fmt.Sprintf("/proc/1/fd/%d", evaluatorFD))
	return err != nil || os.SameFile(own, evaluator)
}

func refuse(message string) {
	fmt.Fprintln(os.Stderr, "run-submission:", message)
	os.Exit(exitRefused)
}
