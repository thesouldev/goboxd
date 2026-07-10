package execution

import (
	"testing"
	"github.com/mohitgitgeek/goboxd/internal/model"
)

func TestValidate(t *testing.T) {
	tests := []struct { name string; request model.ExecuteRequest; want bool }{
		{"valid", model.ExecuteRequest{Language: "python3", Files: []model.SourceFile{{Name: "main.py", Content: "print(1)"}}}, true},
		{"traversal", model.ExecuteRequest{Language: "python3", Files: []model.SourceFile{{Name: "../main.py"}}}, false},
		{"missing main", model.ExecuteRequest{Language: "python3", Files: []model.SourceFile{{Name: "run.py"}}}, false},
	}
	for _, tt := range tests { _, err := validate(tt.request, "main.py"); if (err == nil) != tt.want { t.Fatalf("%s error=%v", tt.name, err) } }
}
