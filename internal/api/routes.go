package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

func Routes(ctx *AppContext) http.Handler {

	r := chi.NewRouter()

	// Health endpoints
	r.Get("/healthz", HealthHandler())
	r.Get("/readyz", ReadyzHandler(ctx))
	r.Get("/info", InfoHandler(ctx))

	// Judge endpoints
	r.Post("/run", RunHandler(ctx))
	r.Get("/jobs/{id}", JobHandler(ctx))

	// Metrics
	r.Get("/metrics", MetricsHandler(ctx))

	// Dashboard/static frontend
	fileServer := http.FileServer(http.Dir("./web"))

	r.Handle("/*", http.StripPrefix("/", fileServer))

	return r
}
