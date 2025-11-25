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
	run(`if (true) { 10 } else { 20 }`)
	run(`let x = 5; if (x > 3) { x * 2 } else { 0 }`)
	run(`if (false) { 1 }`)
}
