package main

import (
	"bufio"
	"fmt"
	"os"
)

func StartRepl() {
	sc := bufio.NewScanner(os.Stdin)
	env := defaultEnv()
	fmt.Println("crisp v0.0.1 - type stuff, ctrl-c to quit")
	for {
		fmt.Print(">> ")
		if !sc.Scan() {
			break
		}
		line := sc.Text()
		if len(line) == 0 {
			continue
		}
		// BUG: crashes on empty input? parse of "" yields no stmts, Eval returns nil-ish? actually ok, but scanner token too long panics unchecked
		p := NewParser(NewLexer(line))
		prog := p.ParseProgram()
		if len(p.Errors()) > 0 {
			fmt.Println("oops:", p.Errors())
			continue
		}
		out := Eval(prog, env)
		fmt.Println(out.Inspect())
	}
}
