package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"unicode"

	"github.com/thesouldev/goboxd/internal/config"
	"github.com/thesouldev/goboxd/internal/runner"
)

// runRequest is the JSON body of POST /run.
type runRequest struct {
	Language         string   `json:"language"`
	Source           string   `json:"source"`
	SourceFilename   string   `json:"source_filename"`
	ArtifactFilename string   `json:"artifact_filename"`
	Build            *stepOpts `json:"build"`
	Run              *stepOpts `json:"run"`
	Tests            []testCase `json:"tests"`
}

type stepOpts struct {
	Limits *limitsOpts `json:"limits"`
	Flags  []string    `json:"flags"`
}

type limitsOpts struct {
	WallTimeS    int `json:"wall_time_s"`
	MemoryKB     int `json:"memory_kb"`
	MaxProcesses int `json:"max_processes"`
}

type testCase struct {
	Stdin          string `json:"stdin"`
	ExpectedStdout string `json:"expected_stdout"`
}

// runHandler handles POST /run.
func runHandler(d Deps) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// --- decode body ---
		var req runRequest
		dec := json.NewDecoder(r.Body)
		dec.DisallowUnknownFields()
		if err := dec.Decode(&req); err != nil {
			var maxErr *http.MaxBytesError
			if errors.As(err, &maxErr) || strings.Contains(err.Error(), "request body too large") {
				writeError(w, http.StatusBadRequest, "body_too_large", "request body exceeds maximum allowed size")
				return
			}
			if err == io.EOF {
				writeError(w, http.StatusBadRequest, "invalid_json", "request body is empty")
				return
			}
			writeError(w, http.StatusBadRequest, "invalid_json", fmt.Sprintf("could not parse request body: %v", err))
			return
		}

		// --- validate language ---
		if req.Language == "" {
			writeError(w, http.StatusBadRequest, "missing_language", "language is required")
			return
		}
		lang := d.Registry.Lookup(req.Language)
		if lang == nil {
			writeError(w, http.StatusBadRequest, "unknown_language",
				fmt.Sprintf("language %q is not registered; see GET /info for the supported set", req.Language))
			return
		}

		// --- validate source ---
		if req.Source == "" {
			writeError(w, http.StatusBadRequest, "missing_source", "source is required")
			return
		}
		if int64(len(req.Source)) > d.Cfg.MaxSourceBytes {
			writeError(w, http.StatusBadRequest, "source_too_large",
				fmt.Sprintf("source exceeds maximum of %d bytes", d.Cfg.MaxSourceBytes))
			return
		}

		// --- validate and resolve source_filename ---
		srcFilename := lang.SourceFilename
		if lang.NeedsSourceFromRequest() {
			if req.SourceFilename == "" {
				writeError(w, http.StatusBadRequest, "missing_source_filename",
					fmt.Sprintf("language %q requires source_filename in the request", lang.ID))
				return
			}
			if err := validateFilename(req.SourceFilename); err != nil {
				writeError(w, http.StatusBadRequest, "invalid_filename", err.Error())
				return
			}
			srcFilename = req.SourceFilename
		} else if req.SourceFilename != "" {
			// Optional override — still validate it.
			if err := validateFilename(req.SourceFilename); err != nil {
				writeError(w, http.StatusBadRequest, "invalid_filename", err.Error())
				return
			}
			srcFilename = req.SourceFilename
		}

		// --- validate and resolve artifact_filename ---
		artFilename := lang.Artifact
		if lang.NeedsArtifactFromRequest() {
			if req.ArtifactFilename == "" {
				writeError(w, http.StatusBadRequest, "missing_artifact_filename",
					fmt.Sprintf("language %q requires artifact_filename in the request", lang.ID))
				return
			}
			if err := validateFilename(req.ArtifactFilename); err != nil {
				writeError(w, http.StatusBadRequest, "invalid_filename", err.Error())
				return
			}
			artFilename = req.ArtifactFilename
		} else if req.ArtifactFilename != "" {
			if err := validateFilename(req.ArtifactFilename); err != nil {
				writeError(w, http.StatusBadRequest, "invalid_filename", err.Error())
				return
			}
			artFilename = req.ArtifactFilename
		}

		// --- validate tests ---
		if len(req.Tests) == 0 {
			writeError(w, http.StatusBadRequest, "missing_tests", "at least one test is required")
			return
		}
		if len(req.Tests) > d.Cfg.MaxTests {
			writeError(w, http.StatusBadRequest, "too_many_tests",
				fmt.Sprintf("tests exceeds maximum of %d", d.Cfg.MaxTests))
			return
		}

		// --- validate and filter flags ---
		var buildFlags, runFlags []string
		var buildLimits, runLimits config.Limits

		if req.Build != nil {
			filtered, err := filterFlags(req.Build.Flags, lang.Build)
			if err != nil {
				writeError(w, http.StatusBadRequest, "disallowed_flag", err.Error())
				return
			}
			buildFlags = filtered
			if req.Build.Limits != nil {
				buildLimits = config.Limits{
					WallTimeS:    req.Build.Limits.WallTimeS,
					MemoryKB:     req.Build.Limits.MemoryKB,
					MaxProcesses: req.Build.Limits.MaxProcesses,
				}
			}
		}

		if req.Run != nil {
			filtered, err := filterFlags(req.Run.Flags, nil) // run flags not supported yet
			if err != nil {
				writeError(w, http.StatusBadRequest, "disallowed_flag", err.Error())
				return
			}
			runFlags = filtered
			if req.Run.Limits != nil {
				runLimits = config.Limits{
					WallTimeS:    req.Run.Limits.WallTimeS,
					MemoryKB:     req.Run.Limits.MemoryKB,
					MaxProcesses: req.Run.Limits.MaxProcesses,
				}
			}
		}

		// --- build runner.Request ---
		tests := make([]runner.TestCase, len(req.Tests))
		for i, tc := range req.Tests {
			tests[i] = runner.TestCase{
				Stdin:          tc.Stdin,
				ExpectedStdout: tc.ExpectedStdout,
			}
		}

		runReq := runner.Request{
			Language:         lang,
			Source:           []byte(req.Source),
			SourceFilename:   srcFilename,
			ArtifactFilename: artFilename,
			BuildFlags:       buildFlags,
			RunFlags:         runFlags,
			BuildLimits:      buildLimits,
			RunLimits:        runLimits,
			Tests:            tests,
			NsjailPath:       d.Cfg.NsjailPath,
			JailDir:          d.Cfg.JailDir,
			StdoutLimit:      d.Cfg.MaxOutputBytes,
			StderrLimit:      d.Cfg.MaxOutputBytes,
		}

		// --- submit to worker pool ---
		// The result channel is buffered so the goroutine never blocks.
		resultCh := make(chan runner.RunResult, 1)

		d.Stats.IncTotal()
		d.Stats.IncInFlight()

		err := d.Pool.Submit(r.Context(), func() {
			defer d.Stats.DecInFlight()
			res := runner.Execute(r.Context(), runReq)
			if res.Status == runner.StatusInternalError {
				d.Stats.IncFailedInternal()
			}
			resultCh <- res
		})
		if err != nil {
			// Context cancelled before a slot was available.
			d.Stats.DecInFlight()
			writeError(w, http.StatusServiceUnavailable, "context_cancelled", "request cancelled")
			return
		}

		// Wait for the result.
		result := <-resultCh
		writeJSON(w, http.StatusOK, result)
	}
}

