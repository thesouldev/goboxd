// Command goboxd is the Go sandbox daemon.
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/thesouldev/goboxd/internal/api"
	"github.com/thesouldev/goboxd/internal/config"
	"github.com/thesouldev/goboxd/internal/sandbox"
	"github.com/thesouldev/goboxd/internal/stats"
	"github.com/thesouldev/goboxd/internal/worker"
)

func main() {
	var cfgPath string
	flag.StringVar(&cfgPath, "config", "", "path to server config YAML (optional)")
	flag.Parse()

	// --- load server config ---
	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// --- configure logger ---
	var handler slog.Handler
	if cfg.LogFormat == "json" {
		handler = slog.NewJSONHandler(os.Stdout, nil)
	} else {
		handler = slog.NewTextHandler(os.Stdout, nil)
	}
	slog.SetDefault(slog.New(handler))

	slog.Info("goboxd starting",
		"port", cfg.Port,
		"max_concurrent_jobs", cfg.MaxConcurrentJobs,
		"nsjail", cfg.NsjailPath,
		"languages_file", cfg.LanguagesFile,
	)

	// --- load language registry ---
	registry, err := config.LoadRegistry(cfg.LanguagesFile)
	if err != nil {
		log.Fatalf("languages: %v", err)
	}
	slog.Info("languages loaded", "count", len(registry.Languages))

	// --- ensure jail dir exists ---
	if err := sandbox.EnsureJailDir(cfg.JailDir); err != nil {
		log.Fatalf("jail dir: %v", err)
	}

	// --- sweep orphan directories from prior runs ---
	maxAge := time.Duration(cfg.OrphanMaxAgeMin) * time.Minute
	sandbox.SweepOrphans(cfg.JailDir, maxAge)

	// --- run startup validation (nsjail + language smoke probes) ---
	probeResult := config.ValidateStartup(cfg, registry)
	if !probeResult.AllHealthy() {
		// Log errors but do not exit — /readyz will report degraded.
		// The daemon can still serve requests for healthy languages.
		slog.Warn("startup probe: some components are not healthy")
		if !probeResult.Nsjail.OK {
			slog.Error("nsjail probe failed", "error", probeResult.Nsjail.Error)
		}
		for id, lp := range probeResult.Languages {
			if !lp.OK {
				slog.Error("language probe failed", "language", id, "error", lp.Error)
			}
		}
	} else {
		slog.Info("startup probe: all components healthy")
	}

	// Cache the last probe result and expose it via a closure so handlers
	// can call it without re-running probes on every request.
	// /readyz re-probes on each call to give live status.
	startupProbe := func() config.StartupResult {
		return config.ValidateStartup(cfg, registry)
	}

	// --- build dependencies ---
	st := &stats.Stats{}
	pool := worker.New(cfg.MaxConcurrentJobs)

	deps := api.Deps{
		Cfg:          cfg,
		Registry:     registry,
		Pool:         pool,
		Stats:        st,
		StartupProbe: startupProbe,
	}

	router := api.NewRouter(deps)

	// --- start HTTP server ---
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.Port),
		Handler:      router,
		ReadTimeout:  120 * time.Second,
		WriteTimeout: 120 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Graceful shutdown on SIGINT / SIGTERM.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		slog.Info("listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	<-sigCh
	slog.Info("shutdown signal received")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("shutdown: %v", err)
	}
	slog.Info("server stopped")
}
