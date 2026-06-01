// Package runner builds the nsjail command line argument and bulids/runs the request along with it's test cases
package runner

import (
	"fmt"
	"log/slog"
	"os"
	"os/exec"

	"github.com/thesouldev/goboxd/internal/config"
	"github.com/thesouldev/goboxd/internal/parser"
)

type Result struct {
	Result string
}

func WriteSource(src string, path string) {
	err := os.WriteFile(path, []byte(src), 0o644)
	if err != nil {
		fmt.Println("error writing to file:", err)
		return
	}
	fmt.Println("File written successfully!")
}

func Run(req *parser.Request) *Result {
	var lang config.Language
	for _, _lang := range config.GlobalConfig.Languages {
		if _lang.ID == req.Language {
			fmt.Printf(lang.ID)
			lang = _lang
		}
	}

	var isInterpreted bool
	if lang.Build == nil {
		isInterpreted = true
	} else {
		isInterpreted = false
	}
	slog.Debug("interpreation", "isInterpreted", isInterpreted)

	// write source,tests to file
	WriteSource(req.Source, "src.text")
	// if interpreted language run the tests directly

	Build()
	// else first build the code, then run the tests
	//
	// return result in the end
	// var res Result
	return nil
}

func Build() {
	cmd := exec.Command("nsjail")
	output, err := cmd.Output()
	if err != nil {
		// slog.Error("executing command", "err", err)
	}
	fmt.Print(string(output))
}
func RunTests() {}
