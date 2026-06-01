package main

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"runtime"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/goboxd/internal/api"
	"github.com/goboxd/internal/concurrency"
	"github.com/goboxd/internal/config"
	"github.com/goboxd/internal/runner"
)

// Set via ldflags at build time.
var (
	version = "0.1.0"
	commit  = "unknown"
)

func main() {
	// Structured JSON logging
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Load language config
	configPath := getEnv("GOBOXD_CONFIG_PATH", "config/languages.yaml")
	registry, err := config.LoadLanguages(configPath)
	if err != nil {
		slog.Error("failed to load languages config", "error", err)
		os.Exit(1)
	}
	slog.Info("loaded languages", "count", len(registry.Languages))

	// Configure concurrency
	maxJobs := runtime.NumCPU()
	if v := os.Getenv("GOBOXD_MAX_JOBS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			maxJobs = n
		}
	}
	sem := concurrency.NewSemaphore(maxJobs)
	slog.Info("concurrency configured", "max_jobs", maxJobs)

	// Configure jail base dir
	if v := os.Getenv("GOBOXD_JAIL_DIR"); v != "" {
		runner.JailBaseDir = v
	}
	if v := os.Getenv("GOBOXD_NSJAIL_PATH"); v != "" {
		runner.NsjailPath = v
	}

	// Ensure jail base dir exists (HOLE 2: no shell commands)
	if err := os.MkdirAll(runner.JailBaseDir, 0755); err != nil {
		slog.Error("failed to create jail base dir", "error", err)
		os.Exit(1)
	}

	// HOLE 7: Cleanup stale jails on startup
	runner.CleanupStaleJails()

	// Create server
	srv := api.NewServer(registry, sem, version, commit)

	// Setup router (chi chosen for lightweight routing with middleware support)
	r := chi.NewRouter()
	r.Use(middleware.Recoverer)
	r.Use(middleware.RealIP)

	r.Post("/run", srv.HandleRun)
	r.Get("/healthz", srv.HandleHealthz)
	r.Get("/readyz", srv.HandleReadyz)
	r.Get("/info", srv.HandleInfo)

	port := getEnv("GOBOXD_PORT", "8080")
	addr := fmt.Sprintf(":%s", port)
	slog.Info("starting server", "addr", addr, "version", version, "commit", commit)

	if err := http.ListenAndServe(addr, r); err != nil {
		slog.Error("server failed", "error", err)
		os.Exit(1)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
