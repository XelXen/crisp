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
	runes := []rune(input)
	i := 0
	for i < len(runes) {
		r := runes[i]
		if r == '"' {
			flush()
			j := i + 1
			for j < len(runes) && runes[j] != '"' {
				j++
			}
			if j < len(runes) {
				toks = append(toks, string(runes[i:j+1]))
				i = j + 1
			} else {
				toks = append(toks, string(runes[i:]))
				i = j
			}
			continue
		}
		if unicode.IsSpace(r) {
			flush()
			i++
			continue
		}
		// two-char operators
		if i+1 < len(runes) {
			two := string(runes[i : i+2])
			if two == "==" || two == "!=" || two == "<=" || two == ">=" {
				flush()
				toks = append(toks, two)
				i += 2
				continue
			}
		}
		if strings.ContainsRune("=+*-/<>!(),;{}", r) {
			flush()
			toks = append(toks, string(r))
			i++
			continue
		}
		cur.WriteRune(r)
		i++
	}
	flush()
	return toks
}

func main() {
	for _, s := range []string{"x == 5", "y != 2", "a <= b", "c >= d"} {
		fmt.Println(tokenize(s))
	}
}
