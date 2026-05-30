// Package api contains all HTTP handlers and middleware for goboxd.
package api

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"

	"github.com/thesouldev/goboxd/internal/config"
	"github.com/thesouldev/goboxd/internal/stats"
	"github.com/thesouldev/goboxd/internal/worker"
)

// Deps groups all dependencies the router needs.
type Deps struct {
	Cfg          *config.ServerConfig
	Registry     *config.Registry
	Pool         *worker.Pool
	Stats        *stats.Stats
	StartupProbe func() config.StartupResult
}

// NewRouter wires the chi router with all routes and middleware.
func NewRouter(d Deps) http.Handler {
	r := chi.NewRouter()

	// Structured request logging.
	r.Use(requestLogger(d.Stats))
	// Inject a unique request ID into the context and response header.
	r.Use(chimiddleware.RequestID)
	// Limit request body size — security fix #4.
	r.Use(bodySizeLimiter(d.Cfg.MaxSourceBytes * 4)) // generous envelope limit

	r.Get("/healthz", healthzHandler())
	r.Get("/readyz", readyzHandler(d))
	r.Get("/info", infoHandler(d))
	r.Post("/run", runHandler(d))

	return r
}

// writeJSON writes v as JSON with the given status code.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(v)
}

// writeError writes a spec-compliant error object.
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, map[string]any{
		"error": map[string]string{
			"code":    code,
			"message": message,
		},
	})
}

// requestLogger returns a middleware that writes one structured JSON log line
// per request with request_id, method, path, status, duration, and language.
// Bonus: structured request logs.
func requestLogger(s *stats.Stats) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			ww := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
			next.ServeHTTP(ww, r)
			slog.Info("request",
				"request_id", chimiddleware.GetReqID(r.Context()),
				"method", r.Method,
				"path", r.URL.Path,
				"status", ww.Status(),
				"duration_ms", time.Since(start).Milliseconds(),
				"bytes", ww.BytesWritten(),
			)
			_ = s // stats updated per-job in the run handler
		})
	}
}

// bodySizeLimiter limits the request body to maxBytes.
// Security fix #4: no unbounded request bodies.
func bodySizeLimiter(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			next.ServeHTTP(w, r)
		})
	}
}
