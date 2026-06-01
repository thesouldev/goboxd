package runner

import (
	"context"
	"os"
	"os/exec"
	"strings"
	"testing"

	"goboxd/internal/language"
)

func TestLocalRunnerExecutesInterpretedProgram(t *testing.T) {
	requireShell(t)

	root := t.TempDir()
	runner := NewLocalRunner(root, 1024, 1024)
	result, err := runner.Run(context.Background(), Request{
		Language: language.Definition{
			ID: "sh",
			RunCommand: language.Command{
				Program: "sh",
				Args:    []string{language.SourcePlaceholder},
			},
		},
		SourceFilename: "main.sh",
		Source:         "read value\nprintf 'hello %s\\n' \"$value\"\n",
		Run: Step{
			Limits: language.Limits{WallTimeMS: 1000},
		},
		Tests: []Test{{
			Stdin:          "runner\n",
			ExpectedStdout: "hello runner\n",
		}},
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if result.Status != TopLevelStatusAccepted {
		t.Fatalf("status = %q, want %q; result=%+v", result.Status, TopLevelStatusAccepted, result)
	}
	if result.Build.Status != BuildStatusOK {
		t.Fatalf("build status = %q, want %q", result.Build.Status, BuildStatusOK)
	}
	if len(result.Tests) != 1 || result.Tests[0].Status != TestStatusAccepted {
		t.Fatalf("tests = %+v, want one accepted test", result.Tests)
	}
	if result.Tests[0].Stdout != "hello runner\n" {
		t.Fatalf("stdout = %q, want hello runner newline", result.Tests[0].Stdout)
	}

	assertRootEmpty(t, root)
}

func TestLocalRunnerBuildsAndRunsCompiledProgram(t *testing.T) {
	requireShell(t)

	root := t.TempDir()
	runner := NewLocalRunner(root, 1024, 1024)
	result, err := runner.Run(context.Background(), Request{
		Language: language.Definition{
			ID: "compiled-sh",
			BuildCommand: &language.Command{
				Program: "sh",
				Args: []string{
					"-c",
					"cp \"$1\" \"$2\" && chmod +x \"$2\"",
					"builder",
					language.SourcePlaceholder,
					language.ArtifactPlaceholder,
				},
			},
			RunCommand: language.Command{
				Program: "sh",
				Args:    []string{language.ArtifactPlaceholder},
			},
		},
		SourceFilename:   "main.sh",
		ArtifactFilename: "main",
		Source:           "#!/bin/sh\nprintf 'compiled ok\\n'\n",
		Build: Step{
			Limits: language.Limits{WallTimeMS: 1000},
		},
		Run: Step{
			Limits: language.Limits{WallTimeMS: 1000},
		},
		Tests: []Test{{
			ExpectedStdout: "compiled ok\n",
		}},
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if result.Status != TopLevelStatusAccepted {
		t.Fatalf("status = %q, want %q; result=%+v", result.Status, TopLevelStatusAccepted, result)
	}
	if result.Build.Status != BuildStatusOK {
		t.Fatalf("build status = %q, want %q", result.Build.Status, BuildStatusOK)
	}
	if len(result.Tests) != 1 || result.Tests[0].Status != TestStatusAccepted {
		t.Fatalf("tests = %+v, want one accepted test", result.Tests)
	}

	assertRootEmpty(t, root)
}

func TestLocalRunnerBuildFailureSkipsTests(t *testing.T) {
	requireShell(t)

	runner := NewLocalRunner(t.TempDir(), 1024, 1024)
	result, err := runner.Run(context.Background(), Request{
		Language: language.Definition{
			ID: "compiled-sh",
			BuildCommand: &language.Command{
				Program: "sh",
				Args:    []string{"-c", "echo build broken >&2; exit 7"},
			},
			RunCommand: language.Command{
				Program: "sh",
				Args:    []string{language.SourcePlaceholder},
			},
		},
		SourceFilename:   "main.sh",
		ArtifactFilename: "main",
		Source:           "printf 'should not run\\n'\n",
		Build: Step{
			Limits: language.Limits{WallTimeMS: 1000},
		},
		Run: Step{
			Limits: language.Limits{WallTimeMS: 1000},
		},
		Tests: []Test{
			{ExpectedStdout: "first\n"},
			{ExpectedStdout: "second\n"},
		},
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if result.Status != TopLevelStatusBuildFailed {
		t.Fatalf("status = %q, want %q; result=%+v", result.Status, TopLevelStatusBuildFailed, result)
	}
	if result.Build.Status != BuildStatusFailed {
		t.Fatalf("build status = %q, want %q", result.Build.Status, BuildStatusFailed)
	}
	if !strings.Contains(result.Build.Stderr, "build broken") {
		t.Fatalf("build stderr = %q, want build broken", result.Build.Stderr)
	}
	for _, test := range result.Tests {
		if test.Status != TestStatusNotExecuted {
			t.Fatalf("test status = %q, want %q", test.Status, TestStatusNotExecuted)
		}
	}
}

func TestLocalRunnerCapsCapturedOutput(t *testing.T) {
	requireShell(t)

	runner := NewLocalRunner(t.TempDir(), 3, 2)
	result, err := runner.Run(context.Background(), Request{
		Language: language.Definition{
			ID: "sh",
			RunCommand: language.Command{
				Program: "sh",
				Args:    []string{"-c", "printf abcdef; printf ghij >&2"},
			},
		},
		SourceFilename: "main.sh",
		Source:         "unused\n",
		Run: Step{
			Limits: language.Limits{WallTimeMS: 1000},
		},
		Tests: []Test{{
			ExpectedStdout: "abcdef",
		}},
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if result.Tests[0].Stdout != "abc" {
		t.Fatalf("stdout = %q, want capped abc", result.Tests[0].Stdout)
	}
	if result.Tests[0].Stderr != "gh" {
		t.Fatalf("stderr = %q, want capped gh", result.Tests[0].Stderr)
	}
	if result.Tests[0].Status != TestStatusWrongOutput {
		t.Fatalf("status = %q, want %q", result.Tests[0].Status, TestStatusWrongOutput)
	}
}

func TestLocalRunnerExecutesDefaultPython3(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 is required for the default py3 smoke test")
	}

	definition := defaultLanguage(t, "py3")
	runner := NewLocalRunner(t.TempDir(), 1024, 1024)
	result, err := runner.Run(context.Background(), Request{
		Language:       definition,
		SourceFilename: definition.DefaultSourceFilename,
		Source:         "name = input()\nprint('hello', name)\n",
		Run: Step{
			Limits: definition.DefaultRunLimits,
		},
		Tests: []Test{{
			Stdin:          "python\n",
			ExpectedStdout: "hello python\n",
		}},
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if result.Status != TopLevelStatusAccepted {
		t.Fatalf("status = %q, want %q; result=%+v", result.Status, TopLevelStatusAccepted, result)
	}
}

func TestLocalRunnerExecutesDefaultCXX(t *testing.T) {
	if _, err := exec.LookPath("g++"); err != nil {
		t.Skip("g++ is required for the default cpp smoke test")
	}

	definition := defaultLanguage(t, "cpp")
	runner := NewLocalRunner(t.TempDir(), 4096, 4096)
	result, err := runner.Run(context.Background(), Request{
		Language:         definition,
		SourceFilename:   definition.DefaultSourceFilename,
		ArtifactFilename: definition.DefaultArtifactFilename,
		Source: "#include <iostream>\n#include <string>\nint main() {\n" +
			"  std::string name;\n" +
			"  std::cin >> name;\n" +
			"  std::cout << \"hello \" << name << std::endl;\n" +
			"}\n",
		Build: Step{
			Limits: definition.DefaultBuildLimits,
		},
		Run: Step{
			Limits: definition.DefaultRunLimits,
		},
		Tests: []Test{{
			Stdin:          "cpp\n",
			ExpectedStdout: "hello cpp\n",
		}},
	})
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if result.Status != TopLevelStatusAccepted {
		t.Fatalf("status = %q, want %q; result=%+v", result.Status, TopLevelStatusAccepted, result)
	}
}

func requireShell(t *testing.T) {
	t.Helper()

	if _, err := exec.LookPath("sh"); err != nil {
		t.Skip("sh is required for runner command tests")
	}
}

func assertRootEmpty(t *testing.T, root string) {
	t.Helper()

	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("ReadDir returned error: %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("jail root has %d entries after Run, want 0", len(entries))
	}
}

func defaultLanguage(t *testing.T, id string) language.Definition {
	t.Helper()

	definition, ok := language.DefaultRegistry().Lookup(id)
	if !ok {
		t.Fatalf("%s language was not registered", id)
	}
	return definition
}
