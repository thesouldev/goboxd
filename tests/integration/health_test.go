//go:build integration

// Package integration tests a running goboxd over HTTP.
package integration

import (
	"net/http"
	"os"
	"testing"
	"time"
)

func TestHealth(t *testing.T) {
	base := os.Getenv("GOBOXD_URL")
	if base == "" {
		t.Fatal("GOBOXD_URL is not set; run this through make integration")
	}
	client := &http.Client{Timeout: 2 * time.Second}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, base+"/healthz", nil)
	if err != nil {
		t.Fatal(err)
	}

	// The server may still be starting.
	var lastErr error
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); time.Sleep(200 * time.Millisecond) {
		resp, err := client.Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("status = %d, want 200", resp.StatusCode)
		}
		return
	}
	t.Fatalf("server not reachable: %v", lastErr)
}
