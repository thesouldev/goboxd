package config

import "testing"

func TestLoadRegistry(t *testing.T) {
	registry, err := LoadRegistry("../../configs/languages.yaml")

	if err != nil {
		t.Fatalf("failed to load registry: %v", err)
	}

	if len(registry.Languages) == 0 {
		t.Fatal("expected languages to be loaded")
	}
}

func TestRegistryGet(t *testing.T) {
	registry, err := LoadRegistry("../../configs/languages.yaml")

	if err != nil {
		t.Fatalf("failed to load registry: %v", err)
	}

	lang, err := registry.Get("py3")

	if err != nil {
		t.Fatalf("expected py3 language to exist")
	}

	if lang.Name == "" {
		t.Fatal("language name should not be empty")
	}
}

func TestRegistryGetInvalid(t *testing.T) {
	registry, _ := LoadRegistry("../../configs/languages.yaml")

	_, err := registry.Get("fake-lang")

	if err == nil {
		t.Fatal("expected error for invalid language")
	}
}
