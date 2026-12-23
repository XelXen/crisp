package main

import (
	"fmt"
	"io"
	"os"
)

const version = "0.2.0"

func main() {
	if len(os.Args) > 1 && (os.Args[1] == "--version" || os.Args[1] == "-v") {
		fmt.Println("crisp " + version)
		return
	}
	if len(os.Args) > 1 {
		data, err := readSource(os.Args[1])
		if err != nil {
			fmt.Println("cant read file:", err)
			os.Exit(1)
		}
		p := NewParser(NewLexer(string(data)))
		prog := p.ParseProgram()
		if len(p.Errors()) > 0 {
			for _, e := range p.Errors() {
				fmt.Println("parse error:", e)
			}
			os.Exit(1)
		}
		cliArgs = os.Args[2:]
		out := Eval(prog, defaultEnv())
		if e, ok := out.(*Error); ok {
			fmt.Println(e.Inspect())
			os.Exit(1)
		}
		return
	}
	StartRepl()
}

// readSource takes a file name, or - for a program that comes through a pipe.
func readSource(name string) ([]byte, error) {
	if name == "-" {
		return io.ReadAll(os.Stdin)
	}
	return os.ReadFile(name)
}
