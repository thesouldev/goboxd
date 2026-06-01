package language

import (
	"testing"

	"github.com/thesouldev/goboxd/internal/config"
)

func testEntries() []config.LanguageEntry {
	return []config.LanguageEntry{
		{
			ID:                    "python",
			Name:                  "Python 3",
			Type:                  "interpreted",
			SourceExt:             ".py",
			DefaultSourceFilename: "solution.py",
			RunCmd:                []string{"python3", "{source}"},
			DefaultLimits:         config.LimitsConfig{WallTimeS: 5, MemoryKB: 262144, MaxProcesses: 64},
		},
		{
			ID:                      "cpp",
			Name:                    "C++",
			Type:                    "compiled",
			SourceExt:               ".cpp",
			DefaultSourceFilename:   "solution.cpp",
			DefaultArtifactFilename: "solution",
			CompileCmd:              []string{"g++", "-o", "{artifact}", "{source}"},
			RunCmd:                  []string{"./{artifact}"},
			AllowedBuildFlags:       []string{"-O2", "-Wall"},
			DefaultLimits:           config.LimitsConfig{WallTimeS: 10, MemoryKB: 524288, MaxProcesses: 100},
		},
	}
}

func TestNewRegistry(t *testing.T) {
	reg := NewRegistry(testEntries())
	if reg == nil {
		t.Fatal("expected non-nil registry")
	}
}

func TestRegistryGet_Found(t *testing.T) {
	reg := NewRegistry(testEntries())

	lang, ok := reg.Get("python")
	if !ok {
		t.Fatal("expected python to be found")
	}
	if lang.ID != "python" {
		t.Errorf("expected id 'python', got %q", lang.ID)
	}
	if lang.Name != "Python 3" {
		t.Errorf("expected name 'Python 3', got %q", lang.Name)
	}
	if lang.IsCompiled() {
		t.Error("python should not be compiled")
	}
}

func TestRegistryGet_NotFound(t *testing.T) {
	reg := NewRegistry(testEntries())

	_, ok := reg.Get("rust")
	if ok {
		t.Error("expected rust to not be found")
	}
}

func TestRegistryGet_CompiledLanguage(t *testing.T) {
	reg := NewRegistry(testEntries())

	lang, ok := reg.Get("cpp")
	if !ok {
		t.Fatal("expected cpp to be found")
	}
	if !lang.IsCompiled() {
		t.Error("cpp should be compiled")
	}
	if lang.DefaultArtifactFilename != "solution" {
		t.Errorf("expected artifact filename 'solution', got %q", lang.DefaultArtifactFilename)
	}
}

func TestRegistryIDs(t *testing.T) {
	reg := NewRegistry(testEntries())

	ids := reg.IDs()
	if len(ids) != 2 {
		t.Fatalf("expected 2 language IDs, got %d", len(ids))
	}

	found := make(map[string]bool)
	for _, id := range ids {
		found[id] = true
	}
	if !found["python"] {
		t.Error("expected 'python' in IDs")
	}
	if !found["cpp"] {
		t.Error("expected 'cpp' in IDs")
	}
}

func TestRegistryAll(t *testing.T) {
	reg := NewRegistry(testEntries())

	all := reg.All()
	if len(all) != 2 {
		t.Fatalf("expected 2 languages, got %d", len(all))
	}
}

func TestLanguageLimits(t *testing.T) {
	reg := NewRegistry(testEntries())

	lang, _ := reg.Get("python")
	if lang.DefaultLimits.WallTimeS != 5 {
		t.Errorf("expected wall_time_s 5, got %d", lang.DefaultLimits.WallTimeS)
	}
	if lang.DefaultLimits.MemoryKB != 262144 {
		t.Errorf("expected memory_kb 262144, got %d", lang.DefaultLimits.MemoryKB)
	}
}

func TestEmptyRegistry(t *testing.T) {
	reg := NewRegistry(nil)

	_, ok := reg.Get("python")
	if ok {
		t.Error("expected empty registry to have no languages")
	}
	if len(reg.IDs()) != 0 {
		t.Error("expected empty IDs list")
	}
}
