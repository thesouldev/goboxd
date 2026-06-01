package language

import "testing"

func TestDefaultRegistryRecognizesStage1Languages(t *testing.T) {
	registry := DefaultRegistry()

	py3, ok := registry.Lookup("py3")
	if !ok {
		t.Fatal("py3 was not registered")
	}
	if py3.DisplayName != "Python 3" {
		t.Fatalf("py3 display name = %q, want Python 3", py3.DisplayName)
	}
	if py3.Kind != KindInterpreted {
		t.Fatalf("py3 kind = %q, want %q", py3.Kind, KindInterpreted)
	}
	if py3.DefaultSourceFilename != "main.py" {
		t.Fatalf("py3 default source filename = %q, want main.py", py3.DefaultSourceFilename)
	}
	if py3.DefaultRunLimits.WallTimeMS != 3000 || py3.DefaultRunLimits.MemoryKB != 128*1024 || py3.DefaultRunLimits.MaxProcesses != 64 {
		t.Fatalf("py3 run limits = %+v", py3.DefaultRunLimits)
	}

	cpp, ok := registry.Lookup("cpp")
	if !ok {
		t.Fatal("cpp was not registered")
	}
	if cpp.Kind != KindCompiled {
		t.Fatalf("cpp kind = %q, want %q", cpp.Kind, KindCompiled)
	}
	if cpp.DefaultSourceFilename != "main.cpp" {
		t.Fatalf("cpp default source filename = %q, want main.cpp", cpp.DefaultSourceFilename)
	}
	if cpp.DefaultArtifactFilename != "main" {
		t.Fatalf("cpp default artifact filename = %q, want main", cpp.DefaultArtifactFilename)
	}
	if cpp.BuildCommand == nil {
		t.Fatal("cpp build command is nil")
	}
	if cpp.DefaultBuildLimits.WallTimeMS != 5000 || cpp.DefaultBuildLimits.MemoryKB != 1024*1024 || cpp.DefaultBuildLimits.MaxProcesses != 100 {
		t.Fatalf("cpp build limits = %+v", cpp.DefaultBuildLimits)
	}
	if cpp.DefaultRunLimits.WallTimeMS != 3000 || cpp.DefaultRunLimits.MemoryKB != 256*1024 || cpp.DefaultRunLimits.MaxProcesses != 64 {
		t.Fatalf("cpp run limits = %+v", cpp.DefaultRunLimits)
	}
	if len(cpp.BuildFlagAllowList) == 0 {
		t.Fatal("cpp build flag allow-list is empty")
	}
}

func TestDefaultRegistryRejectsUnknownLanguage(t *testing.T) {
	registry := DefaultRegistry()

	if _, ok := registry.Lookup("ruby"); ok {
		t.Fatal("ruby unexpectedly resolved")
	}
}

func TestRegistryAllReturnsDefinitionsSortedByID(t *testing.T) {
	registry := DefaultRegistry()
	definitions := registry.All()

	if len(definitions) != 2 {
		t.Fatalf("len(All()) = %d, want 2", len(definitions))
	}
	if definitions[0].ID != "cpp" || definitions[1].ID != "py3" {
		t.Fatalf("All() ids = %q, %q; want cpp, py3", definitions[0].ID, definitions[1].ID)
	}
}

func TestNewRegistryRejectsInvalidDefinitions(t *testing.T) {
	if _, err := NewRegistry([]Definition{{}}); err == nil {
		t.Fatal("NewRegistry accepted an empty id")
	}

	if _, err := NewRegistry([]Definition{{ID: "py3"}, {ID: "py3"}}); err == nil {
		t.Fatal("NewRegistry accepted duplicate ids")
	}
}
