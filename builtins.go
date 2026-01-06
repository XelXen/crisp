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
	return env
}
