package api

import (
	"maps"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.yaml.in/yaml/v3"

	"github.com/thesouldev/goboxd/internal/engine"
	"github.com/thesouldev/goboxd/internal/language"
)

type schema struct {
	Properties map[string]schema `yaml:"properties"`
	Required   []string          `yaml:"required"`
	Enum       []string          `yaml:"enum"`
	Minimum    int               `yaml:"minimum"`
	MaxItems   int               `yaml:"maxItems"`
}

// TestOpenAPIMatchesTypes compares api/openapi.yaml with the types that are
// encoded and decoded.
func TestOpenAPIMatchesTypes(t *testing.T) {
	data, err := os.ReadFile("../../api/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var spec struct {
		Paths      map[string]any `yaml:"paths"`
		Components struct {
			Schemas map[string]schema `yaml:"schemas"`
		} `yaml:"components"`
	}
	if err := yaml.Unmarshal(data, &spec); err != nil {
		t.Fatal(err)
	}
	schemas := spec.Components.Schemas

	types := map[string]any{
		"RunRequest": runRequest{}, "VerifyRequest": verifyRequest{}, "File": file{}, "Test": testCase{},
		"Options": options{}, "Limits": language.Limits{}, "RunResponse": runResponse{}, "CommandResult": commandResponse{},
		"LanguagesResponse": languagesResponse{}, "Language": languageResponse{}, "ErrorResponse": errorResponse{},
		"Error": errorBody{}, "HealthResponse": healthResponse{},
	}
	for name, value := range types {
		var fields, always []string
		for field := range reflect.TypeOf(value).Fields() {
			tag, option, _ := strings.Cut(field.Tag.Get("json"), ",")
			fields = append(fields, tag)
			if option == "" {
				always = append(always, tag)
			}
		}
		slices.Sort(fields)
		if got := slices.Sorted(maps.Keys(schemas[name].Properties)); !slices.Equal(got, fields) {
			t.Errorf("%s has properties %q, want %q", name, got, fields)
		}
		response := strings.HasSuffix(name, "Response") || name == "CommandResult" || name == "Language" || name == "Error"
		if response && !slices.Equal(slices.Sorted(slices.Values(schemas[name].Required)), slices.Sorted(slices.Values(always))) {
			t.Errorf("%s requires %q, want %q", name, schemas[name].Required, always)
		}
	}

	statuses := []engine.Status{
		engine.StatusOK, engine.StatusOutputMismatch, engine.StatusCompileError, engine.StatusRuntimeError,
		engine.StatusTimeLimit, engine.StatusMemoryLimit, engine.StatusOutputLimit,
	}
	for _, status := range statuses {
		if !slices.Contains(schemas["Status"].Enum, string(status)) {
			t.Errorf("status %q is missing", status)
		}
	}
	if len(schemas["Status"].Enum) != len(statuses) {
		t.Errorf("statuses = %q", schemas["Status"].Enum)
	}
	limits := schemas["Limits"].Properties
	minimum := language.Limits{
		TimeMS: limits["time_ms"].Minimum, MemoryMB: limits["memory_mb"].Minimum,
		Processes: limits["processes"].Minimum, OutputKB: limits["output_kb"].Minimum,
	}
	if minimum != minLimits {
		t.Errorf("minimum limits = %+v, want %+v", minimum, minLimits)
	}
	if got := schemas["RunRequest"].Properties["tests"].MaxItems; got != maxEntries {
		t.Errorf("tests has at most %d entries, want %d", got, maxEntries)
	}
	paths := []string{"/healthz", "/readyz", "/v1/languages", "/v1/run", "/v1/verify"}
	if got := slices.Sorted(maps.Keys(spec.Paths)); !slices.Equal(got, paths) {
		t.Errorf("paths = %q", got)
	}
}
