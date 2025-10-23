package main

import "fmt"

func main() {
	for _, src := range []string{`2 + 3 * 4;`, `(2 + 3) * 4;`, `10 - 2 / 2;`} {
		p := NewParser(NewLexer(src))
		prog := p.ParseProgram()
		env := map[string]float64{}
		fmt.Println(src, "=>", Eval(prog, env))
	}
}
