package executor

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/thesouldev/goboxd/internal/config"
)

const (
	outputLimitBytes = 64 * 1024
	outputTruncation = "\n[output truncated after 65536 bytes]"
)

type JailResult struct {
	Stdout          string
	Stderr          string
	Log             string
	ExitCode        int
	WallTime        time.Duration
	CPUTime         time.Duration
	TruncatedStdout bool
	TruncatedStderr bool
	TruncatedLog    bool
}

func BuildArgs(workdir string, cmd string, args []string, limits config.Limits, uid, gid int) []string {
	memMB := limits.MemoryKB / 1024
	if memMB <= 0 {
		memMB = 1
	}

	base := []string{
		"--mode", "o",
		"--chroot", "/sandbox",
		"--bindmount", fmt.Sprintf("%s:/work", workdir),
		"--cwd", "/work",
		"--uid_mapping", fmt.Sprintf("%d:%d:1", uid, uid),
		"--gid_mapping", fmt.Sprintf("%d:%d:1", gid, gid),
		"--time_limit", strconv.Itoa(limits.WallTimeS),
		"--rlimit_as", strconv.Itoa(memMB),
		"--rlimit_cpu", strconv.Itoa(limits.WallTimeS),
		"--rlimit_fsize", "16",
		"--rlimit_nproc", strconv.Itoa(limits.MaxProcesses),
		"--rlimit_core", "0",
		"--disable_proc",
		"--log_fd", "3",
		"--really_quiet",
		"--",
		cmd,
	}

	return append(base, args...)
}

func RunInJail(workdir string, cmd string, args []string, limits config.Limits, uid, gid int, stdin []byte) (*JailResult, error) {
	jailArgs := BuildArgs(workdir, cmd, args, limits, uid, gid)
	c := exec.Command("nsjail", jailArgs...)
	c.Stdin = bytes.NewReader(stdin)

	stdoutPipe, err := c.StdoutPipe()
	if err != nil {
		return nil, err
	}
	stderrPipe, err := c.StderrPipe()
	if err != nil {
		return nil, err
	}
	logR, logW, err := os.Pipe()
	if err != nil {
		return nil, err
	}
	c.ExtraFiles = []*os.File{logW}

	start := time.Now()
	if err := c.Start(); err != nil {
		_ = logR.Close()
		_ = logW.Close()
		return nil, err
	}
	_ = logW.Close()

	var wg sync.WaitGroup
	wg.Add(3)

	var stdout, stderr, logOut string
	var stdoutTr, stderrTr, logTr bool

	go func() {
		defer wg.Done()
		stdout, stdoutTr = readLimited(stdoutPipe)
	}()
	go func() {
		defer wg.Done()
		stderr, stderrTr = readLimited(stderrPipe)
	}()
	go func() {
		defer wg.Done()
		logOut, logTr = readLimited(logR)
	}()

	err = c.Wait()
	wg.Wait()
	_ = logR.Close()

	wall := time.Since(start)
	cpu := time.Duration(0)
	if c.ProcessState != nil {
		cpu = c.ProcessState.UserTime() + c.ProcessState.SystemTime()
	}

	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		} else {
			return nil, err
		}
	}

	return &JailResult{
		Stdout:          stdout,
		Stderr:          stderr,
		Log:             logOut,
		ExitCode:        exitCode,
		WallTime:        wall,
		CPUTime:         cpu,
		TruncatedStdout: stdoutTr,
		TruncatedStderr: stderrTr,
		TruncatedLog:    logTr,
	}, nil
}

func readLimited(r io.Reader) (string, bool) {
	if r == nil {
		return "", false
	}
	data, err := io.ReadAll(io.LimitReader(r, outputLimitBytes+1))
	if err != nil {
		return "", false
	}
	truncated := len(data) > outputLimitBytes
	if truncated {
		data = data[:outputLimitBytes]
		data = append(data, []byte(outputTruncation)...)
	}
	return strings.ReplaceAll(string(data), "\r\n", "\n"), truncated
}
