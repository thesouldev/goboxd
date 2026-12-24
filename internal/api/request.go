package api

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/thesouldev/goboxd/internal/engine"
	"github.com/thesouldev/goboxd/internal/language"
	"github.com/thesouldev/goboxd/internal/sandbox"
)

const (
	maxEntries = 100
	maxArgs    = 64
	maxArgSize = 4096
	// maxOutputKB limits the total output of all tests in a request.
	maxOutputKB = 8 << 10
)

// minLimits are the minimum values required to start a program.
var minLimits = language.Limits{TimeMS: 100, MemoryMB: 16, Processes: 1, OutputKB: 1}

// list limits the number of decoded entries. Empty entries require far more
// memory after decoding than in the request body.
type list[T any] []T

func (l *list[T]) UnmarshalJSON(data []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	start, err := decoder.Token()
	if err != nil {
		return err
	}
	if start == nil {
		return nil
	}
	if start != json.Delim('[') {
		return errors.New("expected a list")
	}
	*l = nil
	for decoder.More() {
		if len(*l) == maxEntries {
			return fmt.Errorf("lists must have at most %d entries", maxEntries)
		}
		var entry T
		if err := decoder.Decode(&entry); err != nil {
			return err
		}
		*l = append(*l, entry)
	}
	return nil
}

type runRequest struct {
	Language   string         `json:"language"`
	Source     string         `json:"source"`
	SourceName string         `json:"source_name"`
	Files      list[file]     `json:"files"`
	Compile    options        `json:"compile"`
	Run        options        `json:"run"`
	Tests      list[testCase] `json:"tests"`
}

type options struct {
	Args   list[string]    `json:"args"`
	Limits language.Limits `json:"limits"`
}

type testCase struct {
	Stdin    string  `json:"stdin"`
	Expected *string `json:"expected"`
}

type file struct {
	Name     string `json:"name"`
	Content  string `json:"content"`
	Encoding string `json:"encoding"`
}

type evaluateRequest struct {
	Language       string          `json:"language"`
	Script         string          `json:"script"`
	EvaluatorFiles list[file]      `json:"evaluator_files"`
	Files          list[file]      `json:"files"`
	Args           list[string]    `json:"args"`
	Stdin          string          `json:"stdin"`
	Limits         language.Limits `json:"limits"`
}

// fieldError identifies an invalid request field.
type fieldError struct {
	field   string
	message string
}

func (e *fieldError) Error() string {
	return e.field + " " + e.message
}

func invalid(field, format string, args ...any) error {
	return &fieldError{field: field, message: fmt.Sprintf(format, args...)}
}

func (s *Server) parseRun(req runRequest) (engine.RunRequest, error) {
	var none engine.RunRequest
	pack, err := s.pack(req.Language)
	if err != nil {
		return none, err
	}
	if req.Source == "" {
		return none, invalid("source", "is required")
	}
	name := req.SourceName
	if name == "" {
		name = pack.Source
	}
	// The name is used as a command argument, where a leading dash denotes an option.
	if filepath.Base(name) != name || strings.HasPrefix(name, "-") || !filepath.IsLocal(name) || name == "." {
		return none, invalid("source_name", "must be a plain file name")
	}
	if len(req.Tests) == 0 {
		return none, invalid("tests", "must have at least one entry")
	}
	files, err := parseFiles("files", req.Files, name)
	if err != nil {
		return none, err
	}
	out := engine.RunRequest{
		Pack:        pack,
		Files:       append(files, sandbox.File{Name: name, Content: []byte(req.Source)}),
		Source:      name,
		CompileArgs: req.Compile.Args,
		RunArgs:     req.Run.Args,
	}
	if err := checkArgs("compile.args", req.Compile.Args); err != nil {
		return none, err
	}
	if err := checkArgs("run.args", req.Run.Args); err != nil {
		return none, err
	}
	if pack.Compile != nil {
		if out.CompileLimits, err = s.limits("compile.limits", req.Compile.Limits, pack.Compile.Limits); err != nil {
			return none, err
		}
	} else if len(req.Compile.Args) > 0 || req.Compile.Limits != (language.Limits{}) {
		return none, invalid("compile", "is not used by %s", pack.ID)
	}
	if out.RunLimits, err = s.limits("run.limits", req.Run.Limits, pack.Run.Limits); err != nil {
		return none, err
	}
	if out.RunLimits.OutputKB*len(req.Tests) > maxOutputKB {
		return none, invalid("run.limits.output_kb", "times the number of tests must be at most %d", maxOutputKB)
	}
	for _, test := range req.Tests {
		parsed := engine.Test{Stdin: []byte(test.Stdin)}
		if test.Expected != nil {
			expected := []byte(*test.Expected)
			parsed.Expected = &expected
		}
		out.Tests = append(out.Tests, parsed)
	}
	return out, nil
}

