package config

import "strings"

const (
	FilenameFromRequest = "from_request"
	FilenameFromConfig  = "from_config"
)

type Limits struct {
	WallTimeS    int `yaml:"wall_time_s" json:"wall_time_s"`
	MemoryKB     int `yaml:"memory_kb" json:"memory_kb"`
	MaxProcesses int `yaml:"max_processes" json:"max_processes"`
}

type Command struct {
	Cmd          string   `yaml:"cmd" json:"cmd"`
	Args         []string `yaml:"args" json:"args"`
	Limits       Limits   `yaml:"limits" json:"limits"`
	FlagAllowlist []string `yaml:"flag_allowlist" json:"flag_allowlist"`
}

type Language struct {
	ID                       string  `yaml:"id" json:"id"`
	Name                     string  `yaml:"name" json:"name"`
	SourceFilename           string  `yaml:"source_filename" json:"source_filename,omitempty"`
	ArtifactFilename         string  `yaml:"artifact" json:"artifact,omitempty"`
	SourceFilenameStrategy   string  `yaml:"source_filename_strategy" json:"source_filename_strategy,omitempty"`
	ArtifactFilenameStrategy string  `yaml:"artifact_filename_strategy" json:"artifact_filename_strategy,omitempty"`
	Build                    *Command `yaml:"build" json:"build,omitempty"`
	Run                      Command `yaml:"run" json:"run"`
}

type Registry struct {
	Languages []Language `yaml:"languages" json:"languages"`
}

type ResolveContext struct {
	Source   string
	Artifact string
	Flags    []string
}

func ResolveArgs(args []string, ctx ResolveContext) []string {
	resolved := make([]string, 0, len(args))
	for _, arg := range args {
		switch arg {
		case "{{source}}":
			resolved = append(resolved, ctx.Source)
		case "{{artifact}}":
			resolved = append(resolved, ctx.Artifact)
		case "{{flags}}":
			resolved = append(resolved, ctx.Flags...)
		default:
			replaced := strings.ReplaceAll(arg, "{{source}}", ctx.Source)
			replaced = strings.ReplaceAll(replaced, "{{artifact}}", ctx.Artifact)
			if strings.Contains(replaced, "{{flags}}") {
				replaced = strings.ReplaceAll(replaced, "{{flags}}", strings.Join(ctx.Flags, " "))
			}
			resolved = append(resolved, replaced)
		}
	}
	return resolved
}
