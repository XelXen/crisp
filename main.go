package main

import "fmt"

func main() {
	src := `let x = 5; x = x + 2; x * 2;`
	p := NewParser(NewLexer(src))
	prog := p.ParseProgram()
	fmt.Println(prog.String())
	fmt.Println(Eval(prog, map[string]float64{}))
}
