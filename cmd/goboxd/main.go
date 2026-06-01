package main

import (
	"io"
	"log/slog"
	"net/http"
	"os"
	"time"

	"github.com/thesouldev/goboxd/internal/config"
	"github.com/thesouldev/goboxd/internal/logger"
	"github.com/thesouldev/goboxd/internal/parser"
	"github.com/thesouldev/goboxd/internal/runner"
)

func healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		_, _ = w.Write([]byte(`{"status":"ok"}`))

	}
}

func runHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {

		// TODO: global config var in internal/config/config.go
		cfg, err := config.LoadConfig("languages.yaml")
		if err != nil {
			slog.Error("Couldn't load registry file")
		}

		// TODO: simplify reading request body without loading it into string
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "Error reading request body", http.StatusInternalServerError)
			return
		}

		// Parse request flags, limits
		req, err := parser.Parse(cfg, string(body))
		if err != nil {
			if err.Error() == "non-allowed flag in request" {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
		}

		// Run (build + tests)
		result := runner.Run(req)
		if result != nil {
			slog.Error("hello")
		}

		// Return result
	}
}

func main() {
	// Setup logger
	env := os.Getenv("APP_ENV")        // e.g., "production" or "development"
	logLevel := os.Getenv("LOG_LEVEL") // e.g., "debug", "info", "error"

	// Initialize the app-wide logger
	logger.InitLogger(env, logLevel)

	slog.Info("Application is starting up...")

	// Create a request router
	mux := http.NewServeMux()

	// Register for /healthz endpoint
	mux.HandleFunc("/healthz", healthCheckHandler)

	mux.HandleFunc("/run", runHandler)
	server := &http.Server{
		Addr:         ":8080",
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}
	// Start listening on :8080
	if err := server.ListenAndServe(); err != nil {
		panic(err)
	}
}
