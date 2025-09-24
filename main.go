package main

import "fmt"

func main() {
	t := Token{Type: LET, Literal: "let"}
	fmt.Println(t, LookupIdent("if"), LookupIdent("foo"))
}
