package main

import "fmt"

func run(src string) {
	p := NewParser(NewLexer(src))
	prog := p.ParseProgram()
	if len(p.Errors()) > 0 {
		fmt.Println("parse errors:", p.Errors())
		return
	}
	env := defaultEnv()
	out := Eval(prog, env)
	fmt.Println("=> " + out.Inspect())
}

func main() {
	run(`print(1 + 2);`)
	run(`print("hello", 42, true);`)
	run(`// a comment
print(1); // trailing`)
}
