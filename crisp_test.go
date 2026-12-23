package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func evalSrc(t *testing.T, src string) Object {
	t.Helper()
	p := NewParser(NewLexer(src))
	prog := p.ParseProgram()
	if len(p.Errors()) > 0 {
		t.Fatalf("parse errors: %v", p.Errors())
	}
	out := Eval(prog, defaultEnv())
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

func evalErr(t *testing.T, src string) string {
	t.Helper()
	p := NewParser(NewLexer(src))
	prog := p.ParseProgram()
	if len(p.Errors()) > 0 {
		return "parse: " + strings.Join(p.Errors(), "|")
	}
	out := Eval(prog, NewEnv())
	if e, ok := out.(*Error); ok {
		return e.Inspect()
	}
	t.Fatalf("expected error, got %s", out.Inspect())
	return ""
}

func TestArityError(t *testing.T) {
	msg := evalErr(t, `fn a(x, y) { x } a(1);`)
	if !strings.Contains(msg, "wrong number of args") {
		t.Fatalf("want arity error, got %s", msg)
	}
}

func TestDivByZero(t *testing.T) {
	msg := evalErr(t, `1 / 0;`)
	if !strings.Contains(msg, "division by zero") {
		t.Fatalf("want div error, got %s", msg)
	}
}

func TestUndefinedVar(t *testing.T) {
	msg := evalErr(t, `nope + 1;`)
	if !strings.Contains(msg, "undefined variable") {
		t.Fatalf("want undefined var, got %s", msg)
	}
}

func TestBreakOutsideLoop(t *testing.T) {
	msg := evalErr(t, `break;`)
	if !strings.Contains(msg, "break/continue outside loop") {
		t.Fatalf("want break error, got %s", msg)
	}
}

func TestUnterminatedString(t *testing.T) {
	l := NewLexer(`"abc`)
	tok := l.NextToken()
	if tok.Type != ILLEGAL {
		t.Fatalf("want ILLEGAL got %s", tok.Type)
	}
}

func TestNilDefault(t *testing.T) {
	out := evalSrc(t, `let x; x;`)
	if out.Inspect() != "nil" {
		t.Fatalf("want nil got %s", out.Inspect())
	}
}

func TestStringCmp(t *testing.T) {
	out := evalSrc(t, `"a" < "b";`)
	if out.Inspect() != "true" {
		t.Fatalf("want true got %s", out.Inspect())
	}
}

func TestBuiltins(t *testing.T) {
	out := evalSrc(t, `len("hi");`)
	if out.Inspect() != "2" {
		t.Fatalf("want 2 got %s", out.Inspect())
	}
	out = evalSrc(t, `type(1) + "/" + str(num("3"));`)
	if out.Inspect() != "NUMBER/3" {
		t.Fatalf("want NUMBER/3 got %s", out.Inspect())
	}
	out = evalSrc(t, `min(3, 1, 2) + max(3, 1, 2) + abs(0 - 5);`)
	if out.Inspect() != "9" {
		t.Fatalf("want 9 got %s", out.Inspect())
	}
}

func TestEmptyAndCommentOnly(t *testing.T) {
	for _, src := range []string{``, `// just a comment`, `;;;`} {
		p := NewParser(NewLexer(src))
		prog := p.ParseProgram()
		if len(p.Errors()) > 0 {
			t.Fatalf("parse errors for %q: %v", src, p.Errors())
		}
		out := Eval(prog, NewEnv())
		if _, ok := out.(*Nil); !ok {
			t.Fatalf("want nil for %q, got %s", src, out.Inspect())
		}
	}
}

func TestAssignDefines(t *testing.T) {
	out := evalSrc(t, `x = 5; x;`)
	if out.Inspect() != "5" {
		t.Fatalf("want 5 got %s", out.Inspect())
	}
}

func tokens(src string) []Token {
	l := NewLexer(src)
	out := []Token{}
	for {
		t := l.NextToken()
		if t.Type == EOF {
			return out
		}
		out = append(out, t)
	}
}

func TestCommentRuns(t *testing.T) {
	got := tokens("// one\n// two\n\n  // three\nx // tail\n// end")
	if len(got) != 1 || got[0].Literal != "x" {
		t.Fatalf("want only x, got %v", got)
	}
}

func TestTokenLines(t *testing.T) {
	got := tokens("a +\n// note\n b\n\n;\"s\"")
	want := []int{1, 1, 3, 5, 5}
	for i, line := range want {
		if got[i].Line != line {
			t.Fatalf("token %q: want line %d got %d", got[i].Literal, line, got[i].Line)
		}
	}
}

func TestLexerWords(t *testing.T) {
	got := tokens(`x1 1e5 2.5e-3 3e "é\e\r"`)
	want := []string{"x1", "1e5", "2.5e-3", "3", "e", "é\x1b\r"}
	if len(got) != len(want) {
		t.Fatalf("want %d tokens, got %v", len(want), got)
	}
	for i, w := range want {
		if got[i].Literal != w {
			t.Fatalf("want %q got %q", w, got[i].Literal)
		}
	}
}

func parseErr(src string) string {
	p := NewParser(NewLexer(src))
	p.ParseProgram()
	return strings.Join(p.Errors(), "|")
}

func TestParseErrors(t *testing.T) {
	for src, want := range map[string]string{
		"let x = 1;\nlet y = (3;": "line 2: expected ) to close ( from line 2, got ;",
		"print(1\nprint(2)":       "line 2: expected ) after arguments, got name print",
		"fn f() {\n  print(1);\n": "line 3: expected } to close { from line 1",
		"let = 5;":                "line 1: expected a name after let, got =",
		"let x 5;":                "line 1: expected = after let x, got number 5",
		"1 + ;":                   "line 1: expected an expression, got ;",
		"let a = 1 @ 2;":          `line 1: expected an expression, got unexpected character "@"`,
		"let a\u200b = 2;":        `line 1: expected = after let a, got unexpected character "\u200b"`,
		"print(\"abc":             "line 1: expected an expression, got unterminated string literal",
		"if (true) print(1);":     "line 1: expected { after if condition, got name print",
		"fn (1) { }":              "line 1: expected a name as parameter name, got number 1",
	} {
		if got := parseErr(src); got != want {
			t.Errorf("%q:\nwant %s\ngot  %s", src, want, got)
		}
	}
}

func TestStatementForms(t *testing.T) {
	for src, want := range map[string]string{
		`fn f() { let x; x = 5; ; return x; } f();`:            "5",
		`fn f() { return; } f();`:                              "nil",
		`fn f() { return } f();`:                               "nil",
		`fn f() { fn g() { 1 }; g() } f();`:                    "1",
		`let a = 5; if (a) > 3 { "yes" } else { "no" }`:        "yes",
		`let a = 1; let b = 0; if (a) && (b) { 1 } else { 2 }`: "2",
		`let i = 0; while (i) < 4 { i = i + 1; } i;`:           "4",
		`let a = 1 let b = 2 a + b`:                            "3",
	} {
		if got := evalSrc(t, src).Inspect(); got != want {
			t.Errorf("%s: want %s got %s", src, want, got)
		}
	}
}

func TestRuntimeErrorLines(t *testing.T) {
	for src, want := range map[string]string{
		"let a = 1;\nprint2(a);":                     "ERROR: undefined variable: print2 (did you forget let?) (line 2)",
		"fn half(n) {\n  return n / 0;\n}\nhalf(4);": "ERROR: division by zero (line 2)",
		"let s = \"a\"\n  - \"b\";":                  "ERROR: bad string op: - (line 2)",
		"\n\n5(1);":                                  "ERROR: not a function: got NUMBER (line 3)",
		"fn f() {\n  break;\n}\nf();":                "ERROR: break/continue outside loop (line 2)",
	} {
		if got := evalErr(t, src); got != want {
			t.Errorf("%q:\nwant %s\ngot  %s", src, want, got)
		}
	}
}

func TestUnwinding(t *testing.T) {
	for src, want := range map[string]string{
		// return/break inside an operand must leave the function/loop
		`fn f() { str(if (true) { return 5; }); return 6; } f();`:                             "5",
		`fn f() { return 1 + if (true) { return 5; } else { 2 }; } f();`:                      "5",
		`let n = 0; while (true) { n = n + 1; let x = if (n > 3) { break; } else { n }; } n;`: "4",
	} {
		if got := evalSrc(t, src).Inspect(); got != want {
			t.Errorf("%s: want %s got %s", src, want, got)
		}
	}
}

func TestNumbersPrintPlainly(t *testing.T) {
	for src, want := range map[string]string{
		"1000000;": "1000000", "123456789;": "123456789", "0.1 + 0.2;": "0.30000000000000004",
		"0 * -1;": "0", "1e20;": "100000000000000000000", "1e21;": "1e+21", "0.000001;": "0.000001",
		"0.0000001;": "1e-07", "1e300 * 1e300;": "+Inf", "-1.5;": "-1.5",
	} {
		if got := evalSrc(t, src).Inspect(); got != want {
			t.Errorf("%s want %s got %s", src, want, got)
		}
	}
}

func TestNotMatchesTruthiness(t *testing.T) {
	out := evalSrc(t, `str(!"") + str(!"a") + str(!0) + str(!nil) + str(!print);`)
	if out.Inspect() != "truefalsetruetruefalse" {
		t.Fatalf("got %s", out.Inspect())
	}
}

// some of them wait for input or never end, so they are only parsed
func TestExamples(t *testing.T) {
	files, _ := filepath.Glob("examples/*.crisp")
	if len(files) < 10 {
		t.Fatalf("only %d examples?", len(files))
	}
	for _, file := range files {
		src, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		p := NewParser(NewLexer(string(src)))
		p.ParseProgram()
		if len(p.Errors()) > 0 {
			t.Errorf("%s: %v", file, p.Errors())
		}
	}
}

func TestLongLoopsAndDeepCalls(t *testing.T) {
	out := evalSrc(t, `let i = 0; while (i < 1500000) { i = i + 1; } i;`)
	if out.Inspect() != "1500000" {
		t.Fatalf("got %s", out.Inspect())
	}
	out = evalSrc(t, `fn down(n) { if (n == 0) { return 0; } return 1 + down(n - 1); } down(9000);`)
	if out.Inspect() != "9000" {
		t.Fatalf("got %s", out.Inspect())
	}
	if msg := evalErr(t, `fn f(n) { return f(n + 1); } f(0);`); !strings.Contains(msg, "stack overflow") {
		t.Fatalf("got %s", msg)
	}
}
