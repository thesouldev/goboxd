package main

import (
	"errors"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/thesouldev/goboxd/internal/api"
	"github.com/thesouldev/goboxd/internal/config"
	"github.com/thesouldev/goboxd/internal/executor"
	"github.com/thesouldev/goboxd/internal/queue"
	"github.com/thesouldev/goboxd/internal/stats"
)

var (
	Version = "dev"
	Commit  = "unknown"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))

	configPath := getenv("LANGUAGES_CONFIG", "config/languages.yaml")
	reg, err := config.LoadRegistry(configPath)
	if err != nil {
		logger.Error("failed to load registry", slog.String("error", err.Error()))
		os.Exit(1)
	}

	concurrency := getenvInt("EXECUTION_CONCURRENCY_LIMIT", runtime.NumCPU())
	maxBodyBytes := getenvInt64("MAX_BODY_BYTES", api.DefaultMaxBodyBytes())

	exec := executor.New()
	stats := &stats.Stats{}
	sem := queue.New(concurrency)
	build := api.BuildInfo{Version: Version, Commit: Commit, GoVersion: runtime.Version()}
	handler := api.NewHandler(reg, exec, stats, build, concurrency)
	router := api.NewRouter(handler, logger, sem, maxBodyBytes)

	go sweepTempDirs(logger, "goboxd-", 10*time.Minute)

	addr := getenv("HTTP_ADDR", ":8080")
	srv := &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	logger.Info("starting server", slog.String("addr", addr))
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server stopped", slog.String("error", err.Error()))
		os.Exit(1)
	}
}

func sweepTempDirs(logger *slog.Logger, prefix string, olderThan time.Duration) {
	entries, err := os.ReadDir(os.TempDir())
	if err != nil {
		logger.Warn("temp sweep failed", slog.String("error", err.Error()))
		return
	}

	cutoff := time.Now().Add(-olderThan)
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasPrefix(entry.Name(), prefix) {
			continue
		}
		path := filepath.Join(os.TempDir(), entry.Name())
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if info.ModTime().Before(cutoff) {
			_ = os.RemoveAll(path)
		}
	}
}

func getenv(key, fallback string) string {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	return val
}

func getenvInt(key string, fallback int) int {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	parsed, err := strconv.Atoi(val)
	if err != nil {
		return fallback
	}
	return parsed
}

func getenvInt64(key string, fallback int64) int64 {
	val := strings.TrimSpace(os.Getenv(key))
	if val == "" {
		return fallback
	}
	parsed, err := strconv.ParseInt(val, 10, 64)
	if err != nil {
		return fallback
	}
	return parsed
}
