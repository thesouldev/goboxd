package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

func LoadRegistry(path string) (*Registry, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read languages config: %w", err)
	}

	var reg Registry
	if err := yaml.Unmarshal(data, &reg); err != nil {
		return nil, fmt.Errorf("parse languages config: %w", err)
	}

	if len(reg.Languages) == 0 {
		return nil, errors.New("languages config is empty")
	}

	seen := make(map[string]struct{}, len(reg.Languages))
	for i := range reg.Languages {
		lang := &reg.Languages[i]
		lang.ID = strings.TrimSpace(lang.ID)
		lang.Name = strings.TrimSpace(lang.Name)

		if lang.ID == "" {
			return nil, fmt.Errorf("language at index %d has empty id", i)
		}
		if _, ok := seen[lang.ID]; ok {
			return nil, fmt.Errorf("duplicate language id: %s", lang.ID)
		}
		seen[lang.ID] = struct{}{}

		if lang.Name == "" {
			lang.Name = lang.ID
		}

		if lang.SourceFilenameStrategy == "" {
			if lang.SourceFilename != "" {
				lang.SourceFilenameStrategy = FilenameFromConfig
			} else {
				lang.SourceFilenameStrategy = FilenameFromRequest
			}
		}
		if lang.ArtifactFilenameStrategy == "" {
			if lang.ArtifactFilename != "" {
				lang.ArtifactFilenameStrategy = FilenameFromConfig
			} else {
				lang.ArtifactFilenameStrategy = FilenameFromRequest
			}
		}

		if lang.SourceFilenameStrategy == FilenameFromConfig && lang.SourceFilename == "" {
			return nil, fmt.Errorf("language %s requires source_filename", lang.ID)
		}
		if lang.ArtifactFilenameStrategy == FilenameFromConfig && lang.ArtifactFilename == "" {
			return nil, fmt.Errorf("language %s requires artifact", lang.ID)
		}

		if err := validateCommand(lang.ID, "run", &lang.Run); err != nil {
			return nil, err
		}
		if lang.Build != nil {
			if err := validateCommand(lang.ID, "build", lang.Build); err != nil {
				return nil, err
			}
		}
	}

	return &reg, nil
}

func validateCommand(langID, kind string, cmd *Command) error {
	if cmd.Cmd == "" {
		return fmt.Errorf("language %s %s cmd is empty", langID, kind)
	}
	if cmd.Limits.WallTimeS <= 0 {
		return fmt.Errorf("language %s %s wall_time_s must be > 0", langID, kind)
	}
	if cmd.Limits.MemoryKB <= 0 {
		return fmt.Errorf("language %s %s memory_kb must be > 0", langID, kind)
	}
	if cmd.Limits.MaxProcesses <= 0 {
		return fmt.Errorf("language %s %s max_processes must be > 0", langID, kind)
	}
	if cmd.FlagAllowlist == nil {
		cmd.FlagAllowlist = []string{}
	}
	return nil
}
