package main

import (
	"net/http"
	"path/filepath"
	"time"

	"github.com/aditya-191005/goboxd/internal/api"
	"github.com/aditya-191005/goboxd/internal/config"
	"github.com/aditya-191005/goboxd/internal/queue"
	"github.com/aditya-191005/goboxd/internal/sandbox"
	"github.com/aditya-191005/goboxd/internal/store"
	"github.com/aditya-191005/goboxd/internal/util"
)

func main() {

	logger := util.NewLogger()

	// Cleanup stale workspaces from previous crashes/restarts
	sandbox.CleanupStaleWorkspaces(1 * time.Hour)

	logger.Info().
		Msg("stale workspace cleanup completed")

	// Load configuration
	configPath := filepath.Join(util.GetProjectRoot(), "configs", "languages.yaml")
	cfg, err := config.LoadConfig(configPath)
	if err != nil {

		logger.Fatal().
			Err(err).
			Msg("failed to load config")
	}

	// Build language registry
	registry := config.BuildRegistry(cfg)

	// Create result store
	resultStore := store.New()

	// Create worker queue
	jobQueue := queue.New(
		100,
		resultStore,
		registry,
	)

	// Start workers
	for i := 0; i < 4; i++ {

		go queue.StartWorker(
			i,
			jobQueue,
			logger,
		)
	}

	// App dependencies
	appCtx := &api.AppContext{
		Registry: registry,
		Queue:    jobQueue,
		Store:    resultStore,
	}

	logger.Info().
		Int("languages", len(cfg.Languages)).
		Msg("config loaded")

	// Build routes
	r := api.Routes(appCtx)

	// Apply middleware
	handler := api.LoggingMiddleware(logger)(
		api.RecoveryMiddleware(logger)(r),
	)

	logger.Info().
		Msg("server starting on :8080")

	// Start server
	if err := http.ListenAndServe(":8080", handler); err != nil {

		logger.Fatal().
			Err(err).
			Msg("server crashed")
	}
}
