package main

import (
	"fmt"
	"strings"
	"unicode"
)

func tokenize(input string) []string {
	var toks []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			toks = append(toks, cur.String())
			cur.Reset()
		}
	}
	for _, r := range input {
		if unicode.IsSpace(r) {
			flush()
		} else if strings.ContainsRune("=+*-/()", r) {
			flush()
			toks = append(toks, string(r))
		} else {
			cur.WriteRune(r)
		}
	}
	flush()
	return toks
}

func main() {
	src := "let x = 5 + 3 * (2 - 1)"
	fmt.Println(tokenize(src))
}
