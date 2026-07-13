package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
	"time"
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
	env.Set("abs", &Builtin{Name: "abs", Fn: func(args ...Object) Object {
		if len(args) != 1 {
			return &Error{Message: "abs takes 1 arg"}
		}
		if n, ok := args[0].(*Number); ok {
			return &Number{Value: math.Abs(n.Value)}
		}
		return &Error{Message: "abs only works on numbers"}
	}})
	env.Set("min", &Builtin{Name: "min", Fn: func(args ...Object) Object {
		if len(args) == 0 {
			return &Error{Message: "min needs at least 1 arg"}
		}
		best, ok := args[0].(*Number)
		if !ok {
			return &Error{Message: "min only works on numbers"}
		}
		for _, a := range args[1:] {
			n, ok := a.(*Number)
			if !ok {
				return &Error{Message: "min only works on numbers"}
			}
			if n.Value < best.Value {
				best = n
			}
		}
		return &Number{Value: best.Value}
	}})
	env.Set("max", &Builtin{Name: "max", Fn: func(args ...Object) Object {
		if len(args) == 0 {
			return &Error{Message: "max needs at least 1 arg"}
		}
		best, ok := args[0].(*Number)
		if !ok {
			return &Error{Message: "max only works on numbers"}
		}
		for _, a := range args[1:] {
			n, ok := a.(*Number)
			if !ok {
				return &Error{Message: "max only works on numbers"}
			}
			if n.Value > best.Value {
				best = n
			}
		}
		return &Number{Value: best.Value}
	}})
	env.Set("len", &Builtin{Name: "len", Fn: func(args ...Object) Object {
		if len(args) != 1 {
			return &Error{Message: "len takes 1 arg"}
		}
		if s, ok := args[0].(*Str); ok {
			return &Number{Value: float64(len([]rune(s.Value)))}
		}
		return &Error{Message: "len works on strings, got " + string(args[0].Type())}
	}})
	env.Set("clock", &Builtin{Name: "clock", Fn: func(args ...Object) Object {
		return &Number{Value: float64(nowMillis()) / 1000.0}
	}})
	env.Set("input", &Builtin{Name: "input", Fn: func(args ...Object) Object {
		if len(args) > 0 {
			fmt.Print(args[0].Inspect())
		}
		sc := bufioNewReader()
		line, _ := sc()
		return &Str{Value: line}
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

func nowMillis() int64 {
	return time.Now().UnixMilli()
}

func bufioNewReader() func() (string, error) {
	r := bufio.NewReader(os.Stdin)
	return func() (string, error) {
		s, err := r.ReadString('\n')
		return strings.TrimRight(s, "\r\n"), err
	}
}