func (s *Server) parseEvaluate(req evaluateRequest) (engine.EvaluateRequest, error) {
	var none engine.EvaluateRequest
	pack, err := s.pack(req.Language)
	if err != nil {
		return none, err
	}
	if pack.Compile != nil {
		return none, invalid("language", "%q cannot run evaluator scripts because it needs compiling", pack.ID)
	}
	if req.Script == "" {
		return none, invalid("script", "is required")
	}
	if err := checkArgs("args", req.Args); err != nil {
		return none, err
	}
	out := engine.EvaluateRequest{Pack: pack, Script: []byte(req.Script), Args: req.Args, Stdin: []byte(req.Stdin)}
	if out.EvaluatorFiles, err = parseFiles("evaluator_files", req.EvaluatorFiles, pack.Source); err != nil {
		return none, err
	}
	if out.Files, err = parseFiles("files", req.Files, ""); err != nil {
		return none, err
	}
	if out.Limits, err = s.limits("limits", req.Limits, pack.Run.Limits); err != nil {
		return none, err
	}
	return out, nil
}

func (s *Server) pack(id string) (*language.Pack, error) {
	if id == "" {
		return nil, invalid("language", "is required")
	}
	pack, ok := s.config.Packs[id]
	if !ok {
		return nil, invalid("language", "%q is not installed", id)
	}
	return pack, nil
}

func (s *Server) limits(field string, requested, defaults language.Limits) (language.Limits, error) {
	maximum := s.config.MaxLimits
	out := defaults
	for _, limit := range []struct {
		name                        string
		requested, minimum, maximum int
		out                         *int
	}{
		{"time_ms", requested.TimeMS, minLimits.TimeMS, maximum.TimeMS, &out.TimeMS},
		{"memory_mb", requested.MemoryMB, minLimits.MemoryMB, maximum.MemoryMB, &out.MemoryMB},
		{"processes", requested.Processes, minLimits.Processes, maximum.Processes, &out.Processes},
		{"output_kb", requested.OutputKB, minLimits.OutputKB, maximum.OutputKB, &out.OutputKB},
	} {
		if limit.requested == 0 {
			continue
		}
		if limit.requested < limit.minimum || limit.requested > limit.maximum {
			return out, invalid(field+"."+limit.name, "must be between %d and %d", limit.minimum, limit.maximum)
		}
		*limit.out = limit.requested
	}
	return out, nil
}

// parseFiles rejects paths outside the workspace, duplicate names and the
// reserved name.
func parseFiles(field string, files []file, reserved string) ([]sandbox.File, error) {
	seen := map[string]bool{}
	if reserved != "" {
		seen[reserved] = true
	}
	out := make([]sandbox.File, 0, len(files)+1)
	for i, f := range files {
		name := fmt.Sprintf("%s[%d].name", field, i)
		clean := filepath.Clean(f.Name)
		if f.Name == "" || clean == "." || !filepath.IsLocal(f.Name) || strings.ContainsRune(f.Name, 0) || len(f.Name) > 255 {
			return nil, invalid(name, "must be a relative path inside the workspace")
		}
		if seen[clean] {
			return nil, invalid(name, "%q is used twice", clean)
		}
		seen[clean] = true
		content := []byte(f.Content)
		switch f.Encoding {
		case "", "text":
		case "base64":
			decoded, err := base64.StdEncoding.DecodeString(f.Content)
			if err != nil {
				return nil, invalid(fmt.Sprintf("%s[%d].content", field, i), "is not valid base64")
			}
			content = decoded
		default:
			return nil, invalid(fmt.Sprintf("%s[%d].encoding", field, i), "must be text or base64")
		}
		out = append(out, sandbox.File{Name: clean, Content: content})
	}
	for name := range seen {
		for dir := filepath.Dir(name); dir != "."; dir = filepath.Dir(dir) {
			if seen[dir] {
				return nil, invalid(field, "%q is both a file and a folder", dir)
			}
		}
	}
	return out, nil
}

func checkArgs(field string, args []string) error {
	if len(args) > maxArgs {
		return invalid(field, "must have at most %d entries", maxArgs)
	}
	for _, arg := range args {
		if len(arg) > maxArgSize || strings.ContainsRune(arg, 0) {
			return invalid(field, "has an entry that is too long or contains a zero byte")
		}
	}
	return nil
}
