// Package language loads the compile and run configuration of each language.
package language

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Limits defines the resource limits of one command.
type Limits struct {
	TimeMS    int `json:"time_ms" yaml:"time_ms"`
	MemoryMB  int `json:"memory_mb" yaml:"memory_mb"`
	Processes int `json:"processes" yaml:"processes"`
	OutputKB  int `json:"output_kb" yaml:"output_kb"`
}

// Step is one command and its default limits.
type Step struct {
	Command []string `yaml:"command"`
	Limits  Limits   `yaml:"limits"`
	// MemoryExitCode is the exit code of the language runtime on heap exhaustion,
	// which occurs below the memory limit of the sandbox.
	MemoryExitCode int `yaml:"memory_exit_code"`
}

// Pack is the configuration of one language.
type Pack struct {
	ID      string   `yaml:"-"`
	Name    string   `yaml:"name"`
	Source  string   `yaml:"source"`
	Version []string `yaml:"version"`
	Compile *Step    `yaml:"compile"`
	Run     Step     `yaml:"run"`
}

var defaultLimits = Limits{TimeMS: 5000, MemoryMB: 256, Processes: 64, OutputKB: 256}

// Load reads every pack in dir, where each pack is <id>/language.yaml.
func Load(dir fs.FS) (map[string]*Pack, error) {
	files, err := fs.Glob(dir, "*/language.yaml")
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, errors.New("no language packs found")
	}
	packs := make(map[string]*Pack, len(files))
	for _, file := range files {
		data, err := fs.ReadFile(dir, file)
		if err != nil {
			return nil, err
		}
		pack, err := parse(path.Dir(file), data)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", file, err)
		}
		packs[pack.ID] = pack
	}
	return packs, nil
}

func parse(id string, data []byte) (*Pack, error) {
	pack := &Pack{ID: id}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	decoder.KnownFields(true)
	if err := decoder.Decode(pack); err != nil {
		return nil, err
	}
	switch {
	case pack.Name == "":
		return nil, errors.New("name is required")
	case pack.Source == "" || path.Base(pack.Source) != pack.Source:
		return nil, errors.New("source must be a plain file name")
	case len(pack.Run.Command) == 0:
		return nil, errors.New("run.command is required")
	case len(pack.Version) == 0:
		return nil, errors.New("version is required")
	}
	pack.Run.Limits = pack.Run.Limits.or(defaultLimits)
	if pack.Compile != nil {
		if len(pack.Compile.Command) == 0 {
			return nil, errors.New("compile.command is required")
		}
		pack.Compile.Limits = pack.Compile.Limits.or(defaultLimits)
	}
	return pack, nil
}

func (l Limits) or(fallback Limits) Limits {
	pick := func(value, other int) int {
		if value == 0 {
			return other
		}
		return value
	}
	return Limits{
		TimeMS:    pick(l.TimeMS, fallback.TimeMS),
		MemoryMB:  pick(l.MemoryMB, fallback.MemoryMB),
		Processes: pick(l.Processes, fallback.Processes),
		OutputKB:  pick(l.OutputKB, fallback.OutputKB),
	}
}

// Expand replaces the placeholders of a command. {args} is only recognised as a
// complete argument and expands to all args; others can be part of an argument.
func Expand(command []string, source string, memoryMB int, args []string) []string {
	base := path.Base(source)
	replacer := strings.NewReplacer(
		"{source}", source,
		"{name}", strings.TrimSuffix(base, path.Ext(base)),
		"{memory_mb}", strconv.Itoa(memoryMB),
		// The remaining 25% covers the runtime's non-heap memory.
		"{heap_mb}", strconv.Itoa(memoryMB*3/4),
	)
	expanded := make([]string, 0, len(command)+len(args))
	for _, part := range command {
		if part == "{args}" {
			expanded = append(expanded, args...)
			continue
		}
		expanded = append(expanded, replacer.Replace(part))
	}
	return expanded
}
