package config

import (
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// Limits describes resource caps for a build or run step.
type Limits struct {
	WallTimeS    int `yaml:"wall_time_s"`
	MemoryKB     int `yaml:"memory_kb"`
	MaxProcesses int `yaml:"max_processes"`
}

// Merge returns a copy of l with any non-zero fields from override applied.
// The override can only tighten (lower) limits, not loosen them.
func (l Limits) Merge(override Limits) Limits {
	out := l
	if override.WallTimeS > 0 && override.WallTimeS < l.WallTimeS {
		out.WallTimeS = override.WallTimeS
	}
	if override.MemoryKB > 0 && override.MemoryKB < l.MemoryKB {
		out.MemoryKB = override.MemoryKB
	}
	if override.MaxProcesses > 0 && override.MaxProcesses < l.MaxProcesses {
		out.MaxProcesses = override.MaxProcesses
	}
	return out
}

// StepConfig describes a single build or run step.
type StepConfig struct {
	Cmd           string   `yaml:"cmd"`
	Args          []string `yaml:"args"`
	Limits        Limits   `yaml:"limits"`
	FlagAllowlist []string `yaml:"flag_allowlist"`
}

// Language describes a registered language.
type Language struct {
	ID   string `yaml:"id"`
	Name string `yaml:"name"`

	// SourceFilename is the fixed filename used inside the sandbox.
	// Mutually exclusive with SourceFilenameStrategy.
	SourceFilename string `yaml:"source_filename"`

	// SourceFilenameStrategy == "from_request" means the filename is
	// supplied by the client (e.g. Java requires ClassName.java).
	SourceFilenameStrategy string `yaml:"source_filename_strategy"`

	// Artifact is the fixed output artifact name (e.g. "solution").
	Artifact string `yaml:"artifact"`

	// ArtifactFilenameStrategy == "from_request" means the artifact name
	// comes from the client (e.g. Java main class name).
	ArtifactFilenameStrategy string `yaml:"artifact_filename_strategy"`

	Build *StepConfig `yaml:"build"`
	Run   StepConfig  `yaml:"run"`

	// SmokeProbe is the argument passed to the runtime to verify it exists.
	// Defaults to "--version".
	SmokeProbe string `yaml:"smoke_probe"`
}

// NeedsSourceFromRequest reports whether source_filename must come from the request.
func (l *Language) NeedsSourceFromRequest() bool {
	return l.SourceFilenameStrategy == "from_request"
}

// NeedsArtifactFromRequest reports whether artifact_filename must come from the request.
func (l *Language) NeedsArtifactFromRequest() bool {
	return l.ArtifactFilenameStrategy == "from_request"
}

// EffectiveSmokeProbe returns the smoke probe arg, defaulting to "--version".
func (l *Language) EffectiveSmokeProbe() string {
	if l.SmokeProbe != "" {
		return l.SmokeProbe
	}
	return "--version"
}

// Registry holds all registered languages, keyed by ID.
type Registry struct {
	Languages []*Language
	byID      map[string]*Language
}

// Lookup finds a language by ID. Returns nil if not found.
func (r *Registry) Lookup(id string) *Language {
	return r.byID[id]
}

// languagesFile is the raw YAML envelope.
type languagesFile struct {
	Languages []*Language `yaml:"languages"`
}

// LoadRegistry reads a languages YAML file and returns a Registry.
func LoadRegistry(path string) (*Registry, error) {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return nil, fmt.Errorf("resolving languages file path: %w", err)
	}
	data, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("reading languages file %q: %w", absPath, err)
	}
	var lf languagesFile
	if err := yaml.Unmarshal(data, &lf); err != nil {
		return nil, fmt.Errorf("parsing languages file %q: %w", absPath, err)
	}
	if len(lf.Languages) == 0 {
		return nil, fmt.Errorf("languages file %q defines no languages", absPath)
	}
	r := &Registry{
		Languages: lf.Languages,
		byID:      make(map[string]*Language, len(lf.Languages)),
	}
	for _, lang := range lf.Languages {
		if lang.ID == "" {
			return nil, fmt.Errorf("language with empty id in %q", absPath)
		}
		if _, dup := r.byID[lang.ID]; dup {
			return nil, fmt.Errorf("duplicate language id %q in %q", lang.ID, absPath)
		}
		r.byID[lang.ID] = lang
	}
	return r, nil
}
