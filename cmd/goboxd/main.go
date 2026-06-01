// goboxd is an HTTP service that compiles and runs untrusted code inside
// isolated nsjail sandboxes and returns per-test results.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/thesouldev/goboxd/internal/api"
	"github.com/thesouldev/goboxd/internal/config"
	"github.com/thesouldev/goboxd/internal/language"
	"github.com/thesouldev/goboxd/internal/runner"
)

func main() {
	// Determine config path from environment or use default.
	configPath := os.Getenv("GOBOXD_CONFIG")
	if configPath == "" {
		configPath = "languages.yaml"
	}

	// Determine nsjail path.
	nsjailPath := os.Getenv("GOBOXD_NSJAIL_PATH")
	if nsjailPath == "" {
		nsjailPath = "/usr/local/bin/nsjail"
	}

	// Load configuration.
	cfg, err := config.Load(configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Build the language registry.
	registry := language.NewRegistry(cfg.Languages)
	log.Printf("Loaded %d language(s): %v", len(registry.IDs()), registry.IDs())

	// Create the execution runner.
	exec := runner.New(nsjailPath)

	// Build the HTTP handler.
	handler := api.NewHandler(registry, exec)
	router := api.NewRouter(handler, cfg.Server.MaxRequestBody)

	// Configure the server.
	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       120 * time.Second,
		MaxHeaderBytes:    1 << 20, // 1 MiB
	}

	// Start server in a goroutine.
	go func() {
		log.Printf("goboxd listening on %s", addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	sig := <-quit
	log.Printf("Received %s, shutting down...", sig)

	// Give outstanding requests 30 seconds to complete.
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Forced shutdown: %v", err)
	}
	log.Println("Server stopped")
}
