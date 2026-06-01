package api

import (
	"net/http"

	"log/slog"

	"github.com/go-chi/chi/v5"
	"github.com/thesouldev/goboxd/internal/queue"
)

func NewRouter(handler *Handler, logger *slog.Logger, sem *queue.Semaphore, maxBodyBytes int64) http.Handler {
	r := chi.NewRouter()
	r.Use(BodyLimit(maxBodyBytes))
	r.Use(RequestID)
	r.Use(Logger(logger))
	r.Use(ConcurrencyGate(sem))

	r.Get("/healthz", handler.Healthz)
	r.Get("/readyz", handler.Readyz)
	r.Get("/info", handler.Info)
	r.Post("/run", handler.Run)

	return r
}
