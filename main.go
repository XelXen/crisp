package main

import "fmt"

func main() {
	input := `let x = 5 + 10;`
	l := NewLexer(input)
	for {
		tok := l.NextToken()
		fmt.Println(tok)
		if tok.Type == EOF {
			break
		}
	}
}
