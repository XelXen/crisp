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
	run(`let x = 2 + 3 * 4; x;`)
	run(`!true;`)
	run(`-5 + 10;`)
	run(`"foo" + "bar";`)
	run(`3 < 5;`)
}
