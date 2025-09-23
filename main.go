package main

import (
	"fmt"
	"strings"
	"unicode"
)

var keywords = map[string]bool{
	"let": true, "if": true, "else": true,
	"fn": true, "true": true, "false": true, "nil": true,
}

func tokenize(input string) []string {
	var toks []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			s := cur.String()
			if keywords[s] {
				toks = append(toks, "KW:"+s)
			} else {
				toks = append(toks, s)
			}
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
	fmt.Println(tokenize(`let x = 5
if x == 5 { x } else { nil }`))
}
