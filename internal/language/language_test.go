package language

import (
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestLoadShippedPacks(t *testing.T) {
	packs, err := Load(os.DirFS("../../toolchains"))
	if err != nil {
		t.Fatal(err)
	}
	for id, pack := range packs {
		if pack.ID != id || pack.Run.Limits.TimeMS <= 0 {
			t.Errorf("pack %q loaded as %+v", id, pack)
		}
	}
}

func TestLoadRejectsBadPacks(t *testing.T) {
	tests := map[string]string{
		"name is required":    "source: a.x\nversion: [x]\nrun: {command: [x]}",
		"plain file name":     "name: X\nsource: ../a.x\nversion: [x]\nrun: {command: [x]}",
		"run.command":         "name: X\nsource: a.x\nversion: [x]",
		"version is required": "name: X\nsource: a.x\nrun: {command: [x]}",
		"compile.command":     "name: X\nsource: a.x\nversion: [x]\nrun: {command: [x]}\ncompile: {limits: {time_ms: 5}}",
		"field typo not":      "name: X\ntypo: 1",
	}
	for want, content := range tests {
		dir := fstest.MapFS{"x/language.yaml": {Data: []byte(content)}}
		if _, err := Load(dir); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want it to mention %q", err, want)
		}
	}
	if _, err := Load(fstest.MapFS{}); err == nil {
		t.Error("loading an empty folder should fail")
	}
}

func TestExpand(t *testing.T) {
	command := []string{"java", "-Xmx{heap_mb}m", "{args}", "{name}", "{source}"}
	got := Expand(command, "src/Main.java", 256, []string{"-ea", "{source}"})
	want := []string{"java", "-Xmx192m", "-ea", "{source}", "Main", "src/Main.java"}
	if !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
	if got := Expand([]string{"x", "{args}"}, "a", 1, nil); !slices.Equal(got, []string{"x"}) {
		t.Errorf("empty args gave %q", got)
	}
}
