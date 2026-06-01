package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"strconv"
	"time"

	"log/slog"

	"github.com/thesouldev/goboxd/internal/queue"
)

type ctxKey string

const (
	ctxRequestID ctxKey = "request_id"
	ctxQueueMs   ctxKey = "queue_ms"
)

func BodyLimit(maxBytes int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
			next.ServeHTTP(w, r)
		})
	}
}

func RequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reqID := newRequestID()
		ctx := context.WithValue(r.Context(), ctxRequestID, reqID)
		w.Header().Set("X-Request-ID", reqID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func Logger(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			rec := &statusRecorder{ResponseWriter: w, status: http.StatusOK}

			next.ServeHTTP(rec, r)

			queueMs, _ := r.Context().Value(ctxQueueMs).(int64)
			reqID, _ := r.Context().Value(ctxRequestID).(string)

			logger.Info("request complete",
				slog.String("request_id", reqID),
				slog.String("method", r.Method),
				slog.String("path", r.URL.Path),
				slog.Int("status", rec.status),
				slog.Int64("duration_ms", time.Since(start).Milliseconds()),
				slog.Int64("queue_ms", queueMs),
				slog.String("language", rec.language),
			)
		})
	}
}

func ConcurrencyGate(sem *queue.Semaphore) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()
			if err := sem.Acquire(r.Context()); err != nil {
				w.WriteHeader(http.StatusServiceUnavailable)
				return
			}
			queueMs := time.Since(start).Milliseconds()
			ctx := context.WithValue(r.Context(), ctxQueueMs, queueMs)
			w.Header().Set("X-Queue-Time-Ms", formatInt(queueMs))

			defer sem.Release()
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

type statusRecorder struct {
	http.ResponseWriter
	status   int
	language string
}

type languageSetter interface {
	SetLanguage(string)
}

func (r *statusRecorder) WriteHeader(code int) {
	r.status = code
	r.ResponseWriter.WriteHeader(code)
}

func (r *statusRecorder) SetLanguage(lang string) {
	r.language = lang
}

func newRequestID() string {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "unknown"
	}
	return hex.EncodeToString(buf)
}

func formatInt(v int64) string {
	return strconv.FormatInt(v, 10)
}

func setLanguage(w http.ResponseWriter, lang string) {
	if setter, ok := w.(languageSetter); ok {
		setter.SetLanguage(lang)
	}
}
