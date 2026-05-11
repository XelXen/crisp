package main

import "testing"

func evalSrc(t *testing.T, src string) Object {
	t.Helper()
	p := NewParser(NewLexer(src))
	prog := p.ParseProgram()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	out := Eval(prog, NewEnv())
	if e, ok := out.(*Error); ok {
		t.Fatalf("eval error: %s", e.Inspect())
	}
	return out
}

func TestLexerBasic(t *testing.T) {
	l := NewLexer(`let x = 5;`)
	want := []TokenType{LET, IDENT, ASSIGN, NUMBER, SEMICOLON, EOF}
	for _, w := range want {
		got := l.NextToken()
		if got.Type != w {
			t.Fatalf("want %s got %s (%q)", w, got.Type, got.Literal)
		}
	}
}

func TestPrecedence(t *testing.T) {
	out := evalSrc(t, `2 + 3 * 4;`)
	if out.Inspect() != "14" {
		t.Fatalf("want 14 got %s", out.Inspect())
	}
}

func TestIfElse(t *testing.T) {
	out := evalSrc(t, `if (1 < 2) { 10 } else { 20 }`)
	if out.Inspect() != "10" {
		t.Fatalf("want 10 got %s", out.Inspect())
	}
}

func TestWhile(t *testing.T) {
	out := evalSrc(t, `let i = 0; while (i < 5) { i = i + 1; } i;`)
	if out.Inspect() != "5" {
		t.Fatalf("want 5 got %s", out.Inspect())
	}
}

func TestFib(t *testing.T) {
	out := evalSrc(t, `fn fib(n) { if (n < 2) { return n; } return fib(n-1) + fib(n-2); } fib(10);`)
	if out.Inspect() != "55" {
		t.Fatalf("want 55 got %s", out.Inspect())
	}
}

func TestClosure(t *testing.T) {
	out := evalSrc(t, `fn o(x) { fn i(y) { return x + y; } return i; } let f = o(10); f(5);`)
	if out.Inspect() != "15" {
		t.Fatalf("want 15 got %s", out.Inspect())
	}
}

func TestBreakContinue(t *testing.T) {
	out := evalSrc(t, `let s = 0; let i = 0; while (true) { i = i + 1; if (i > 10) { break; } if (i % 2 == 0) { continue; } s = s + i; } s;`)
	if out.Inspect() != "25" {
		t.Fatalf("want 25 got %s", out.Inspect())
	}
}
