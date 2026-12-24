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
