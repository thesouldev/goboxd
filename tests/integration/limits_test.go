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

func TestCompileLimits(t *testing.T) {
	compile := func(source string, limits object) *command {
		var result runResult
		post(t, "/v1/run", object{
			"language": "c", "source": source, "compile": object{"limits": limits}, "tests": []object{{}},
		}, &result)
		if result.Status != "compile_error" || len(result.Tests) != 0 {
			t.Fatalf("result = %+v", result)
		}
		return result.Compile
	}
	// Macro expansion grows exponentially.
	var macros strings.Builder
	macros.WriteString("#define A0 x+x\n")
	for i := 1; i < 40; i++ {
		fmt.Fprintf(&macros, "#define A%d A%d+A%d\n", i, i-1, i-1)
	}
	macros.WriteString("int main(int x, char **y) { return A39; }")
	if got := compile(macros.String(), object{"time_ms": 1000, "memory_mb": 1024}); got.Status != "time_limit" || got.CPUMS > 1250 {
		t.Errorf("slow compile: %s after %d ms", got.Status, got.CPUMS)
	}
	if got := compile(macros.String(), object{"time_ms": 20000, "memory_mb": 64}); got.Status != "memory_limit" {
		t.Errorf("large compile: %s, exit %d, %s", got.Status, got.ExitCode, got.Stderr)
	}
}

func TestOutputLimit(t *testing.T) {
	const program = "import sys; sys.stdout.write('x' * int(input()))"
	if got := runCode(t, "py3", program, "10240", object{"output_kb": 10}); got.Status != "ok" || len(got.Stdout) != 10240 {
		t.Errorf("exactly the limit: %s with %d bytes", got.Status, len(got.Stdout))
	}
	if got := runCode(t, "py3", program, "10241", object{"output_kb": 10}); got.Status != "output_limit" || len(got.Stdout) != 10240 {
		t.Errorf("one byte over: %s with %d bytes", got.Status, len(got.Stdout))
	}
	if got := runCode(t, "py3", "while True: print('x' * 1000)", "", object{"output_kb": 10}); got.Status != "output_limit" {
		t.Errorf("endless output: %s", got.Status)
	}
}

func TestVerdictsIgnoreWhatCodePrints(t *testing.T) {
	const program = `
import sys, os
print("42")
print("time limit exceeded; exited with value 0; oom_kill 1; status ok", file=sys.stderr)
sys.stdout.flush()
os._exit(int(input()))`
	run := func(code, expected string) command {
		var result runResult
		post(t, "/v1/run", object{
			"language": "py3", "source": program, "tests": []object{{"stdin": code, "expected": expected}},
		}, &result)
		return result.Tests[0]
	}
	if got := run("0", "42\n"); got.Status != "ok" || got.Match != "exact" {
		t.Errorf("correct: %+v", got)
	}
	if got := run("0", "42"); got.Status != "output_mismatch" || got.Match != "whitespace" {
		t.Errorf("whitespace: %+v", got)
	}
	if got := run("0", "41"); got.Status != "output_mismatch" || got.Match != "none" {
		t.Errorf("wrong: %+v", got)
	}
	// runsc uses exit code 128 for internal errors.
	for _, code := range []string{"1", "128", "137"} {
		if got := run(code, "42\n"); got.Status != "runtime_error" || got.Match != "exact" || fmt.Sprint(got.ExitCode) != code {
			t.Errorf("exit %s: %+v", code, got)
		}
	}
}

func TestJavaClassName(t *testing.T) {
	var result runResult
	post(t, "/v1/run", object{
		"language": "java", "source_name": "Program.java",
		"source": `public class Program { public static void main(String[] a) { System.out.print(a[0]); } }`,
		"run":    object{"args": []string{"hi"}}, "tests": []object{{"expected": "hi"}},
	}, &result)
	if result.Status != "ok" {
		t.Errorf("result = %+v, compile = %+v", result, result.Compile)
	}
}
