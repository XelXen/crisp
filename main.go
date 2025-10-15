package main

import "fmt"

func main() {
	input := `let x = 2 + 3 * 4;`
	l := NewLexer(input)
	p := NewParser(l)
	prog := p.ParseProgram()
	fmt.Println(prog.String())
}
