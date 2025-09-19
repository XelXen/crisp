package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

func tokenize(input string) []string {
	var toks []string
	var cur strings.Builder
	flush := func() {
		if cur.Len() > 0 {
			s := cur.String()
			// try to normalize numbers early (naive)
			if _, err := strconv.ParseFloat(s, 64); err == nil {
				toks = append(toks, "NUM:"+s)
			} else {
				toks = append(toks, s)
			}
			cur.Reset()
		}
	}
	i := 0
	runes := []rune(input)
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
		} else if strings.ContainsRune("=+*-/(),;{}", r) {
			flush()
			toks = append(toks, string(r))
		} else {
			cur.WriteRune(r)
		}
		i++
	}
	flush()
	return toks
}

func main() {
	src := "let pi = 3.14 + 2"
	fmt.Println(tokenize(src))
}
