package main

import (
	"fmt"
	"strconv"
	"strings"
)

func defaultEnv() *Env {
	env := NewEnv()
	env.Set("print", &Builtin{Name: "print", Fn: func(args ...Object) Object {
		parts := []any{}
		for _, a := range args {
			parts = append(parts, a.Inspect())
		}
		fmt.Println(parts...)
		return NIL_OBJ_V
	}})
	env.Set("type", &Builtin{Name: "type", Fn: func(args ...Object) Object {
		if len(args) != 1 {
			return &Error{Message: "type takes 1 arg"}
		}
		return &Str{Value: string(args[0].Type())}
	}})
	env.Set("len", &Builtin{Name: "len", Fn: func(args ...Object) Object {
		if len(args) != 1 {
			return &Error{Message: "len takes 1 arg"}
		}
		if s, ok := args[0].(*Str); ok {
			return &Number{Value: float64(len([]rune(s.Value)))}
		}
		return &Error{Message: "len only works on strings for now"}
	}})
	env.Set("str", &Builtin{Name: "str", Fn: func(args ...Object) Object {
		if len(args) != 1 {
			return &Error{Message: "str takes 1 arg"}
		}
		return &Str{Value: args[0].Inspect()}
	}})
	env.Set("num", &Builtin{Name: "num", Fn: func(args ...Object) Object {
		if len(args) != 1 {
			return &Error{Message: "num takes 1 arg"}
		}
		switch v := args[0].(type) {
		case *Number:
			return v
		case *Str:
			f, err := parseNum(v.Value)
			if err != nil {
				return &Error{Message: "cannot convert to number: " + v.Value}
			}
			return &Number{Value: f}
		case *Bool:
			if v.Value {
				return &Number{Value: 1}
			}
			return &Number{Value: 0}
		}
		return &Error{Message: "cannot convert to number"}
	}})
	return env
}

func parseNum(s string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(s), 64)
}
