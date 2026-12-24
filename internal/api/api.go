// Package api defines the HTTP endpoints.
package api

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/thesouldev/goboxd/internal/engine"
	"github.com/thesouldev/goboxd/internal/language"
	"github.com/thesouldev/goboxd/internal/scheduler"
)

const (
	maxBodySize  = 8 << 20
	writeTimeout = 30 * time.Second
)

// Engine executes run and verify requests.
type Engine interface {
	Run(ctx context.Context, req engine.RunRequest) (engine.RunReport, error)
	Verify(ctx context.Context, req engine.VerifyRequest) (engine.CommandReport, error)
}

// Config contains the dependencies and settings of the API.
type Config struct {
	Engine Engine
	Packs  map[string]*language.Pack
	// Versions maps a language ID to its toolchain version.
	Versions  map[string]string
	MaxLimits language.Limits
	// Token is the required bearer token. Empty disables authentication.
	Token string
	// CORSOrigin is the origin of a web page that may call the API. Empty allows none.
	CORSOrigin string
	// BufferBytes limits the memory for request bodies and program output.
	BufferBytes int64
}

// Server handles API requests.
type Server struct {
	config   Config
	buffered atomic.Int64
}

// NewHandler returns the handler for every public endpoint.
func NewHandler(config Config) http.Handler {
	s := &Server{config: config}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", handleHealth)
	// The server listens only after all toolchains have been verified.
	mux.HandleFunc("GET /readyz", handleHealth)
	mux.Handle("GET /v1/languages", s.authorized(s.handleLanguages))
	mux.Handle("POST /v1/run", s.authorized(s.handleRun))
	mux.Handle("POST /v1/verify", s.authorized(s.handleVerify))
	if config.CORSOrigin == "" {
		return mux
	}
	return allowOrigin(config.CORSOrigin, mux)
}

// allowOrigin adds the CORS headers that browsers require for calls from origin.
func allowOrigin(origin string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Vary", "Origin")
		if r.Header.Get("Origin") != origin {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Access-Control-Allow-Origin", origin)
		w.Header().Set("Access-Control-Expose-Headers", "Retry-After")
		// Browsers send preflight requests without the token.
		if r.Method == http.MethodOptions {
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST")
			w.Header().Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) authorized(next http.HandlerFunc) http.Handler {
	want := sha256.Sum256([]byte(s.config.Token))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token, found := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		// Hashing gives inputs of equal length for the constant-time comparison.
		got := sha256.Sum256([]byte(token))
		if s.config.Token != "" && (!found || subtle.ConstantTimeCompare(got[:], want[:]) != 1) {
			w.Header().Set("WWW-Authenticate", "Bearer")
			writeError(w, http.StatusUnauthorized, "unauthorized", "", "a valid bearer token is required")
			return
		}
		next(w, r)
	})
}

type healthResponse struct {
	Status string `json:"status"`
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "ok"})
}

type languageResponse struct {
	ID         string           `json:"id"`
	Name       string           `json:"name"`
	Version    string           `json:"version"`
	SourceName string           `json:"source_name"`
	Compile    *language.Limits `json:"compile_limits,omitempty"`
	Run        language.Limits  `json:"run_limits"`
}

type languagesResponse struct {
	Languages []languageResponse `json:"languages"`
	MaxLimits language.Limits    `json:"max_limits"`
}

func (s *Server) handleLanguages(w http.ResponseWriter, _ *http.Request) {
	out := languagesResponse{MaxLimits: s.config.MaxLimits, Languages: []languageResponse{}}
	for id, pack := range s.config.Packs {
		entry := languageResponse{ID: id, Name: pack.Name, Version: s.config.Versions[id], SourceName: pack.Source, Run: pack.Run.Limits}
		if pack.Compile != nil {
			entry.Compile = &pack.Compile.Limits
		}
		out.Languages = append(out.Languages, entry)
	}
	slices.SortFunc(out.Languages, func(a, b languageResponse) int { return strings.Compare(a.ID, b.ID) })
	writeJSON(w, http.StatusOK, out)
}

type commandResponse struct {
	Status   engine.Status `json:"status"`
	Match    engine.Match  `json:"match,omitempty"`
	ExitCode int           `json:"exit_code"`
	Stdout   string        `json:"stdout"`
	Stderr   string        `json:"stderr"`
	CPUMS    int64         `json:"cpu_ms"`
	WallMS   int64         `json:"wall_ms"`
	MemoryKB int64         `json:"memory_kb"`
}

type runResponse struct {
	Status  engine.Status     `json:"status"`
	Compile *commandResponse  `json:"compile,omitempty"`
	Tests   []commandResponse `json:"tests"`
}

func toResponse(r engine.CommandReport) commandResponse {
	return commandResponse{
		Status:   r.Status,
		Match:    r.Match,
		ExitCode: r.ExitCode,
		Stdout:   string(r.Stdout),
		Stderr:   string(r.Stderr),
		CPUMS:    r.CPUTime.Milliseconds(),
		WallMS:   r.WallTime.Milliseconds(),
		MemoryKB: r.Memory >> 10,
	}
}

