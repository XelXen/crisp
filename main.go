package main

import "fmt"

func run(src string) {
	p := NewParser(NewLexer(src))
	prog := p.ParseProgram()
	if len(p.Errors()) > 0 {
		fmt.Println("parse errors:", p.Errors())
		return
	}
	env := map[string]Object{}
	fmt.Println(Eval(prog, env).Inspect())
}

func main() {
	run(`let i = 0; while (i < 5) { i = i + 1; } i;`)
	run(`let x = 3; if (x > 1) { while (x > 0) { x = x - 1; } } x;`)
}
