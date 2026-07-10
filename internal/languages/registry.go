package languages

import "fmt"

// Definition contains the fixed compile and run commands for one supported language.
// Commands are never accepted from an HTTP request.
type Definition struct { Name, MainFile string; Compile []string; Run []string }

var registry = map[string]Definition{
	"python3": {Name:"python3", MainFile:"main.py", Run:[]string{"python3", "main.py"}},
	"bash": {Name:"bash", MainFile:"main.sh", Run:[]string{"bash", "main.sh"}},
	"node": {Name:"node", MainFile:"main.js", Run:[]string{"node", "main.js"}},
	"c": {Name:"c", MainFile:"main.c", Compile:[]string{"gcc", "-O2", "-o", "program", "main.c"}, Run:[]string{"./program"}},
	"cpp": {Name:"cpp", MainFile:"main.cpp", Compile:[]string{"g++", "-O2", "-o", "program", "main.cpp"}, Run:[]string{"./program"}},
	"java": {Name:"java", MainFile:"Main.java", Compile:[]string{"javac", "Main.java"}, Run:[]string{"java", "Main"}},
	"verilog": {Name:"verilog", MainFile:"main.v", Compile:[]string{"iverilog", "-o", "program", "main.v"}, Run:[]string{"vvp", "program"}},
}

func Get(name string) (Definition, error) { d, ok := registry[name]; if !ok { return Definition{}, fmt.Errorf("unsupported language %q", name) }; return d, nil }
func Names() []string { return []string{"bash", "c", "cpp", "java", "node", "python3", "verilog"} }
