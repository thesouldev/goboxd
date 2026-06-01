package runner

import "testing"

func TestSandboxChildCommandUsesEnvForBareProgram(t *testing.T) {
	command := sandboxChildCommand(commandInvocation{
		program: "python3",
		args:    []string{"main.py"},
	})

	if command.Program != "/usr/bin/env" {
		t.Fatalf("program = %q, want /usr/bin/env", command.Program)
	}

	wantArgs := []string{"python3", "main.py"}
	if len(command.Args) != len(wantArgs) {
		t.Fatalf("args = %#v, want %#v", command.Args, wantArgs)
	}
	for i := range wantArgs {
		if command.Args[i] != wantArgs[i] {
			t.Fatalf("args = %#v, want %#v", command.Args, wantArgs)
		}
	}
}

func TestSandboxChildCommandPreservesPathProgram(t *testing.T) {
	command := sandboxChildCommand(commandInvocation{
		program: "./main",
		args:    []string{"--flag"},
	})

	if command.Program != "./main" {
		t.Fatalf("program = %q, want ./main", command.Program)
	}
	if len(command.Args) != 1 || command.Args[0] != "--flag" {
		t.Fatalf("args = %#v, want --flag", command.Args)
	}
}
