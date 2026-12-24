//go:build integration

package integration

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

type installed struct {
	Languages []struct {
		ID      string          `json:"id"`
		Version string          `json:"version"`
		Compile json.RawMessage `json:"compile_limits"`
	} `json:"languages"`
}

// TestToolchains runs the sample programs of every installed language.
func TestToolchains(t *testing.T) {
	_, _, data, err := request(t.Context(), http.MethodGet, "/v1/languages", nil)
	if err != nil {
		t.Fatal(err)
	}
	var list installed
	if err := json.Unmarshal(data, &list); err != nil || len(list.Languages) == 0 {
		t.Fatalf("languages = %s, err = %v", data, err)
	}
	for _, language := range list.Languages {
		t.Run(language.ID, func(t *testing.T) {
			t.Logf("version: %s", language.Version)
			broken := "runtime_error"
			if language.Compile != nil {
				broken = "compile_error"
			}
			tests := []struct {
				program, want string
				limits        object
			}{
				{"echo", "ok", nil},
				{"broken", broken, nil},
				{"loop", "time_limit", object{"time_ms": 1500}},
				{"memory", "memory_limit", nil},
			}
			for _, tt := range tests {
				t.Run(tt.program, func(t *testing.T) {
					t.Parallel()
					var result runResult
					post(t, "/v1/run", object{
						"language": language.ID,
						"source":   sample(t, language.ID, tt.program),
						"run":      object{"limits": tt.limits},
						"tests":    []object{{"stdin": "world\n", "expected": "hello world\n"}},
					}, &result)
					if result.Status != tt.want {
						t.Errorf("status = %s, want %s\ncompile: %+v\ntests: %+v", result.Status, tt.want, result.Compile, result.Tests)
					}
				})
			}
		})
	}
}

func sample(t *testing.T, language, program string) string {
	t.Helper()
	var files []string
	for _, folder := range []string{"../../toolchains", "../../examples/toolchains"} {
		found, err := filepath.Glob(filepath.Join(folder, language, "testdata", program+".*"))
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, found...)
	}
	if len(files) != 1 {
		t.Fatalf("%s needs one testdata/%s file, found %v", language, program, files)
	}
	data, err := os.ReadFile(files[0]) //nolint:gosec
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}
