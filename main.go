package main

import (
	"fmt"
	"strings"
)

func tokenize(input string) []string {
	// super naive first attempt - just split on spaces
	return strings.Fields(input)
}

func main() {
	src := "let x = 5 + 3"
	fmt.Println(tokenize(src))
}
