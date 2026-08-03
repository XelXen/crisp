package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func StartRepl() {
	sc := bufio.NewScanner(os.Stdin)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	env := defaultEnv()
	fmt.Println("crisp " + version + " - type :quit to exit")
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
		if strings.TrimSpace(line) == ":env" && buf == "" {
			dump := env.Dump()
			keys := make([]string, 0, len(dump))
			for k := range dump {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				v := dump[k]
				if _, ok := v.(*Builtin); ok {
					continue
				}
				fmt.Printf("%s = %s\n", k, v.Inspect())
			}
			continue
		}
		if len(strings.TrimSpace(line)) == 0 && buf == "" {
			continue
		}
		buf += line + "\n"
		saveHistory(line)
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

func histPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".crisp_history")
}

func saveHistory(line string) {
	trimmed := strings.TrimSpace(line)
	if trimmed == "" || strings.HasPrefix(trimmed, ":") {
		return
	}
	p := histPath()
	if p == "" {
		return
	}
	f, err := os.OpenFile(p, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0600)
	if err != nil {
		return
	}
	defer f.Close()
	fmt.Fprintln(f, line)
}