const maxFilenameLen = 128

// validateFilename enforces the spec's filename rules:
//   - single path component (no / separators)
//   - no leading dot
//   - no path traversal components
//   - length cap
//
// Security fix #1: path traversal via filename.
func validateFilename(name string) error {
	if name == "" {
		return fmt.Errorf("filename must not be empty")
	}
	if len(name) > maxFilenameLen {
		return fmt.Errorf("filename exceeds maximum length of %d characters", maxFilenameLen)
	}
	if strings.ContainsAny(name, "/\\") {
		return fmt.Errorf("source_filename must be a single path component (no path separators)")
	}
	if strings.HasPrefix(name, ".") {
		return fmt.Errorf("source_filename must not start with a dot")
	}
	if name == ".." || name == "." {
		return fmt.Errorf("source_filename must be a single path component")
	}
	// Ensure filepath.Base agrees — catches any OS-specific edge cases.
	if filepath.Base(name) != name {
		return fmt.Errorf("source_filename must be a single path component")
	}
	// Only allow printable, non-control characters.
	for _, r := range name {
		if !unicode.IsPrint(r) || unicode.IsControl(r) {
			return fmt.Errorf("source_filename contains invalid character %q", r)
		}
	}
	return nil
}

// filterFlags checks each flag in flags against the step's allow-list.
// Returns the filtered list, or an error if any flag is disallowed.
// Security fix #3: compiler flag injection.
func filterFlags(flags []string, step *config.StepConfig) ([]string, error) {
	if len(flags) == 0 {
		return nil, nil
	}
	if step == nil || len(step.FlagAllowlist) == 0 {
		if len(flags) > 0 {
			return nil, fmt.Errorf("flags are not allowed for this language step; got %q", flags[0])
		}
		return nil, nil
	}
	var out []string
	for _, flag := range flags {
		if !flagAllowed(flag, step.FlagAllowlist) {
			return nil, fmt.Errorf("flag %q is not in the allow-list for this language", flag)
		}
		out = append(out, flag)
	}
	return out, nil
}

// flagAllowed reports whether flag matches any pattern in the allowlist.
// Patterns ending in * are prefix-matched (e.g. "-std=*" matches "-std=c++17").
func flagAllowed(flag string, allowlist []string) bool {
	for _, pattern := range allowlist {
		if strings.HasSuffix(pattern, "*") {
			prefix := strings.TrimSuffix(pattern, "*")
			if strings.HasPrefix(flag, prefix) {
				return true
			}
		} else if flag == pattern {
			return true
		}
	}
	return false
}
