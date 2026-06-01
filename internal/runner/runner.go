// Package runner builds the nsjail command line argument and bulids/runs the request along with it's test cases
package runner

import (
	"github.com/thesouldev/goboxd/internal/parser"
)

type Result struct {
	Result string
}

func Run(req *parser.Request) *Result {
	// if interpreted language run the tests directly
	// else first build the code, then run the tests
	// return result in the end
	// var res Result
	return nil
}
func Build()    {}
func RunTests() {}
