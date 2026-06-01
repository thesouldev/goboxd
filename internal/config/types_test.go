package config

import "testing"

func TestResolveArgs(t *testing.T) {
	args := []string{"{{flags}}", "-o", "{{artifact}}", "{{source}}"}
	ctx := ResolveContext{Source: "main.c", Artifact: "a.out", Flags: []string{"-O2", "-Wall"}}
	resolved := ResolveArgs(args, ctx)
	if len(resolved) != 5 {
		t.Fatalf("expected 5 args, got %d", len(resolved))
	}
	if resolved[0] != "-O2" || resolved[1] != "-Wall" {
		t.Fatalf("flags not expanded correctly")
	}
}
