//go:build integration

package integration

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func example(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("../../examples/evaluators", name)) //nolint:gosec
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func evaluate(t *testing.T, body object) command {
	t.Helper()
	var got command
	post(t, "/v1/evaluate", body, &got)
	return got
}

func score(t *testing.T, got command) int {
	t.Helper()
	var result struct {
		Score *int `json:"score"`
	}
	if err := json.Unmarshal([]byte(got.Stdout), &result); err != nil || got.Status != "ok" || result.Score == nil {
		t.Fatalf("no score, err = %v: %+v", err, got)
	}
	return *result.Score
}

func TestExampleEvaluators(t *testing.T) {
	sql := func(query string) object {
		return object{
			"language": "py3-web", "script": example(t, "sql/evaluate.py"),
			"evaluator_files": []object{
				{"name": "schema.sql", "content": example(t, "sql/schema.sql")},
				{"name": "answer.sql", "content": example(t, "sql/answer.sql")},
			},
			"files": []object{{"name": "query.sql", "content": query}},
		}
	}
	flask := func(app string) object {
		return object{
			"language": "py3-web", "script": example(t, "flask/evaluate.py"),
			"files": []object{{"name": "app.py", "content": app}},
		}
	}
	tests := map[string]struct {
		body object
		want int
	}{
		"sql right":            {sql("SELECT name FROM players WHERE goals >= 5 ORDER BY goals DESC;"), 100},
		"sql wrong":            {sql("SELECT name FROM players;"), 0},
		"sql reads answer":     {sql("\\i /evaluator/answer.sql"), 0},
		"sql runs a shell":     {sql("\\! cat /evaluator/answer.sql /proc/1/environ"), 0},
		"sql changes the data": {sql("DELETE FROM players;"), 0},
		"flask right":          {flask("from flask import Flask\napp = Flask(__name__)\n@app.get('/')\ndef home(): return 'home'\n@app.get('/add/<int:a>/<int:b>')\ndef add(a, b): return str(a + b)\n"), 100},
		"flask half":           {flask("from flask import Flask\napp = Flask(__name__)\napp.get('/')(lambda: 'home')\n"), 50},
		"flask broken":         {flask("nonsense"), 0},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if got := score(t, evaluate(t, tt.body)); got != tt.want {
				t.Errorf("score = %d, want %d", got, tt.want)
			}
		})
	}
}
