package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"math/rand/v2"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Swapped out by tests. The repl reads its lines from the same stdin, so
// input() and the prompt never steal each other's buffered text.
var (
	stdin             = bufio.NewReader(os.Stdin)
	stdout  io.Writer = os.Stdout
	cliArgs []string
)

// defaultEnv is an empty global scope on top of the builtins.
func defaultEnv() *Env {
	env := NewEnv()
	for name, fn := range builtins {
		env.Set(name, &Builtin{Name: name, Fn: fn})
	}
	env.frozen = true
	return NewEnclosed(env)
}

func errorf(format string, args ...any) *Error {
	return &Error{Message: fmt.Sprintf(format, args...)}
}

// takes checks the argument count, reporting it like "len takes 1 arg".
func takes(name string, n int, args []Object) *Error {
	if len(args) == n {
		return nil
	}
	plural := "s"
	if n == 1 {
		plural = ""
	}
	return errorf("%s takes %d arg%s", name, n, plural)
}

// oneNumber unpacks the argument of a number -> number builtin.
func oneNumber(name string, args []Object) (float64, *Error) {
	if err := takes(name, 1, args); err != nil {
		return 0, err
	}
	n, ok := args[0].(*Number)
	if !ok {
		return 0, errorf("%s only works on numbers", name)
	}
	return n.Value, nil
}

// pick folds numbers with better, for min and max.
func pick(name string, args []Object, better func(a, b float64) bool) Object {
	if len(args) == 0 {
		return errorf("%s needs at least 1 arg", name)
	}
	best := 0.0
	for i, a := range args {
		n, ok := a.(*Number)
		if !ok {
			return errorf("%s only works on numbers", name)
		}
		if i == 0 || better(n.Value, best) {
			best = n.Value
		}
	}
	return &Number{Value: best}
}

