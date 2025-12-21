package main

import "fmt"

type ObjectType string

const (
	NUMBER_OBJ = "NUMBER"
	BOOL_OBJ   = "BOOL"
	STRING_OBJ = "STRING"
	NIL_OBJ    = "NIL"
	ERROR_OBJ  = "ERROR"
)

type Object interface {
	Type() ObjectType
	Inspect() string
}

type Number struct{ Value float64 }

func (n *Number) Type() ObjectType { return NUMBER_OBJ }
func (n *Number) Inspect() string  { return fmt.Sprintf("%v", n.Value) }

type Bool struct{ Value bool }

func (b *Bool) Type() ObjectType { return BOOL_OBJ }
func (b *Bool) Inspect() string {
	if b.Value {
		return "true"
	}
	return "false"
}

type Str struct{ Value string }

func (s *Str) Type() ObjectType { return STRING_OBJ }
func (s *Str) Inspect() string  { return s.Value }

type Nil struct{}

func (n *Nil) Type() ObjectType { return NIL_OBJ }
func (n *Nil) Inspect() string  { return "nil" }

type Error struct{ Message string }

func (e *Error) Type() ObjectType { return ERROR_OBJ }
func (e *Error) Inspect() string  { return "ERROR: " + e.Message }

type Function struct {
	Params []string
	Body   *BlockStmt
	Env    map[string]Object
}

func (f *Function) Type() ObjectType { return "FUNCTION" }
func (f *Function) Inspect() string  { return "<fn>" }

type ReturnValue struct {
	Value Object
}

func (r *ReturnValue) Type() ObjectType { return "RETURN" }
func (r *ReturnValue) Inspect() string  { return r.Value.Inspect() }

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
