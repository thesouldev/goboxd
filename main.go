package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/mohitgitgeek/goboxd/internal/execution"
	"github.com/mohitgitgeek/goboxd/internal/httpapi"
)

func isValidFilename(name string) bool {
	if name == "" || strings.ContainsRune(name, '\x00') || filepath.IsAbs(name) {
		return false
	}
	clean := filepath.Clean(name)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(filepath.Separator)) {
		return false
	}
	for _, part := range strings.Split(clean, string(filepath.Separator)) {
		if strings.HasPrefix(part, ".") {
			return false
		}
	}
	return clean == name
}

func truncateOutput(output string, maxBytes int) string {
	if maxBytes <= 0 { return "" }
	if len(output) <= maxBytes { return output }
	return output[:maxBytes]
}

func main() {
	executor := execution.NewNSJailExecutor(os.Getenv("GOBOXD_NSJAIL_BIN"))
	server := httpapi.NewServer(executor, httpapi.ConfigFromEnv())
	log.Printf("goboxd listening on %s", server.Addr)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
