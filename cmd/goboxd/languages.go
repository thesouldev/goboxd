package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/thesouldev/goboxd/internal/language"
	"github.com/thesouldev/goboxd/internal/sandbox"
)

// checkLimits verifies that default limits do not exceed the server maximum.
func checkLimits(packs map[string]*language.Pack, maximum language.Limits) error {
	for id, pack := range packs {
		steps := []language.Step{pack.Run}
		if pack.Compile != nil {
			steps = append(steps, *pack.Compile)
		}
		for _, step := range steps {
			l := step.Limits
			if l.TimeMS > maximum.TimeMS || l.MemoryMB > maximum.MemoryMB || l.Processes > maximum.Processes || l.OutputKB > maximum.OutputKB {
				return fmt.Errorf("language %s needs %+v by default, but this server allows %+v", id, l, maximum)
			}
		}
	}
	return nil
}

// checkLanguages runs the version command of every language in a sandbox. A
// failure prevents the server from starting with a broken toolchain.
func checkLanguages(ctx context.Context, runner sandbox.Sandbox, packs map[string]*language.Pack, slots int) (map[string]string, error) {
	workspace, err := runner.NewWorkspace(nil, nil)
	if err != nil {
		return nil, err
	}
	defer func() { _ = workspace.Close() }()

	var wg sync.WaitGroup
	var mu sync.Mutex
	var errs []error
	versions := make(map[string]string, len(packs))
	semaphore := make(chan struct{}, slots)
	for id, pack := range packs {
		wg.Go(func() {
			semaphore <- struct{}{}
			defer func() { <-semaphore }()
			version, err := toolVersion(ctx, runner, workspace, pack)
			mu.Lock()
			defer mu.Unlock()
			versions[id] = version
			if err != nil {
				errs = append(errs, fmt.Errorf("language %s does not work: %w", id, err))
			}
		})
	}
	wg.Wait()
	return versions, errors.Join(errs...)
}

func toolVersion(ctx context.Context, runner sandbox.Sandbox, workspace sandbox.Workspace, pack *language.Pack) (string, error) {
	result, err := runner.Run(ctx, sandbox.Command{
		Args:      pack.Version,
		Workspace: workspace,
		Limits:    sandbox.Limits{CPUTime: 20 * time.Second, Memory: 512 << 20, Processes: 128, Output: 64 << 10},
	})
	if err != nil {
		return "", err
	}
	output := strings.TrimSpace(string(result.Stdout) + "\n" + string(result.Stderr))
	if result.Outcome != sandbox.Exited || result.ExitCode != 0 {
		return "", fmt.Errorf("%q ended with code %d: %s", pack.Version, result.ExitCode, output)
	}
	first, _, _ := strings.Cut(output, "\n")
	return first, nil
}
