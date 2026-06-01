package api

import (
	"net/http"
)

// NewRouter builds the HTTP route table with middleware.
func NewRouter(h *Handler, maxBodyBytes int) http.Handler {
	mux := http.NewServeMux()

	// Health endpoint — no body limit needed.
	mux.HandleFunc("GET /healthz", h.Healthz)

	// Run endpoint — POST only, with body size limit.
	mux.HandleFunc("POST /run", func(w http.ResponseWriter, r *http.Request) {
		// Enforce request body size limit to prevent resource exhaustion.
		r.Body = http.MaxBytesReader(w, r.Body, int64(maxBodyBytes))
		h.Run(w, r)
	})

	// Wrap with common middleware.
	var handler http.Handler = mux
	handler = recoveryMiddleware(handler)
	handler = loggingMiddleware(handler)

	return handler
}

// recoveryMiddleware catches panics and returns 500 instead of crashing.
func recoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				writeError(w, http.StatusInternalServerError, "internal_error", "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// loggingMiddleware logs each request.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
	})
}
