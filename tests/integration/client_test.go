//go:build integration

// Package integration tests a running goboxd over HTTP.
package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"testing"
	"time"
)

type object = map[string]any

type command struct {
	Status   string `json:"status"`
	Match    string `json:"match"`
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
	CPUMS    int    `json:"cpu_ms"`
	WallMS   int    `json:"wall_ms"`
	MemoryKB int    `json:"memory_kb"`
}

type runResult struct {
	Status  string    `json:"status"`
	Compile *command  `json:"compile"`
	Tests   []command `json:"tests"`
}

var client = &http.Client{Timeout: 2 * time.Minute}

func TestMain(m *testing.M) {
	if os.Getenv("GOBOXD_URL") == "" {
		fmt.Println("GOBOXD_URL is not set; run this through make integration")
		os.Exit(1)
	}
	// The server listens only after all toolchains have been verified.
	for deadline := time.Now().Add(time.Minute); ; time.Sleep(200 * time.Millisecond) {
		status, _, _, err := request(context.Background(), http.MethodGet, "/readyz", nil)
		if err == nil && status == http.StatusOK {
			break
		}
		if time.Now().After(deadline) {
			fmt.Println("server did not become ready:", err)
			os.Exit(1)
		}
	}
	os.Exit(m.Run())
}

func request(ctx context.Context, method, path string, body any) (int, http.Header, []byte, error) {
	encoded, err := json.Marshal(body)
	if err != nil {
		return 0, nil, nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, os.Getenv("GOBOXD_URL")+path, bytes.NewReader(encoded))
	if err != nil {
		return 0, nil, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+os.Getenv("GOBOXD_TOKEN"))
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(resp.Body)
	return resp.StatusCode, resp.Header, data, err
}

func post(t *testing.T, path string, body, out any) {
	t.Helper()
	status, _, data, err := request(t.Context(), http.MethodPost, path, body)
	if err != nil {
		t.Fatal(err)
	}
	if status != http.StatusOK {
		t.Fatalf("status = %d: %s", status, data)
	}
	if err := json.Unmarshal(data, out); err != nil {
		t.Fatal(err)
	}
}

// runCode executes source with a single test and returns its result.
func runCode(t *testing.T, language, source, stdin string, limits object) command {
	t.Helper()
	var result runResult
	post(t, "/v1/run", object{
		"language": language, "source": source, "run": object{"limits": limits}, "tests": []object{{"stdin": stdin}},
	}, &result)
	if len(result.Tests) != 1 {
		t.Fatalf("result = %+v, compile = %+v", result, result.Compile)
	}
	return result.Tests[0]
}
