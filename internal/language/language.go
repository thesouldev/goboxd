// Package language provides a registry of supported programming languages.
// Languages are loaded from configuration and looked up by ID at request time.
// The registry is immutable after construction — it is safe for concurrent use.
package language

import (
	"github.com/thesouldev/goboxd/internal/config"
)

// Language holds the runtime configuration for a single programming language.
// All fields are read-only after construction.
type Language struct {
	ID                      string
	Name                    string
	Type                    string // "interpreted" or "compiled"
	SourceExt               string
	DefaultSourceFilename   string
	DefaultArtifactFilename string
	CompileCmd              []string
	RunCmd                  []string
	AllowedBuildFlags       []string
	AllowedRunFlags         []string
	DefaultLimits           Limits
}

// Limits defines resource constraints for sandbox execution.
type Limits struct {
	WallTimeS    int
	MemoryKB     int
	MaxProcesses int
}

// IsCompiled returns true if the language requires a compilation step.
func (l *Language) IsCompiled() bool {
	return l.Type == "compiled"
}

// Registry is a thread-safe, immutable lookup table of languages by ID.
type Registry struct {
	languages map[string]*Language
	list      []*Language
}

// NewRegistry builds a Registry from configuration entries.
func NewRegistry(entries []config.LanguageEntry) *Registry {
	r := &Registry{
		languages: make(map[string]*Language, len(entries)),
		list:      make([]*Language, 0, len(entries)),
	}
	for _, e := range entries {
		lang := &Language{
			ID:                      e.ID,
			Name:                    e.Name,
			Type:                    e.Type,
			SourceExt:               e.SourceExt,
			DefaultSourceFilename:   e.DefaultSourceFilename,
			DefaultArtifactFilename: e.DefaultArtifactFilename,
			CompileCmd:              e.CompileCmd,
			RunCmd:                  e.RunCmd,
			AllowedBuildFlags:       e.AllowedBuildFlags,
			AllowedRunFlags:         e.AllowedRunFlags,
			DefaultLimits: Limits{
				WallTimeS:    e.DefaultLimits.WallTimeS,
				MemoryKB:     e.DefaultLimits.MemoryKB,
				MaxProcesses: e.DefaultLimits.MaxProcesses,
			},
		}
		r.languages[e.ID] = lang
		r.list = append(r.list, lang)
	}
	return r
}

// Get looks up a language by ID. Returns nil, false if not found.
func (r *Registry) Get(id string) (*Language, bool) {
	lang, ok := r.languages[id]
	return lang, ok
}

// All returns all registered languages.
func (r *Registry) All() []*Language {
	result := make([]*Language, len(r.list))
	copy(result, r.list)
	return result
}

// IDs returns all registered language IDs.
func (r *Registry) IDs() []string {
	ids := make([]string, len(r.list))
	for i, l := range r.list {
		ids[i] = l.ID
	}
	return ids
}
