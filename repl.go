package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func StartRepl() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	env := defaultEnv()
	fmt.Println("crisp v0.0.2 - type :quit to exit")
	var buf string
	for {
		if buf == "" {
			fmt.Print(">> ")
		} else {
			fmt.Print(".. ")
		}
		if !sc.Scan() {
			break
		}
		line := sc.Text()
		if strings.TrimSpace(line) == ":quit" && buf == "" {
			break
		}
		if len(strings.TrimSpace(line)) == 0 && buf == "" {
			continue
		}
		buf += line + "\n"
		if openBraces(buf) > 0 {
			continue
		}
		src := buf
		buf = ""
		p := NewParser(NewLexer(src))
		prog := p.ParseProgram()
		if len(p.Errors()) > 0 {
			fmt.Println("oops:", p.Errors())
			continue
		}
		out := Eval(prog, env)
		if _, ok := out.(*Nil); !ok {
			fmt.Println(out.Inspect())
		}
	}
}

func openBraces(s string) int {
	depth := 0
	inStr := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c == '"' {
			inStr = !inStr
			continue
		}
		if inStr {
			continue
		}
		if c == '{' {
			depth++
		} else if c == '}' {
			depth--
		}
	}
	return depth
}
