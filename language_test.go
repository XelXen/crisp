package main

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// runProgram runs src like `crisp file` does and returns what it printed.
func runProgram(src, input string) string {
	var out bytes.Buffer
	stdout, stdin = &out, bufio.NewReader(strings.NewReader(input))
	defer func() { stdout, stdin = os.Stdout, bufio.NewReader(os.Stdin) }()
	p := NewParser(NewLexer(src))
	prog := p.ParseProgram()
	for _, e := range p.Errors() {
		return "parse error: " + e + "\n"
	}
	if e, ok := Eval(prog, defaultEnv()).(*Error); ok {
		out.WriteString(e.Inspect() + "\n")
	}
	return out.String()
}

// TestLanguage runs every case in tests/*.txt, see tests/README.md.
func TestLanguage(t *testing.T) {
	files, _ := filepath.Glob("tests/*.txt")
	if len(files) == 0 {
		t.Fatal("no test files")
	}
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, c := range strings.Split("\n"+string(data), "\n=== ")[1:] {
			title, rest, _ := strings.Cut(c, "\n")
			input := ""
			for strings.HasPrefix(rest, "<<< ") {
				var line string
				line, rest, _ = strings.Cut(rest, "\n")
				input += line[4:] + "\n"
			}
			src, want, ok := strings.Cut(rest, "\n---\n")
			if !ok {
				t.Fatalf("%s: case %q has no ---", file, title)
			}
			want = strings.TrimSuffix(want, "\n") + "\n"
			t.Run(filepath.Base(file)+"/"+title, func(t *testing.T) {
				if got := runProgram(src, input); got != want {
					t.Errorf("%s\n--- want\n%s--- got\n%s", src, want, got)
				}
			})
		}
	}
}
