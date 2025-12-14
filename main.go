package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) > 1 {
		data, err := os.ReadFile(os.Args[1])
		if err != nil {
			fmt.Println("cant read file:", err)
			os.Exit(1)
		}
		p := NewParser(NewLexer(string(data)))
		prog := p.ParseProgram()
		if len(p.Errors()) > 0 {
			fmt.Println("parse errors:", p.Errors())
			os.Exit(1)
		}
		env := defaultEnv()
		out := Eval(prog, env)
		if e, ok := out.(*Error); ok {
			fmt.Println(e.Inspect())
			os.Exit(1)
		}
		return
	}
	StartRepl()
}