func (s *Server) handleRun(w http.ResponseWriter, r *http.Request) {
	var body runRequest
	release, ok := s.decode(w, r, &body)
	defer release()
	if !ok {
		return
	}
	req, err := s.parseRun(body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	releaseOutput, err := s.reserve(int64(req.CompileLimits.OutputKB+req.RunLimits.OutputKB*len(req.Tests)) << 11)
	defer releaseOutput()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	report, err := s.config.Engine.Run(r.Context(), req)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	commands := slices.Clone(report.Tests)
	if report.Compile != nil {
		commands = append(commands, *report.Compile)
	}
	releaseResponse, err := s.reserve(responseSize(commands...))
	defer releaseResponse()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	out := runResponse{Status: report.Status, Tests: make([]commandResponse, 0, len(report.Tests))}
	if report.Compile != nil {
		compile := toResponse(*report.Compile)
		out.Compile = &compile
	}
	for _, test := range report.Tests {
		out.Tests = append(out.Tests, toResponse(test))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleVerify(w http.ResponseWriter, r *http.Request) {
	var body verifyRequest
	release, ok := s.decode(w, r, &body)
	defer release()
	if !ok {
		return
	}
	req, err := s.parseVerify(body)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	releaseOutput, err := s.reserve(int64(req.Limits.OutputKB) << 11)
	defer releaseOutput()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	report, err := s.config.Engine.Verify(r.Context(), req)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	releaseResponse, err := s.reserve(responseSize(report))
	defer releaseResponse()
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, toResponse(report))
}

// responseSize returns the maximum memory for encoding the reports: one string
// copy, and up to six bytes of JSON per byte of output.
func responseSize(reports ...engine.CommandReport) int64 {
	var size int
	for _, report := range reports {
		size += len(report.Stdout) + len(report.Stderr)
	}
	return 7 * int64(size)
}

var errBuffersFull = errors.New("too much data in flight")

// reserve accounts for the memory of a request and fails if the total would
// exceed BufferBytes.
func (s *Server) reserve(size int64) (release func(), err error) {
	if s.buffered.Add(size) > s.config.BufferBytes {
		s.buffered.Add(-size)
		return func() {}, errBuffersFull
	}
	return func() { s.buffered.Add(-size) }, nil
}

// decode parses the body into out. If ok is false, the response has been sent.
func (s *Server) decode(w http.ResponseWriter, r *http.Request, out any) (release func(), ok bool) {
	size := r.ContentLength
	if size < 0 {
		writeError(w, http.StatusLengthRequired, "length_required", "", "the request needs a Content-Length")
		return func() {}, false
	}
	if size > maxBodySize {
		writeError(w, http.StatusRequestEntityTooLarge, "too_large", "", "the request body must be at most "+strconv.Itoa(maxBodySize)+" bytes")
		return func() {}, false
	}
	// Raw body, two decoder copies, decoded strings and file contents.
	release, err := s.reserve(5 * size)
	if err != nil {
		s.fail(w, r, err)
		return release, false
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodySize))
	decoder.DisallowUnknownFields()
	err = decoder.Decode(out)
	if err == nil {
		// net/http detects a closed connection only after the body is fully read.
		if _, extra := decoder.Token(); !errors.Is(extra, io.EOF) {
			err = errors.New("unexpected data after the JSON object")
		}
	}
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", "", err.Error())
		return release, false
	}
	// ReadTimeout only applies to the body. An expired deadline would cancel the
	// request context. Unsupported by the recorder used in tests.
	_ = http.NewResponseController(w).SetReadDeadline(time.Time{})
	return release, true
}

func (s *Server) fail(w http.ResponseWriter, r *http.Request, err error) {
	var field *fieldError
	var busy *scheduler.BusyError
	switch {
	case errors.As(err, &field):
		writeError(w, http.StatusBadRequest, "invalid_request", field.field, field.Error())
	case errors.As(err, &busy):
		w.Header().Set("Retry-After", strconv.Itoa(int(busy.RetryAfter.Seconds())))
		writeError(w, http.StatusServiceUnavailable, "busy", "", "server at capacity")
	case errors.Is(err, errBuffersFull):
		w.Header().Set("Retry-After", "1")
		writeError(w, http.StatusServiceUnavailable, "busy", "", "server at capacity")
	case r.Context().Err() != nil:
		// Client disconnect or server shutdown.
		writeError(w, http.StatusServiceUnavailable, "cancelled", "", "the request was cancelled")
	default:
		slog.Error("request failed", "path", r.URL.Path, "error", err)
		writeError(w, http.StatusInternalServerError, "internal", "", "sandbox failure, unrelated to the executed code")
	}
}

type errorBody struct {
	Code    string `json:"code"`
	Field   string `json:"field,omitempty"`
	Message string `json:"message"`
}

type errorResponse struct {
	Error errorBody `json:"error"`
}

func writeError(w http.ResponseWriter, status int, code, field, message string) {
	writeJSON(w, status, errorResponse{Error: errorBody{Code: code, Field: field, Message: message}})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	// Clients that do not read the response would hold its memory indefinitely.
	_ = http.NewResponseController(w).SetWriteDeadline(time.Now().Add(writeTimeout))
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		// The status code has already been sent.
		slog.Warn("write response", "error", err)
	}
}
