package main

import "fmt"

func main() {
	input := `let x = 2 + 3 * 4; x + 1;`
	l := NewLexer(input)
	p := NewParser(l)
	prog := p.ParseProgram()
	env := map[string]float64{}
	fmt.Println(Eval(prog, env)) // expect 21 with left-to-right bug ((2+3)*4=20, +1=21)
}
