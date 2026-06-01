package language

import (
	"fmt"
	"sort"
)

// Registry provides lookup for supported languages.
type Registry struct {
	languages map[string]Definition
}

// NewRegistry creates a registry from language definitions.
func NewRegistry(definitions []Definition) (*Registry, error) {
	registry := &Registry{languages: make(map[string]Definition, len(definitions))}

	for _, definition := range definitions {
		if definition.ID == "" {
			return nil, fmt.Errorf("language id is required")
		}

		if _, exists := registry.languages[definition.ID]; exists {
			return nil, fmt.Errorf("duplicate language id %q", definition.ID)
		}

		registry.languages[definition.ID] = definition
	}

	return registry, nil
}

// DefaultRegistry returns the hardcoded Stage 1 language registry.
func DefaultRegistry() *Registry {
	registry, err := NewRegistry(DefaultDefinitions())
	if err != nil {
		panic(err)
	}

	return registry
}

// Lookup finds a language definition by API id.
func (r *Registry) Lookup(id string) (Definition, bool) {
	if r == nil {
		return Definition{}, false
	}

	definition, ok := r.languages[id]
	return definition, ok
}

// All returns language definitions ordered by id.
func (r *Registry) All() []Definition {
	if r == nil {
		return nil
	}

	definitions := make([]Definition, 0, len(r.languages))
	for _, definition := range r.languages {
		definitions = append(definitions, definition)
	}

	sort.Slice(definitions, func(i, j int) bool {
		return definitions[i].ID < definitions[j].ID
	})

	return definitions
}

// DefaultDefinitions returns the hardcoded Stage 1 language definitions.
func DefaultDefinitions() []Definition {
	return []Definition{
		{
			ID:                    "py3",
			DisplayName:           "Python 3",
			Kind:                  KindInterpreted,
			DefaultSourceFilename: "main.py",
			RunCommand: Command{
				Program: "python3",
				Args:    []string{SourcePlaceholder},
			},
			DefaultRunLimits: Limits{
				WallTimeMS:   3000,
				MemoryKB:     128 * 1024,
				MaxProcesses: 64,
			},
		},
		{
			ID:                      "cpp",
			DisplayName:             "C++",
			Kind:                    KindCompiled,
			DefaultSourceFilename:   "main.cpp",
			DefaultArtifactFilename: "main",
			BuildCommand: &Command{
				Program: "g++",
				Args: []string{
					SourcePlaceholder,
					"-o",
					ArtifactPlaceholder,
				},
			},
			RunCommand: Command{
				Program: "./" + ArtifactPlaceholder,
			},
			DefaultBuildLimits: Limits{
				WallTimeMS:   5000,
				MemoryKB:     1024 * 1024,
				MaxProcesses: 100,
			},
			DefaultRunLimits: Limits{
				WallTimeMS:   3000,
				MemoryKB:     256 * 1024,
				MaxProcesses: 64,
			},
			BuildFlagAllowList: []string{
				"-O0",
				"-O1",
				"-O2",
				"-O3",
				"-Wall",
				"-Wextra",
				"-std=c++17",
				"-std=c++20",
			},
		},
	}
}
