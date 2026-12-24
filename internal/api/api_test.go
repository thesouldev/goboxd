package api

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/thesouldev/goboxd/internal/engine"
	"github.com/thesouldev/goboxd/internal/language"
	"github.com/thesouldev/goboxd/internal/scheduler"
)

type fakeEngine struct {
	run    engine.RunRequest
	verify engine.VerifyRequest
	err    error
	output []byte
}

func (f *fakeEngine) Run(_ context.Context, req engine.RunRequest) (engine.RunReport, error) {
	f.run = req
	return engine.RunReport{Status: engine.StatusOK, Tests: []engine.CommandReport{{Status: engine.StatusOK, Match: engine.MatchExact, Stdout: append([]byte("42"), f.output...)}}}, f.err
}

func (f *fakeEngine) Verify(_ context.Context, req engine.VerifyRequest) (engine.CommandReport, error) {
	f.verify = req
	return engine.CommandReport{Status: engine.StatusOK}, f.err
}

func testConfig(e Engine) Config {
	limits := language.Limits{TimeMS: 1000, MemoryMB: 64, Processes: 8, OutputKB: 64}
	return Config{
		Engine: e,
		Packs: map[string]*language.Pack{
			"c":   {ID: "c", Name: "C", Source: "main.c", Compile: &language.Step{Limits: limits}, Run: language.Step{Limits: limits}},
			"py3": {ID: "py3", Name: "Python 3", Source: "main.py", Run: language.Step{Limits: limits}},
		},
		Versions:    map[string]string{"c": "gcc 1", "py3": "Python 3"},
		MaxLimits:   language.Limits{TimeMS: 5000, MemoryMB: 512, Processes: 64, OutputKB: 1024},
		BufferBytes: 64 << 20,
	}
}

func send(t *testing.T, config Config, method, path, body string, authorization ...string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	for _, value := range authorization {
		req.Header.Set("Authorization", value)
	}
	rec := httptest.NewRecorder()
	NewHandler(config).ServeHTTP(rec, req)
	return rec
}

