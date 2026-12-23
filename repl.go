package main

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"sort"
	"strings"
	"sync/atomic"
)

func StartRepl() {
	env := defaultEnv()
	catchInterrupts()
	fmt.Println("crisp " + version + " - type :quit to exit")
	var buf string
	for {
		if buf == "" {
			fmt.Print(">> ")
		} else {
			fmt.Print(".. ")
		}
		line, err := stdin.ReadString('\n')
		if err != nil && line == "" {
			break
		}
		line = strings.TrimRight(line, "\r\n")
		if strings.TrimSpace(line) == ":quit" {
			buf = ""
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
				fmt.Printf("%s = %s\n", k, dump[k].Inspect())
			}
			continue
		}
		if len(strings.TrimSpace(line)) == 0 && buf == "" {
			continue
		}
		buf += line + "\n"
		saveHistory(line)
		if openBrackets(buf) > 0 {
			continue
		}
		src := buf
		buf = ""
		p := NewParser(NewLexer(src))
		prog := p.ParseProgram()
		if len(p.Errors()) > 0 {
			fmt.Println("oops:", strings.Join(p.Errors(), "\n"))
			continue
		}
		running.Store(true)
		out := Eval(prog, env)
		running.Store(false)
		interrupted.Store(false)
		if _, ok := out.(*Nil); !ok {
			fmt.Println(out.Inspect())
		}
	}
}

// running is true while user code executes.
var running atomic.Bool

// catchInterrupts lets ctrl-c stop runaway code without losing the session.
// At the prompt it still quits.
func catchInterrupts() {
	ch := make(chan os.Signal, 1)
	signal.Notify(ch, os.Interrupt)
	go func() {
		for range ch {
			if !running.Load() {
				fmt.Println()
				os.Exit(130)
			}
			interrupted.Store(true)
		}
	}()
}

// openBrackets counts how many ( [ { are still waiting to be closed.
func openBrackets(src string) int {
	depth := 0
	for l := NewLexer(src); ; {
		switch t := l.NextToken(); t.Type {
		case LBRACE, LPAREN, LBRACKET:
			depth++
		case RBRACE, RPAREN, RBRACKET:
			depth--
		case EOF:
			return depth
		}
	}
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
