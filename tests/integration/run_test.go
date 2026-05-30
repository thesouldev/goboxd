//go:build integration

package integration_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
)

// baseURL is the server under test. Defaults to localhost:8080.
func baseURL() string {
	if v := os.Getenv("GOBOXD_URL"); v != "" {
		return v
	}
	return "http://localhost:8080"
}

func postRun(t *testing.T, body map[string]any) map[string]any {
	t.Helper()
	raw, err := json.Marshal(body)
	if err != nil {
		t.Fatalf("marshal request: %v", err)
	}
	resp, err := http.Post(baseURL()+"/run", "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("POST /run: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", resp.StatusCode)
	}
	var result map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return result
}

func assertStatus(t *testing.T, result map[string]any, want string) {
	t.Helper()
	got, ok := result["status"].(string)
	if !ok {
		t.Fatalf("no status field in response: %v", result)
	}
	if got != want {
		t.Errorf("status = %q, want %q\nfull response: %v", got, want, result)
	}
}

func TestIntegration_Healthz(t *testing.T) {
	resp, err := http.Get(baseURL() + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		t.Errorf("expected 200, got %d", resp.StatusCode)
	}
}

func TestIntegration_Python3(t *testing.T) {
	result := postRun(t, map[string]any{
		"language": "py3",
		"source":   "print('hello, world')",
		"tests": []map[string]any{
			{"stdin": "", "expected_stdout": "hello, world\n"},
		},
	})
	assertStatus(t, result, "accepted")
}

func TestIntegration_Bash(t *testing.T) {
	result := postRun(t, map[string]any{
		"language": "bash",
		"source":   "echo 'hello, world'",
		"tests": []map[string]any{
			{"stdin": "", "expected_stdout": "hello, world\n"},
		},
	})
	assertStatus(t, result, "accepted")
}

func TestIntegration_Node(t *testing.T) {
	result := postRun(t, map[string]any{
		"language": "node",
		"source":   "console.log('hello, world')",
		"tests": []map[string]any{
			{"stdin": "", "expected_stdout": "hello, world\n"},
		},
	})
	assertStatus(t, result, "accepted")
}

func TestIntegration_C(t *testing.T) {
	src := `#include <stdio.h>
int main(void) { printf("hello, world\n"); return 0; }
`
	result := postRun(t, map[string]any{
		"language": "c",
		"source":   src,
		"tests": []map[string]any{
			{"stdin": "", "expected_stdout": "hello, world\n"},
		},
	})
	assertStatus(t, result, "accepted")
}

func TestIntegration_Cpp(t *testing.T) {
	src := `#include <iostream>
int main() { std::cout << "hello, world" << std::endl; return 0; }
`
	result := postRun(t, map[string]any{
		"language": "cpp",
		"source":   src,
		"tests": []map[string]any{
			{"stdin": "", "expected_stdout": "hello, world\n"},
		},
	})
	assertStatus(t, result, "accepted")
}

func TestIntegration_Java(t *testing.T) {
	src := `public class Main {
    public static void main(String[] args) {
        System.out.println("hello, world");
    }
}
`
	result := postRun(t, map[string]any{
		"language":          "java",
		"source":            src,
		"source_filename":   "Main.java",
		"artifact_filename": "Main",
		"tests": []map[string]any{
			{"stdin": "", "expected_stdout": "hello, world\n"},
		},
	})
	assertStatus(t, result, "accepted")
}

func TestIntegration_Verilog(t *testing.T) {
	src := `module main;
  initial begin
    $display("hello, world");
    $finish;
  end
endmodule
`
	result := postRun(t, map[string]any{
		"language": "verilog",
		"source":   src,
		"tests": []map[string]any{
			{"stdin": "", "expected_stdout": "hello, world\n"},
		},
	})
	assertStatus(t, result, "accepted")
}

// --- Security tests ---

func TestIntegration_Security_PathTraversal(t *testing.T) {
	raw, _ := json.Marshal(map[string]any{
		"language":        "py3",
		"source":          "print(1)",
		"source_filename": "../../etc/passwd",
		"tests":           []map[string]any{{"stdin": "", "expected_stdout": "1\n"}},
	})
	resp, err := http.Post(baseURL()+"/run", "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("POST /run: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 for path traversal filename, got %d", resp.StatusCode)
	}
}

func TestIntegration_Security_DisallowedFlag(t *testing.T) {
	raw, _ := json.Marshal(map[string]any{
		"language": "cpp",
		"source":   "#include <iostream>\nint main(){std::cout<<1;}",
		"build":    map[string]any{"flags": []string{"-fplugin=evil.so"}},
		"tests":    []map[string]any{{"stdin": "", "expected_stdout": "1"}},
	})
	resp, err := http.Post(baseURL()+"/run", "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("POST /run: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 for disallowed flag, got %d", resp.StatusCode)
	}
}

func TestIntegration_Security_OversizeBody(t *testing.T) {
	bigSource := make([]byte, 300*1024) // 300 KiB > 256 KiB limit
	for i := range bigSource {
		bigSource[i] = 'A'
	}
	raw, _ := json.Marshal(map[string]any{
		"language": "py3",
		"source":   string(bigSource),
		"tests":    []map[string]any{{"stdin": "", "expected_stdout": ""}},
	})
	resp, err := http.Post(baseURL()+"/run", "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("POST /run: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 for oversize source, got %d", resp.StatusCode)
	}
}

func TestIntegration_WrongOutput(t *testing.T) {
	result := postRun(t, map[string]any{
		"language": "py3",
		"source":   "print('HI')",
		"tests": []map[string]any{
			{"stdin": "", "expected_stdout": "hi\n"},
		},
	})
	assertStatus(t, result, "wrong_output")
}

func TestIntegration_MultipleTests(t *testing.T) {
	result := postRun(t, map[string]any{
		"language": "py3",
		"source":   "x = int(input()); print(x * 2)",
		"tests": []map[string]any{
			{"stdin": "3\n", "expected_stdout": "6\n"},
			{"stdin": "7\n", "expected_stdout": "14\n"},
			{"stdin": "0\n", "expected_stdout": "0\n"},
		},
	})
	assertStatus(t, result, "accepted")
}

func TestIntegration_UnknownLanguage(t *testing.T) {
	raw, _ := json.Marshal(map[string]any{
		"language": "brainfuck",
		"source":   "+++",
		"tests":    []map[string]any{{"stdin": "", "expected_stdout": ""}},
	})
	resp, err := http.Post(baseURL()+"/run", "application/json", bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("POST /run: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("expected 400 for unknown language, got %d", resp.StatusCode)
	}
	_ = fmt.Sprintf // avoid unused import
}