func TestToken(t *testing.T) {
	config := testConfig(&fakeEngine{})
	config.Token = "secret"
	tests := []struct {
		name, path, header string
		want               int
	}{
		{"health needs none", "/healthz", "", 200},
		{"ready needs none", "/readyz", "", 200},
		{"missing", "/v1/languages", "", 401},
		{"wrong", "/v1/languages", "Bearer nope", 401},
		{"no scheme", "/v1/languages", "secret", 401},
		{"right", "/v1/languages", "Bearer secret", 200},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if rec := send(t, config, http.MethodGet, tt.path, "", tt.header); rec.Code != tt.want {
				t.Errorf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
	for _, path := range []string{"/v1/run", "/v1/verify"} {
		if rec := send(t, config, http.MethodPost, path, "{}"); rec.Code != 401 {
			t.Errorf("%s without a token: status = %d", path, rec.Code)
		}
	}
}

func TestCORS(t *testing.T) {
	const page = "https://docs.example"
	tests := []struct {
		name, allowed, origin, method string
		status                        int
		header                        string
	}{
		{"off", "", page, http.MethodOptions, 405, ""},
		{"preflight", page, page, http.MethodOptions, 204, page},
		{"token still required", page, page, http.MethodPost, 401, page},
		{"other origin", page, "https://other.example", http.MethodOptions, 405, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			config := testConfig(&fakeEngine{})
			config.Token, config.CORSOrigin = "secret", tt.allowed
			req := httptest.NewRequestWithContext(t.Context(), tt.method, "/v1/run", strings.NewReader("{}"))
			req.Header.Set("Origin", tt.origin)
			rec := httptest.NewRecorder()
			NewHandler(config).ServeHTTP(rec, req)
			if got := rec.Header().Get("Access-Control-Allow-Origin"); rec.Code != tt.status || got != tt.header {
				t.Errorf("status = %d, allowed origin = %q, want %d and %q", rec.Code, got, tt.status, tt.header)
			}
		})
	}
}

func TestRunRequest(t *testing.T) {
	fake := &fakeEngine{}
	rec := send(t, testConfig(fake), http.MethodPost, "/v1/run", `{
		"language": "c", "source": "int main;", "files": [{"name": "data/a.bin", "content": "AAE=", "encoding": "base64"}],
		"compile": {"args": ["-lm"]}, "run": {"args": ["x"], "limits": {"time_ms": 2000}},
		"tests": [{"stdin": "1", "expected": ""}, {}]}`)
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"match":"exact"`) {
		t.Fatalf("status = %d, body = %s", rec.Code, rec.Body)
	}
	got := fake.run
	if got.Source != "main.c" || got.RunLimits.TimeMS != 2000 || got.RunLimits.MemoryMB != 64 || got.CompileLimits.TimeMS != 1000 {
		t.Errorf("request = %+v", got)
	}
	if string(got.Files[0].Content) != "\x00\x01" || string(got.Files[1].Content) != "int main;" {
		t.Errorf("files = %q", got.Files)
	}
	if got.Tests[0].Expected == nil || got.Tests[1].Expected != nil {
		t.Error("an empty expected output must differ from a missing one")
	}
}

func TestRejects(t *testing.T) {
	run := func(extra string) string { return `{"language":"c","source":"x","tests":[{}]` + extra + `}` }
	tests := []struct {
		name, path, body, wantInBody string
	}{
		{"not json", "/v1/run", `nope`, "invalid_json"},
		{"unknown field", "/v1/run", run(`,"limit":1`), "unknown field"},
		{"trailing data", "/v1/run", run("") + "{}", "unexpected data"},
		{"no language", "/v1/run", `{}`, `"field":"language"`},
		{"unknown language", "/v1/run", `{"language":"cobol"}`, "not installed"},
		{"no source", "/v1/run", `{"language":"c"}`, `"field":"source"`},
		{"too many tests", "/v1/run", `{"tests":[{}` + strings.Repeat(",{}", 100) + `]}`, "at most 100 entries"},
		{"tests is not a list", "/v1/run", `{"tests":{}}`, "expected a list"},
		{"unknown field in a list", "/v1/run", `{"tests":[{"input":"x"}]}`, "unknown field"},
		{"no tests", "/v1/run", `{"language":"c","source":"x"}`, `"field":"tests"`},
		{"limit too high", "/v1/run", run(`,"run":{"limits":{"memory_mb":513}}`), `"field":"run.limits.memory_mb"`},
		{"negative limit", "/v1/run", run(`,"compile":{"limits":{"time_ms":-1}}`), `"field":"compile.limits.time_ms"`},
		{"source name is a path", "/v1/run", run(`,"source_name":"../a.c"`), `"field":"source_name"`},
		{"source name is an option", "/v1/run", run(`,"source_name":"-o"`), `"field":"source_name"`},
		{"file leaves workspace", "/v1/run", run(`,"files":[{"name":"../../etc/passwd"}]`), `"field":"files[0].name"`},
		{"absolute file", "/v1/run", run(`,"files":[{"name":"/etc/passwd"}]`), `"field":"files[0].name"`},
		{"file replaces source", "/v1/run", run(`,"files":[{"name":"./main.c"}]`), "used twice"},
		{"file is also a folder", "/v1/run", run(`,"files":[{"name":"a"},{"name":"a/b"}]`), "both a file and a folder"},
		{"bad base64", "/v1/run", run(`,"files":[{"name":"a","content":"*","encoding":"base64"}]`), "not valid base64"},
		{"compile options without compiler", "/v1/run", `{"language":"py3","source":"x","tests":[{}],"compile":{"args":["x"]}}`, `"field":"compile"`},
		{"harness needs compiling", "/v1/verify", `{"language":"c","script":"x"}`, `"field":"language"`},
		{"no script", "/v1/verify", `{"language":"py3"}`, `"field":"script"`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := send(t, testConfig(&fakeEngine{}), http.MethodPost, tt.path, tt.body)
			if rec.Code != 400 || !strings.Contains(rec.Body.String(), tt.wantInBody) {
				t.Errorf("status = %d, body = %s, want 400 with %s", rec.Code, rec.Body, tt.wantInBody)
			}
		})
	}
}

func TestLoadErrors(t *testing.T) {
	const body = `{"language":"py3","source":"x","tests":[{}]}`
	busy := testConfig(&fakeEngine{err: &scheduler.BusyError{RetryAfter: 3 * time.Second}})
	if rec := send(t, busy, http.MethodPost, "/v1/run", body); rec.Code != 503 || rec.Header().Get("Retry-After") != "3" {
		t.Errorf("busy: status = %d, Retry-After = %q", rec.Code, rec.Header().Get("Retry-After"))
	}
	broken := testConfig(&fakeEngine{err: errors.New("secret detail")})
	if rec := send(t, broken, http.MethodPost, "/v1/run", body); rec.Code != 500 || strings.Contains(rec.Body.String(), "secret") {
		t.Errorf("broken: status = %d, body = %s", rec.Code, rec.Body)
	}
	full := testConfig(&fakeEngine{})
	full.BufferBytes = 1
	if rec := send(t, full, http.MethodPost, "/v1/run", body); rec.Code != 503 || rec.Header().Get("Retry-After") == "" {
		t.Errorf("full: status = %d", rec.Code)
	}
	// 64 KB of output for two streams fits, but the encoded reply does not.
	tight := testConfig(&fakeEngine{output: make([]byte, 64<<10)})
	tight.BufferBytes = 300 << 10
	if rec := send(t, tight, http.MethodPost, "/v1/run", body); rec.Code != 503 {
		t.Errorf("large reply: status = %d", rec.Code)
	}
	if rec := send(t, testConfig(&fakeEngine{}), http.MethodPost, "/v1/run", strings.Repeat(" ", maxBodySize+1)); rec.Code != 413 {
		t.Errorf("large body: status = %d", rec.Code)
	}
}

func FuzzRequests(f *testing.F) {
	f.Add(`{"language":"c","source":"x","tests":[{}],"files":[{"name":"a/b","content":"AA==","encoding":"base64"}]}`)
	f.Add(`{"language":"py3","script":"x","harness_files":[{"name":"../x"}],"args":["a"]}`)
	f.Fuzz(func(t *testing.T, body string) {
		for _, path := range []string{"/v1/run", "/v1/verify"} {
			fake := &fakeEngine{}
			rec := send(t, testConfig(fake), http.MethodPost, path, body)
			if rec.Code != 200 && rec.Code != 400 {
				t.Errorf("%s: status = %d", path, rec.Code)
			}
			for _, file := range append(fake.run.Files, append(fake.verify.Files, fake.verify.HarnessFiles...)...) {
				if strings.HasPrefix(file.Name, "/") || slices.Contains(strings.Split(file.Name, "/"), "..") {
					t.Errorf("%s let through file name %q", path, file.Name)
				}
			}
		}
	})
}
