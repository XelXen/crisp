package main

import (
	"math"
	"strconv"
	"strings"
)

type ObjectType string

const (
	NUMBER_OBJ = "NUMBER"
	BOOL_OBJ   = "BOOL"
	STRING_OBJ = "STRING"
	NIL_OBJ    = "NIL"
	ERROR_OBJ  = "ERROR"
	ARRAY_OBJ  = "ARRAY"
)

type Object interface {
	Type() ObjectType
	Inspect() string
}

type Number struct{ Value float64 }

func (n *Number) Type() ObjectType { return NUMBER_OBJ }
func (n *Number) Inspect() string  { return formatNum(n.Value) }

// formatNum prints everyday numbers plainly (1000000, not 1e+06) and keeps
// exponents for values whose digits would run on: below 1e-6, from 1e21 up.
func formatNum(v float64) string {
	if v == 0 {
		return "0" // no "-0"
	}
	if a := math.Abs(v); a < 1e-6 || a >= 1e21 {
		return strconv.FormatFloat(v, 'g', -1, 64)
	}
	return strconv.FormatFloat(v, 'f', -1, 64)
}

type Bool struct{ Value bool }

func (b *Bool) Type() ObjectType { return BOOL_OBJ }
func (b *Bool) Inspect() string {
	if b.Value {
		return "true"
	}
	return "false"
}

type Str struct {
	Value string
	chars []rune
}

// Chars splits the string into characters. It remembers them, so that s[i]
// and len(s) in a loop don't walk the whole string every time.
func (s *Str) Chars() []rune {
	if s.chars == nil {
		s.chars = []rune(s.Value)
	}
	return s.chars
}

func (s *Str) Type() ObjectType { return STRING_OBJ }
func (s *Str) Inspect() string  { return s.Value }

// Array is a growable list, shared by reference like functions are.
type Array struct {
	Items []Object
	depth int // >0 while Inspect is inside it, so cycles print as [...]
}

func (a *Array) Type() ObjectType { return ARRAY_OBJ }
func (a *Array) Inspect() string  { return a.inspect(0) }

// arrays nested deeper than this print as [...]
const maxPrintDepth = 100

func (a *Array) inspect(level int) string {
	if a.depth > 0 || level >= maxPrintDepth {
		return "[...]"
	}
	a.depth++
	defer func() { a.depth-- }()
	parts := make([]string, len(a.Items))
	for i, item := range a.Items {
		switch v := item.(type) {
		case *Str:
			parts[i] = quote(v.Value)
		case *Array:
			parts[i] = v.inspect(level + 1)
		default:
			parts[i] = item.Inspect()
		}
	}
	return "[" + strings.Join(parts, ", ") + "]"
}

var quoteReplacer = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\t", `\t`, "\r", `\r`, "\x1b", `\e`)

// quote writes s as it would look in source, for strings inside arrays.
func quote(s string) string { return `"` + quoteReplacer.Replace(s) + `"` }

type Nil struct{}

func (n *Nil) Type() ObjectType { return NIL_OBJ }
func (n *Nil) Inspect() string  { return "nil" }

type Error struct {
	Message string
	Line    int // 0 until the evaluator knows it
}

func (e *Error) Type() ObjectType { return ERROR_OBJ }
func (e *Error) Inspect() string {
	if e.Line == 0 {
		return "ERROR: " + e.Message
	}
	return "ERROR: " + e.Message + " (line " + strconv.Itoa(e.Line) + ")"
}

type Function struct {
	Params []string
	Body   *BlockStmt
	Env    *Env
}

func (f *Function) Type() ObjectType { return "FUNCTION" }
func (f *Function) Inspect() string  { return "<fn>" }

type ReturnValue struct {
	Value Object
}

func (r *ReturnValue) Type() ObjectType { return "RETURN" }
func (r *ReturnValue) Inspect() string  { return r.Value.Inspect() }

type BreakObj struct{ Line int }

func (b *BreakObj) Type() ObjectType { return "BREAK" }
func (b *BreakObj) Inspect() string  { return "<break>" }

type ContinueObj struct{ Line int }

func (c *ContinueObj) Type() ObjectType { return "CONTINUE" }
func (c *ContinueObj) Inspect() string  { return "<continue>" }

type Builtin struct {
	Name string
	Fn   func(args ...Object) Object
}

func (b *Builtin) Type() ObjectType { return "BUILTIN" }
func (b *Builtin) Inspect() string  { return "<builtin " + b.Name + ">" }

var (
	TRUE_OBJ  = &Bool{Value: true}
	FALSE_OBJ = &Bool{Value: false}
	NIL_OBJ_V = &Nil{}
)

// Env is a chained scope: lookups walk outwards, lets define locally.
// The outermost one holds the builtins and is read-only for programs.
type Env struct {
	store  map[string]Object
	outer  *Env
	frozen bool
}

func NewEnv() *Env {
	return &Env{store: map[string]Object{}}
}

func NewEnclosed(outer *Env) *Env {
	return &Env{store: map[string]Object{}, outer: outer}
}

func (e *Env) Get(name string) (Object, bool) {
	if v, ok := e.store[name]; ok {
		return v, true
	}
	if e.outer != nil {
		return e.outer.Get(name)
	}
	return nil, false
}

func (e *Env) Set(name string, val Object) Object {
	e.store[name] = val
	return val
}

// Assign updates the nearest existing binding, or defines locally.
// Builtins don't count: assigning to one shadows it instead.
func (e *Env) Assign(name string, val Object) Object {
	for s := e; s != nil && !s.frozen; s = s.outer {
		if _, ok := s.store[name]; ok {
			s.store[name] = val
			return val
		}
	}
	e.store[name] = val
	return val
}

// Dump returns a copy of the current scope's bindings.
func (e *Env) Dump() map[string]Object {
	out := map[string]Object{}
	for k, v := range e.store {
		out[k] = v
	}
	return out
}
