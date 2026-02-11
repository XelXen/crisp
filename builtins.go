package main

import "fmt"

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
	return env
}
