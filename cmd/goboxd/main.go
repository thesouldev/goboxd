package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
)

// RequestPayload represents the incoming JSON containing the Go code
type RequestPayload struct {
	Code string `json:"code"`
}

// ResponsePayload is what we send back to the user
type ResponsePayload struct {
	Output string `json:"output"`
	Error  string `json:"error,omitempty"`
}

func executeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// 1. Parse incoming code
	var req RequestPayload
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		sendJSONResponse(w, http.StatusBadRequest, ResponsePayload{Error: "Invalid JSON"})
		return
	}

	// 2. Create an isolated temporary directory for this specific execution
	tempDir, err := os.MkdirTemp("", "sandbox-*")
	if err != nil {
		sendJSONResponse(w, http.StatusInternalServerError, ResponsePayload{Error: "Failed to create sandbox environment"})
		return
	}
	defer os.RemoveAll(tempDir) // Security: Always clean up files after execution

	// 3. Write the untrusted code to a file
	codePath := filepath.Join(tempDir, "main.go")
	if err := os.WriteFile(codePath, []byte(req.Code), 0644); err != nil {
		sendJSONResponse(w, http.StatusInternalServerError, ResponsePayload{Error: "Failed to write code"})
		return
	}

	// 4. Compile the code (no execution yet, just building the binary)
	binaryPath := filepath.Join(tempDir, "prog")
	buildCmd := exec.Command("go", "build", "-o", binaryPath, codePath)
	if buildErr, err := buildCmd.CombinedOutput(); err != nil {
		sendJSONResponse(w, http.StatusBadRequest, ResponsePayload{Error: "Compilation Error:\n" + string(buildErr)})
		return
	}

	// 5. Execute the binary with SECURITY CONSTRAINTS
	// Security: Prevent infinite loops by enforcing a strict 3-second timeout
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	runCmd := exec.CommandContext(ctx, binaryPath)

	// Security: Linux Namespace Isolation (Requires Linux)
	// CLONE_NEWNET isolates the network so the malicious code cannot make HTTP requests.
	// CLONE_NEWPID isolates the process ID space.
	runCmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWNET | syscall.CLONE_NEWPID,
	}

	output, err := runCmd.CombinedOutput()

	// Handle timeout specifically
	if ctx.Err() == context.DeadlineExceeded {
		sendJSONResponse(w, http.StatusRequestTimeout, ResponsePayload{Error: "Execution timed out (infinite loop detected)"})
		return
	}

	if err != nil {
		sendJSONResponse(w, http.StatusInternalServerError, ResponsePayload{Error: string(output) + "\n" + err.Error()})
		return
	}

	// 6. Return successful output
	sendJSONResponse(w, http.StatusOK, ResponsePayload{Output: string(output)})
}

func sendJSONResponse(w http.ResponseWriter, status int, payload ResponsePayload) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(payload)
}

func main() {
	http.HandleFunc("/execute", executeHandler)
	log.Println("Sandbox API running on port 8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
