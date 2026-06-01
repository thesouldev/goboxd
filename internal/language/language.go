// Package language contains supported language definitions.
package language

const (
	KindInterpreted Kind = "interpreted"
	KindCompiled    Kind = "compiled"

	SourcePlaceholder   = "{source}"
	ArtifactPlaceholder = "{artifact}"
)

// Kind describes the execution shape of a language.
type Kind string

// Limits stores default build or run resource limits.
type Limits struct {
	WallTimeMS   int
	MemoryKB     int
	MaxProcesses int
}

// Command defines a program and arguments for a language step.
type Command struct {
	Program string
	Args    []string
}

// Definition describes one supported language.
type Definition struct {
	ID                      string
	DisplayName             string
	Kind                    Kind
	DefaultSourceFilename   string
	DefaultArtifactFilename string
	BuildCommand            *Command
	RunCommand              Command
	DefaultBuildLimits      Limits
	DefaultRunLimits        Limits
	BuildFlagAllowList      []string
	RunFlagAllowList        []string
}
