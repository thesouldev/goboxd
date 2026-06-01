// Package api contains HTTP routing and handlers.
package api

import (
	"fmt"
	"log"
	"net/http"
	"time"

	"goboxd/internal/config"
	"goboxd/internal/language"
	"goboxd/internal/runner"
)

const readHeaderTimeout = 5 * time.Second
const requestEnvelopeBytes = 64 * 1024

// Server owns the HTTP routes for goboxd.
type Server struct {
	cfg       config.Config
	logger    *log.Logger
	languages *language.Registry
	runner    runner.Runner
	mux       *http.ServeMux
}

// NewServer wires the Stage 1 HTTP routes.
func NewServer(cfg config.Config, logger *log.Logger) *Server {
	if logger == nil {
		logger = log.Default()
	}

	server := &Server{
		cfg:       cfg,
		logger:    logger,
		languages: language.DefaultRegistry(),
		runner:    runner.NewSandboxedRunner(cfg.JailRoot, cfg.MaxCapturedStdoutBytes, cfg.MaxCapturedStderrBytes),
		mux:       http.NewServeMux(),
	}
	server.routes()

	return server
}

// Addr returns the address used by ListenAndServe.
func (s *Server) Addr() string {
	return fmt.Sprintf(":%s", s.cfg.Port)
}

// ListenAndServe starts the HTTP server.
func (s *Server) ListenAndServe() error {
	httpServer := &http.Server{
		Addr:              s.Addr(),
		Handler:           s.Handler(),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	return httpServer.ListenAndServe()
}

// Handler returns the server's request handler with access logging.
func (s *Server) Handler() http.Handler {
	return s.logRequests(s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("/healthz", s.handleHealthz)
	s.mux.HandleFunc("/run", s.handleRun)
}

func (s *Server) maxRunRequestBytes() int64 {
	return s.cfg.MaxSourceBytes +
		int64(s.cfg.MaxTests)*(s.cfg.MaxStdinBytes+s.cfg.MaxExpectedStdoutBytes) +
		requestEnvelopeBytes
}

func (s *Server) logRequests(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		recorder := &statusRecorder{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		next.ServeHTTP(recorder, r)

		s.logger.Printf(
			"%s %s %d %s",
			r.Method,
			r.URL.Path,
			recorder.statusCode,
			time.Since(start).Round(time.Millisecond),
		)
	})
}

type statusRecorder struct {
	http.ResponseWriter
	statusCode int
	wrote      bool
}

func (r *statusRecorder) WriteHeader(statusCode int) {
	if r.wrote {
		return
	}

	r.statusCode = statusCode
	r.wrote = true
	r.ResponseWriter.WriteHeader(statusCode)
}
