package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strconv"
	"time"

	"github.com/mohitgitgeek/goboxd/internal/execution"
	"github.com/mohitgitgeek/goboxd/internal/languages"
	"github.com/mohitgitgeek/goboxd/internal/model"
)

type Config struct { Address string; MaxConcurrent int; QueueWait time.Duration }

func ConfigFromEnv() Config {
	maxConcurrent := 2
	if value, err := strconv.Atoi(os.Getenv("GOBOXD_MAX_CONCURRENT")); err == nil && value > 0 { maxConcurrent = value }
	address := os.Getenv("GOBOXD_ADDR")
	if address == "" { address = ":8080" }
	return Config{Address: address, MaxConcurrent: maxConcurrent, QueueWait: time.Second}
}

type Server struct { *http.Server; executor execution.Executor; slots chan struct{}; queueWait time.Duration }

func NewServer(executor execution.Executor, config Config) *Server {
	if config.MaxConcurrent < 1 { config.MaxConcurrent = 2 }
	if config.QueueWait <= 0 { config.QueueWait = time.Second }
	s := &Server{executor: executor, slots: make(chan struct{}, config.MaxConcurrent), queueWait: config.QueueWait}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.health)
	mux.HandleFunc("GET /readyz", s.ready)
	mux.HandleFunc("GET /v1/languages", s.languageList)
	mux.HandleFunc("POST /v1/execute", s.execute)
	s.Server = &http.Server{Addr: config.Address, Handler: mux, ReadHeaderTimeout: 5*time.Second, ReadTimeout: 15*time.Second, WriteTimeout: 20*time.Second, IdleTimeout: 60*time.Second}
	return s
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, map[string]string{"status": "ok"}) }
func (s *Server) ready(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, map[string]string{"status": "ready"}) }
func (s *Server) languageList(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, map[string]any{"languages": languages.Names()}) }

func (s *Server) execute(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 300*1024)
	defer r.Body.Close()
	var request model.ExecuteRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil { writeError(w, http.StatusBadRequest, err.Error()); return }
	ctx, cancel := context.WithTimeout(r.Context(), s.queueWait)
	defer cancel()
	select { case s.slots <- struct{}{}: defer func() { <-s.slots }(); case <-ctx.Done(): writeError(w, http.StatusTooManyRequests, "executor is busy; retry shortly"); return }
	response, err := s.executor.Execute(r.Context(), request)
	if err != nil { writeError(w, http.StatusBadRequest, err.Error()); return }
	writeJSON(w, http.StatusOK, response)
}

func writeJSON(w http.ResponseWriter, status int, value any) { w.Header().Set("Content-Type", "application/json"); w.WriteHeader(status); _ = json.NewEncoder(w).Encode(value) }
func writeError(w http.ResponseWriter, status int, message string) { writeJSON(w, status, map[string]any{"error": http.StatusText(status), "message": message}) }
