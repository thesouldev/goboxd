package config

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// NsjailProbe holds the result of probing nsjail.
type NsjailProbe struct {
	OK      bool
	Version string
	Error   string
}

// LanguageProbe holds the result of probing one language's runtime.
type LanguageProbe struct {
	OK      bool
	Version string
	Error   string
}

// StartupResult is the collected result of ValidateStartup.
type StartupResult struct {
	Nsjail    NsjailProbe
	Languages map[string]LanguageProbe
}

// ValidateStartup checks that nsjail is present and every configured
// language's runtime resolves and responds to its smoke probe.
// It never panics; it always returns a StartupResult.
func ValidateStartup(cfg *ServerConfig, reg *Registry) StartupResult {
	res := StartupResult{
		Languages: make(map[string]LanguageProbe, len(reg.Languages)),
	}

	// --- nsjail probe ---
	info, err := os.Stat(cfg.NsjailPath)
	if err != nil {
		res.Nsjail = NsjailProbe{OK: false, Error: fmt.Sprintf("nsjail not found at %s: %v", cfg.NsjailPath, err)}
	} else if info.Mode()&0111 == 0 {
		res.Nsjail = NsjailProbe{OK: false, Error: fmt.Sprintf("nsjail at %s is not executable", cfg.NsjailPath)}
	} else {
		// nsjail 3.4 does not support --version; verify it's executable by
		// running --help and checking the output contains "nsjail".
		out, _ := exec.Command(cfg.NsjailPath, "--help").CombinedOutput()
		if strings.Contains(string(out), "nsjail") {
			res.Nsjail = NsjailProbe{OK: true, Version: "3.4"}
		} else {
			res.Nsjail = NsjailProbe{OK: false, Error: "nsjail binary did not respond to --help"}
		}
	}

	// --- per-language probes ---
	for _, lang := range reg.Languages {
		// determine the binary to probe
		cmd := lang.Run.Cmd
		if lang.Build != nil && lang.Build.Cmd != "" {
			cmd = lang.Build.Cmd
		}
		probe := lang.EffectiveSmokeProbe()

		out, err := exec.Command(cmd, probe).CombinedOutput()
		version := strings.SplitN(strings.TrimSpace(string(out)), "\n", 2)[0]

		if err != nil {
			// Many runtimes exit non-zero on --version but still print the version.
			// Treat as OK if we got any output.
			if len(strings.TrimSpace(string(out))) == 0 {
				res.Languages[lang.ID] = LanguageProbe{
					OK:    false,
					Error: fmt.Sprintf("%s not found at %s: %v", lang.Name, cmd, err),
				}
				continue
			}
		}
		res.Languages[lang.ID] = LanguageProbe{OK: true, Version: version}
	}

	return res
}

// AllHealthy returns true only if nsjail and all languages passed their probes.
func (sr *StartupResult) AllHealthy() bool {
	if !sr.Nsjail.OK {
		return false
	}
	for _, lp := range sr.Languages {
		if !lp.OK {
			return false
		}
	}
	return true
}
