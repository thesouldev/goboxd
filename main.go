package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

// RunRequest defines the incoming JSON structure
type RunRequest struct {
	Language string `json:"language"`
	Code     string `json:"code"`
}

// RunResponse defines the outgoing JSON structure
type RunResponse struct {
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
	Error  string `json:"error,omitempty"`
}

func main() {
	mux := http.NewServeMux()

	// Stage 1 Routes
	mux.HandleFunc("GET /healthz", handleHealthz)
	mux.HandleFunc("POST /run", handleRun)

	log.Println("goboxd engine listening on :8080...")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

// handleHealthz returns a simple 200 OK status
func handleHealthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("200 OK"))
}

// handleRun processes code execution payloads
func handleRun(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req RunRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON payload", http.StatusBadRequest)
		return
	}

	// Validate language scope for Stage 1
	if req.Language != "python" && req.Language != "cpp" {
		http.Error(w, "Unsupported language. Use 'python' or 'cpp'.", http.StatusBadRequest)
		return
	}

	// Execute the untrusted code
	stdout, stderr, err := executeInSandbox(req.Language, req.Code)

	resp := RunResponse{
		Stdout: stdout,
		Stderr: stderr,
	}
	if err != nil {
		resp.Error = err.Error()
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(resp)
}

// executeInSandbox manages files and runs the compiler/interpreter sub-processes
func executeInSandbox(lang, code string) (string, string, error) {
	// 1. Create a temporary directory isolated inside the container space
	tmpDir, err := os.MkdirTemp("", "goboxd-*")
	if err != nil {
		return "", "", fmt.Errorf("failed to create sandbox environment: %w", err)
	}
	defer os.RemoveAll(tmpDir) // Clean up all files after execution terminates

	// 2. Set strict time constraints (5-second timeout protection)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var stdoutBuf, stderrBuf bytes.Buffer

	switch lang {
	case "python":
		tmpFile := filepath.Join(tmpDir, "solution.py")
		if err := os.WriteFile(tmpFile, []byte(code), 0644); err != nil {
			return "", "", fmt.Errorf("failed to write source file: %w", err)
		}

		cmd := exec.CommandContext(ctx, "python3", tmpFile)
		cmd.Stdout = &stdoutBuf
		cmd.Stderr = &stderrBuf

		err := cmd.Run()
		if ctx.Err() == context.DeadlineExceeded {
			return "", "", fmt.Errorf("execution timed out (5s limit)")
		}
		return stdoutBuf.String(), stderrBuf.String(), err

	case "cpp":
		srcFile := filepath.Join(tmpDir, "main.cpp")
		binFile := filepath.Join(tmpDir, "main_bin")
		if err := os.WriteFile(srcFile, []byte(code), 0644); err != nil {
			return "", "", fmt.Errorf("failed to write source file: %w", err)
		}

		// Phase A: Compilation using g++
		compileCmd := exec.CommandContext(ctx, "g++", srcFile, "-o", binFile)
		var compileStderr bytes.Buffer
		compileCmd.Stderr = &compileStderr

		if err := compileCmd.Run(); err != nil {
			return "", compileStderr.String(), fmt.Errorf("compilation failed")
		}

		// Phase B: Execution of the compiled binary
		runCmd := exec.CommandContext(ctx, binFile)
		runCmd.Stdout = &stdoutBuf
		runCmd.Stderr = &stderrBuf

		err := runCmd.Run()
		if ctx.Err() == context.DeadlineExceeded {
			return "", "", fmt.Errorf("execution timed out (5s limit)")
		}
		return stdoutBuf.String(), stderrBuf.String(), err
	}

	return "", "", fmt.Errorf("unsupported runtime")
}