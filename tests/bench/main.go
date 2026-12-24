//go:build linux

// Command bench measures what gVisor costs compared with no sandbox, and
// checks that its limits hold. It runs in the image built by make bench.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

var (
	parallel = flag.Int("parallel", 4, "sandboxes to run at once")
	modes    = flag.String("modes", "native,gvisor", "runners to measure")
	checks   = flag.String("checks", "speed,memory,limits,services,leaks", "groups to run")
)

func main() {
	flag.Parse()
	log.SetFlags(0)
	if err := prepare(); err != nil {
		log.Fatalf("prepare: %v", err)
	}
	fmt.Printf("%s, %d CPUs, %d at once\n\n", runtime.GOARCH, runtime.NumCPU(), *parallel)

	groups := map[string]func(mode string){"speed": speed, "memory": memory, "limits": limits, "services": services}
	for _, check := range strings.Split(*checks, ",") {
		if check == "leaks" {
			leaks()
			continue
		}
		fmt.Printf("## %s\n", check)
		for _, mode := range strings.Split(*modes, ",") {
			groups[check](mode)
		}
		fmt.Println()
	}
}

func prepare() error {
	if err := delegateCgroup(); err != nil {
		return err
	}
	for _, dir := range []string{"proc", "dev"} {
		if out, err := exec.Command("mount", "--rbind", "/"+dir, filepath.Join(rootfs, dir)).CombinedOutput(); err != nil {
			return fmt.Errorf("mount %s: %w: %s", dir, err, out)
		}
	}
	return os.MkdirAll(boxDir, 0o755)
}

// newWork returns a folder holding the test programs, owned by the sandbox user.
func newWork(mode string) string {
	parent, owner := boxDir, hostIDBase+guestID
	if mode != "gvisor" {
		parent, owner = rootfs, guestID
	}
	dir, err := os.MkdirTemp(parent, "work-")
	if err != nil {
		log.Fatal(err)
	}
	if err := os.CopyFS(dir, os.DirFS("/programs")); err != nil {
		log.Fatal(err)
	}
	if err := os.Chown(dir, owner, owner); err != nil {
		log.Fatal(err)
	}
	return dir
}

func command(mode, work string, memoryMB int64, args ...string) result {
	j := job{args: args, workDir: work, memoryMB: memoryMB, pids: 256, timeout: 30 * time.Second}
	res, err := runners[mode](context.Background(), j)
	if err != nil {
		log.Fatalf("%s %v: %v", mode, args, err)
	}
	return res
}

func compile(mode, work, source, output string) {
	if res := command(mode, work, 512, "gcc", "-O2", source, "-o", output); res.exitCode != 0 {
		log.Fatalf("%s: compile %s: %s", mode, source, res.stderr)
	}
}

func speed(mode string) {
	work := newWork(mode)
	defer func() { _ = os.RemoveAll(work) }()
	compile(mode, work, "cpu.c", "cpu")

	cases := []struct {
		name string
		runs int
		args []string
	}{
		{"start and exit", 200, []string{"/bin/true"}},
		{"compile C", 20, []string{"gcc", "-O2", "hog.c", "-o", "/dev/null"}},
		{"calculate in C", 12, []string{"./cpu"}},
		{"Python script", 40, []string{"python3", "main.py"}},
		{"compile Java", 12, []string{"javac", "-d", "/tmp", "Main.java"}},
		{"run Java source", 12, []string{"java", "Main.java"}},
	}
	for _, c := range cases {
		walls := make([]time.Duration, c.runs)
		peaks := make([]int64, c.runs)
		start := time.Now()
		inParallel(c.runs, func(i int) {
			res := command(mode, work, 512, c.args...)
			if res.exitCode != 0 {
				log.Fatalf("%s %s: exit %d: %s", mode, c.name, res.exitCode, res.stderr)
			}
			walls[i], peaks[i] = res.wall, res.peakMemory
		})
		rate := float64(c.runs) / time.Since(start).Seconds()
		slices.Sort(walls)
		slices.Sort(peaks)
		fmt.Printf("%-8s %-16s median %6d ms  p95 %6d ms  peak %4d MB  %6.1f runs/s\n", mode, c.name,
			walls[c.runs/2].Milliseconds(), walls[c.runs*95/100].Milliseconds(), peaks[c.runs/2]>>20, rate)
	}
}