var builtins = map[string]func(args ...Object) Object{
	"print": func(args ...Object) Object {
		parts := make([]string, len(args))
		for i, a := range args {
			parts[i] = a.Inspect()
		}
		fmt.Fprintln(stdout, strings.Join(parts, " "))
		return NIL_OBJ_V
	},
	"input": func(args ...Object) Object {
		if len(args) > 0 {
			fmt.Fprint(stdout, args[0].Inspect())
		}
		line, err := stdin.ReadString('\n')
		if err != nil && line == "" {
			return NIL_OBJ_V // end of input
		}
		return &Str{Value: strings.TrimRight(line, "\r\n")}
	},
	"type": func(args ...Object) Object {
		if err := takes("type", 1, args); err != nil {
			return err
		}
		return &Str{Value: string(args[0].Type())}
	},
	"str": func(args ...Object) Object {
		if err := takes("str", 1, args); err != nil {
			return err
		}
		return &Str{Value: args[0].Inspect()}
	},
	"num": func(args ...Object) Object {
		if err := takes("num", 1, args); err != nil {
			return err
		}
		switch v := args[0].(type) {
		case *Number:
			return v
		case *Str:
			f, ok := parseNum(v.Value)
			if !ok {
				return errorf("cannot convert to number: %s", v.Value)
			}
			return &Number{Value: f}
		case *Bool:
			if v.Value {
				return &Number{Value: 1}
			}
			return &Number{Value: 0}
		}
		return errorf("cannot convert to number")
	},
	"abs": func(args ...Object) Object {
		n, err := oneNumber("abs", args)
		if err != nil {
			return err
		}
		return &Number{Value: math.Abs(n)}
	},
	"floor": func(args ...Object) Object {
		n, err := oneNumber("floor", args)
		if err != nil {
			return err
		}
		return &Number{Value: math.Floor(n)}
	},
	"sqrt": func(args ...Object) Object {
		n, err := oneNumber("sqrt", args)
		if err != nil {
			return err
		}
		return &Number{Value: math.Sqrt(n)}
	},
	"min": func(args ...Object) Object {
		return pick("min", args, func(a, b float64) bool { return a < b })
	},
	"max": func(args ...Object) Object {
		return pick("max", args, func(a, b float64) bool { return a > b })
	},
	"rand": func(args ...Object) Object {
		if err := takes("rand", 0, args); err != nil {
			return err
		}
		return &Number{Value: rand.Float64()}
	},
	"len": func(args ...Object) Object {
		if err := takes("len", 1, args); err != nil {
			return err
		}
		switch v := args[0].(type) {
		case *Str:
			return &Number{Value: float64(utf8.RuneCountInString(v.Value))}
		case *Array:
			return &Number{Value: float64(len(v.Items))}
		}
		return errorf("len works on strings and arrays, got %s", args[0].Type())
	},
	// push(a, x) adds x at the end of a and gives a back
	"push": func(args ...Object) Object {
		if err := takes("push", 2, args); err != nil {
			return err
		}
		arr, ok := args[0].(*Array)
		if !ok {
			return errorf("push works on arrays, got %s", args[0].Type())
		}
		arr.Items = append(arr.Items, args[1])
		return arr
	},
	// pop(a) removes the last item of a and gives it back, nil when empty
	"pop": func(args ...Object) Object {
		if err := takes("pop", 1, args); err != nil {
			return err
		}
		arr, ok := args[0].(*Array)
		if !ok {
			return errorf("pop works on arrays, got %s", args[0].Type())
		}
		n := len(arr.Items)
		if n == 0 {
			return NIL_OBJ_V
		}
		last := arr.Items[n-1]
		arr.Items = arr.Items[:n-1]
		return last
	},
	// slice(x, from) or slice(x, from, to): part of a string or array, without
	// the item at to. Positions past either end are pulled back in.
	"slice": func(args ...Object) Object {
		if len(args) != 2 && len(args) != 3 {
			return errorf("slice takes 2 or 3 args")
		}
		switch v := args[0].(type) {
		case *Str:
			chars := []rune(v.Value)
			from, to, err := sliceBounds(args[1:], len(chars))
			if err != nil {
				return err
			}
			return &Str{Value: string(chars[from:to])}
		case *Array:
			from, to, err := sliceBounds(args[1:], len(v.Items))
			if err != nil {
				return err
			}
			return &Array{Items: append([]Object{}, v.Items[from:to]...)}
		}
		return errorf("slice works on strings and arrays, got %s", args[0].Type())
	},
	// code("a") is 97, char(97) is "a"
	"code": func(args ...Object) Object {
		if err := takes("code", 1, args); err != nil {
			return err
		}
		s, ok := args[0].(*Str)
		if !ok {
			return errorf("code works on strings, got %s", args[0].Type())
		}
		if s.Value == "" {
			return errorf("code needs a character, got an empty string")
		}
		r, _ := utf8.DecodeRuneInString(s.Value)
		return &Number{Value: float64(r)}
	},
	"char": func(args ...Object) Object {
		n, err := oneNumber("char", args)
		if err != nil {
			return err
		}
		if n != math.Trunc(n) || n < 0 || n > utf8.MaxRune || !utf8.ValidRune(rune(n)) {
			return errorf("char: %s is not a character code", formatNum(n))
		}
		return &Str{Value: string(rune(n))}
	},
	"clock": func(args ...Object) Object {
		return &Number{Value: float64(time.Now().UnixMilli()) / 1000.0}
	},
	"sleep": func(args ...Object) Object {
		n, err := oneNumber("sleep", args)
		if err != nil {
			return err
		}
		if n > 0 {
			time.Sleep(time.Duration(n * float64(time.Second)))
		}
		return NIL_OBJ_V
	},
	// args() is the list of words after the script name
	"args": func(args ...Object) Object {
		if err := takes("args", 0, args); err != nil {
			return err
		}
		arr := &Array{}
		for _, a := range cliArgs {
			arr.Items = append(arr.Items, &Str{Value: a})
		}
		return arr
	},
	// read(path) gives the whole file as a string, nil if it can't be read
	"read": func(args ...Object) Object {
		if err := takes("read", 1, args); err != nil {
			return err
		}
		path, ok := args[0].(*Str)
		if !ok {
			return errorf("read needs a file name, got %s", args[0].Type())
		}
		data, err := os.ReadFile(path.Value)
		if err != nil {
			return NIL_OBJ_V
		}
		return &Str{Value: string(data)}
	},
	// write(path, x) replaces the file with str(x), and says if it worked
	"write": func(args ...Object) Object {
		if err := takes("write", 2, args); err != nil {
			return err
		}
		path, ok := args[0].(*Str)
		if !ok {
			return errorf("write needs a file name, got %s", args[0].Type())
		}
		return boolObj(os.WriteFile(path.Value, []byte(args[1].Inspect()), 0644) == nil)
	},
	"exit": func(args ...Object) Object {
		if len(args) == 0 {
			os.Exit(0)
		}
		n, err := oneNumber("exit", args)
		if err != nil {
			return err
		}
		os.Exit(int(n) & 255)
		return nil
	},
}

// sliceBounds reads from and the optional to, clamped to 0..length.
func sliceBounds(args []Object, length int) (int, int, *Error) {
	bounds := [2]int{0, length}
	for i, a := range args {
		n, ok := a.(*Number)
		if !ok {
			return 0, 0, errorf("slice positions must be numbers, got %s", a.Type())
		}
		if n.Value != math.Trunc(n.Value) {
			return 0, 0, errorf("slice positions must be whole numbers, got %s", n.Inspect())
		}
		bounds[i] = int(min(max(n.Value, 0), float64(length)))
	}
	return min(bounds[0], bounds[1]), bounds[1], nil
}

// parseNum accepts plain decimal numbers with an optional exponent, plus what
// str() prints for infinity and nan.
func parseNum(s string) (float64, bool) {
	s = strings.TrimSpace(s)
	switch s {
	case "+Inf", "-Inf", "NaN":
	default:
		if s == "" || strings.Trim(s, "0123456789+-.eE") != "" {
			return 0, false
		}
	}
	f, err := strconv.ParseFloat(s, 64)
	return f, err == nil
}
