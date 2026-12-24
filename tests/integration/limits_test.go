//go:build integration

package integration

import (
	"fmt"
	"strings"
	"testing"
)

func TestTimeLimitIsPrecise(t *testing.T) {
	const loop = "while True: pass"
	for _, limit := range []int{500, 1000, 3000} {
		got := runCode(t, "py3", loop, "", object{"time_ms": limit})
		// Tolerance: 100 ms startup allowance and 150 ms sampling delay.
		if got.Status != "time_limit" || got.CPUMS < limit || got.CPUMS > limit+250 {
			t.Errorf("limit %d ms: stopped as %s after %d ms", limit, got.Status, got.CPUMS)
		}
	}
	got := runCode(t, "py3", "import time; time.sleep(60)", "", object{"time_ms": 500})
	if got.Status != "time_limit" || got.WallMS > 1800 {
		t.Errorf("sleeping: %s after %d ms", got.Status, got.WallMS)
	}
}

// TestLongRequest exceeds the server's timeout for reading the request body.
func TestLongRequest(t *testing.T) {
	t.Parallel()
	got := runCode(t, "py3", "while True: pass", "", object{"time_ms": 17000})
	if got.Status != "time_limit" || got.CPUMS < 17000 {
		t.Errorf("%s after %d ms", got.Status, got.CPUMS)
	}
}

func TestMemoryLimitIsPrecise(t *testing.T) {
	const allocate = `
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
int main(void) {
    size_t mb;
    if (scanf("%zu", &mb) != 1) return 1;
    char *block = malloc(mb << 20);
    memset(block, 1, mb << 20);
    printf("%d", block[(mb << 20) - 1]);
}`
	for _, limit := range []int{64, 256, 512} {
		for used, want := range map[int]string{limit - 8: "ok", limit + 40: "memory_limit"} {
			got := runCode(t, "c", allocate, fmt.Sprint(used), object{"memory_mb": limit})
			if got.Status != want {
				t.Errorf("limit %d MB, used %d MB: %s (exit %d), want %s", limit, used, got.Status, got.ExitCode, want)
			}
		}
	}
}