// memory counts everything a waiting sandbox adds, including helper processes
// that live outside its own cgroup.
func memory(mode string) {
	const boxes = 20
	work := newWork(mode)
	defer func() { _ = os.RemoveAll(work) }()

	path := filepath.Join(cgroupRoot, "memory.stat")
	used := func() int64 { return readStat(path, "anon") + readStat(path, "kernel") + readStat(path, "shmem") }
	before := used()
	var wg sync.WaitGroup
	for range boxes {
		wg.Go(func() { command(mode, work, 256, "sleep", "3") })
	}
	time.Sleep(2 * time.Second)
	during := used()
	wg.Wait()
	fmt.Printf("%-8s %.1f MB for each waiting sandbox\n", mode, float64(during-before)/boxes/(1<<20))
}

func limits(mode string) {
	work := newWork(mode)
	defer func() { _ = os.RemoveAll(work) }()
	compile(mode, work, "hog.c", "hog")
	compile(mode, work, "forks.c", "forks")

	var killed atomic.Int64
	inParallel(100, func(int) {
		if command(mode, work, 256, "./hog").oomKilled {
			killed.Add(1)
		}
	})
	fmt.Printf("%-8s memory: %d of 100 runs over 256 MB were killed and detected\n", mode, killed.Load())

	res := command(mode, work, 256, "./forks")
	fmt.Printf("%-8s processes: exit %d, children started before the limit: %s\n", mode, res.exitCode, strings.TrimSpace(res.stdout))

	j := job{args: []string{"sh", "-c", "while :; do :; done"}, workDir: work, memoryMB: 256, pids: 256, timeout: 2 * time.Second}
	res, err := runners[mode](context.Background(), j)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%-8s time: stopped %t after %d ms with a limit of 2000 ms, CPU used %d ms\n", mode, res.timedOut, res.wall.Milliseconds(), res.cpu.Milliseconds())
}

func services(mode string) {
	work := newWork(mode)
	defer func() { _ = os.RemoveAll(work) }()
	for _, args := range [][]string{
		{"pg_virtualenv", "psql", "-tAc", "select 6*7"},
		{"python3", "flask_check.py"},
	} {
		res := command(mode, work, 512, args...)
		lines := strings.Split(strings.TrimSpace(res.stdout), "\n")
		fmt.Printf("%-8s %-14s exit %d in %d ms, peak %d MB, last line %q\n", mode, args[0], res.exitCode, res.wall.Milliseconds(), res.peakMemory>>20, lines[len(lines)-1])
		if res.exitCode != 0 {
			fmt.Println(res.stderr)
		}
	}
}

func leaks() {
	const runs = 1000
	fmt.Println("## leaks")
	work := newWork("gvisor")
	inParallel(runs, func(i int) {
		ctx, cancel := context.WithCancel(context.Background())
		defer cancel()
		if i%3 == 0 {
			time.AfterFunc(time.Duration(rand.IntN(120))*time.Millisecond, cancel)
		}
		j := job{args: []string{"sleep", "0.02"}, workDir: work, memoryMB: 128, pids: 256, timeout: 10 * time.Second}
		if _, err := runners["gvisor"](ctx, j); err != nil {
			log.Fatal(err)
		}
	})
	_ = os.RemoveAll(work)

	count := func(pattern string) int {
		found, _ := filepath.Glob(pattern)
		return len(found)
	}
	mounts, _ := os.ReadFile("/proc/self/mountinfo")
	processes := 0
	names, _ := filepath.Glob("/proc/[0-9]*/cmdline")
	for _, name := range names {
		if line, err := os.ReadFile(name); err == nil && strings.Contains(string(line), "runsc") {
			processes++
		}
	}
	state, _ := filepath.Glob(stateDir + "/*")
	fmt.Printf("after %d runs, a third cancelled: cgroups %d, folders %d, mounts %d, processes %d, state files %v\n", runs,
		count(cgroupRoot+"/box-*"), count(boxDir+"/*"), strings.Count(string(mounts), "/box-"), processes, state)
}

func inParallel(n int, fn func(i int)) {
	var wg sync.WaitGroup
	slots := make(chan struct{}, *parallel)
	for i := range n {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			fn(i)
		})
	}
	wg.Wait()
}
