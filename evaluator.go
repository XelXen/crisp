package main

import (
	"fmt"
	"math"
	"strconv"
	"sync/atomic"
)

func Eval(node Node, env *Env) Object {
	switch n := node.(type) {
	case *Program:
		var res Object = NIL_OBJ_V
		for _, s := range n.Statements {
			res = Eval(s, env)
			if e, ok := res.(*Error); ok {
				return e
			}
			if rv, ok := res.(*ReturnValue); ok {
				return rv.Value
			}
			if stops(res) {
				return strayLoopJump(res)
			}
		}
		return res
	case *LetStatement:
		v := Eval(n.Value, env)
		if stops(v) {
			return v
		}
		env.Set(n.Name, v)
		return v
	case *AssignStatement:
		v := Eval(n.Value, env)
		if stops(v) {
			return v
		}
		env.Assign(n.Name, v)
		return v
	case *ExprStatement:
		return Eval(n.Expr, env)
	case *BlockStmt:
		return evalBlock(n, env)
	case *IfExpr:
		cond := Eval(n.Cond, env)
		if stops(cond) {
			return cond
		}
		if isTruthy(cond) {
			return Eval(n.Conseq, env)
		} else if n.Altern != nil {
			return Eval(n.Altern, env)
		}
		return NIL_OBJ_V
	case *WhileStmt:
		return evalWhile(n, env)
	case *FnLit:
		return &Function{Params: n.Params, Body: n.Body, Env: env}
	case *BreakStmt:
		return &BreakObj{Line: n.Line}
	case *ContinueStmt:
		return &ContinueObj{Line: n.Line}
	case *ReturnStmt:
		v := Eval(n.Value, env)
		if stops(v) {
			return v
		}
		return &ReturnValue{Value: v}
	case *CallExpr:
		fn := Eval(n.Fn, env)
		if stops(fn) {
			return fn
		}
		args := []Object{}
		for _, a := range n.Args {
			ev := Eval(a, env)
			if stops(ev) {
				return ev
			}
			args = append(args, ev)
		}
		return at(n.Line, applyFn(fn, args))
	case *ArrayLit:
		arr := &Array{Items: make([]Object, 0, len(n.Items))}
		for _, it := range n.Items {
			v := Eval(it, env)
			if stops(v) {
				return v
			}
			arr.Items = append(arr.Items, v)
		}
		return arr
	case *IndexExpr:
		left := Eval(n.Left, env)
		if stops(left) {
			return left
		}
		index := Eval(n.Index, env)
		if stops(index) {
			return index
		}
		return at(n.Line, evalIndex(left, index))
	case *IndexAssign:
		left := Eval(n.Target.Left, env)
		if stops(left) {
			return left
		}
		index := Eval(n.Target.Index, env)
		if stops(index) {
			return index
		}
		v := Eval(n.Value, env)
		if stops(v) {
			return v
		}
		return at(n.Target.Line, setIndex(left, index, v))
	case *NumberLit:
		return &Number{Value: n.Value}
	case *StringLit:
		return &Str{Value: n.Value}
	case *BoolLit:
		if n.Value {
			return TRUE_OBJ
		}
		return FALSE_OBJ
	case *NilLit:
		return NIL_OBJ_V
	case *Ident:
		if v, ok := env.Get(n.Name); ok {
			return v
		}
		return &Error{Message: "undefined variable: " + n.Name + " (did you forget let?)", Line: n.Line}
	case *PrefixExpr:
		right := Eval(n.Right, env)
		if stops(right) {
			return right
		}
		return at(n.Line, evalPrefix(n.Op, right))
	case *InfixExpr:
		if n.Op == "&&" {
			left := Eval(n.Left, env)
			if stops(left) {
				return left
			}
			if !isTruthy(left) {
				return FALSE_OBJ
			}
			right := Eval(n.Right, env)
			if stops(right) {
				return right
			}
			return boolObj(isTruthy(right))
		}
		if n.Op == "||" {
			left := Eval(n.Left, env)
			if stops(left) {
				return left
			}
			if isTruthy(left) {
				return TRUE_OBJ
			}
			right := Eval(n.Right, env)
			if stops(right) {
				return right
			}
			return boolObj(isTruthy(right))
		}
		left := Eval(n.Left, env)
		if stops(left) {
			return left
		}
		right := Eval(n.Right, env)
		if stops(right) {
			return right
		}
		return at(n.Line, evalInfix(n.Op, left, right))
	}
	return NIL_OBJ_V
}

func evalBlock(b *BlockStmt, env *Env) Object {
	var res Object = NIL_OBJ_V
	for _, s := range b.Statements {
		res = Eval(s, env)
		if stops(res) {
			return res
		}
	}
	return res
}

// evalWhile yields the value of the last body run that went to the end.
func evalWhile(w *WhileStmt, env *Env) Object {
	var last Object = NIL_OBJ_V
	for {
		if interrupted.Load() {
			return &Error{Message: "interrupted"}
		}
		cond := Eval(w.Cond, env)
		if stops(cond) {
			return cond
		}
		if !isTruthy(cond) {
			return last
		}
		res := Eval(w.Body, env)
		switch res.(type) {
		case *BreakObj:
			return last
		case *ContinueObj:
			continue
		case *Error, *ReturnValue:
			return res
		}
		last = res
	}
}

// interrupted is raised by ctrl-c in the repl to stop runaway code.
var interrupted atomic.Bool

const maxCallDepth = 10000

var callDepth = 0

func applyFn(fn Object, args []Object) Object {
	switch f := fn.(type) {
	case *Builtin:
		return f.Fn(args...)
	case *Function:
		if len(args) != len(f.Params) {
			return &Error{Message: fmt.Sprintf("wrong number of args: want %d got %d", len(f.Params), len(args))}
		}
		if callDepth >= maxCallDepth {
			return &Error{Message: "stack overflow (recursion too deep?)"}
		}
		if interrupted.Load() {
			return &Error{Message: "interrupted"}
		}
		env := NewEnclosed(f.Env)
		for i, name := range f.Params {
			env.Set(name, args[i])
		}
		callDepth++
		res := Eval(f.Body, env)
		callDepth--
		if rv, ok := res.(*ReturnValue); ok {
			return rv.Value
		}
		return strayLoopJump(res)
	}
	return &Error{Message: "not a function: got " + string(fn.Type())}
}

// stops reports whether o has to unwind instead of being used as a value:
// an error, or a return/break/continue on its way to the enclosing fn or loop.
func stops(o Object) bool {
	switch o.(type) {
	case *Error, *ReturnValue, *BreakObj, *ContinueObj:
		return true
	}
	return false
}

// at stamps an error with the line it happened on, unless it already has one.
func at(line int, o Object) Object {
	if e, ok := o.(*Error); ok && e.Line == 0 {
		e.Line = line
	}
	return o
}

// strayLoopJump turns a break/continue that found no loop into an error.
func strayLoopJump(o Object) Object {
	switch j := o.(type) {
	case *BreakObj:
		return &Error{Message: "break/continue outside loop", Line: j.Line}
	case *ContinueObj:
		return &Error{Message: "break/continue outside loop", Line: j.Line}
	}
	return o
}

func evalPrefix(op string, right Object) Object {
	switch op {
	case "!":
		return boolObj(!isTruthy(right))
	case "-":
		if n, ok := right.(*Number); ok {
			return &Number{Value: -n.Value}
		}
		return &Error{Message: "minus on non-number"}
	}
	return &Error{Message: "unknown prefix: " + op}
}

// checkIndex turns an index value into an offset below length.
func checkIndex(index Object, length int) (int, *Error) {
	n, ok := index.(*Number)
	if !ok {
		return 0, &Error{Message: "index must be a number, got " + string(index.Type())}
	}
	if n.Value != math.Trunc(n.Value) {
		return 0, &Error{Message: "index must be a whole number, got " + n.Inspect()}
	}
	if !(n.Value >= 0 && n.Value < float64(length)) {
		return 0, &Error{Message: "index " + n.Inspect() + " out of range (length " + strconv.Itoa(length) + ")"}
	}
	return int(n.Value), nil
}

func evalIndex(left, index Object) Object {
	switch v := left.(type) {
	case *Array:
		i, err := checkIndex(index, len(v.Items))
		if err != nil {
			return err
		}
		return v.Items[i]
	case *Str:
		chars := []rune(v.Value)
		i, err := checkIndex(index, len(chars))
		if err != nil {
			return err
		}
		return &Str{Value: string(chars[i])}
	}
	return &Error{Message: "cannot index " + string(left.Type())}
}

func setIndex(left, index, v Object) Object {
	switch l := left.(type) {
	case *Array:
		i, err := checkIndex(index, len(l.Items))
		if err != nil {
			return err
		}
		l.Items[i] = v
		return v
	case *Str:
		return &Error{Message: "strings cannot be changed in place"}
	}
	return &Error{Message: "cannot index " + string(left.Type())}
}

func evalInfix(op string, left, right Object) Object {
	if l, ok := left.(*Number); ok {
		if r, ok := right.(*Number); ok {
			return evalNumInfix(op, l.Value, r.Value)
		}
	}
	if l, ok := left.(*Str); ok {
		if r, ok := right.(*Str); ok {
			switch op {
			case "+":
				return &Str{Value: l.Value + r.Value}
			case "==":
				if l.Value == r.Value {
					return TRUE_OBJ
				}
				return FALSE_OBJ
			case "!=":
				if l.Value != r.Value {
					return TRUE_OBJ
				}
				return FALSE_OBJ
			case "<":
				return boolObj(l.Value < r.Value)
			case ">":
				return boolObj(l.Value > r.Value)
			case "<=":
				return boolObj(l.Value <= r.Value)
			case ">=":
				return boolObj(l.Value >= r.Value)
			}
			return &Error{Message: "bad string op: " + op}
		}
	}
	switch op {
	case "==":
		return boolObj(objEquals(left, right))
	case "!=":
		return boolObj(!objEquals(left, right))
	}
	if left.Type() != right.Type() {
		return &Error{Message: "cannot apply " + op + " to " + string(left.Type()) + " and " + string(right.Type())}
	}
	return &Error{Message: "unknown op: " + op}
}

func evalNumInfix(op string, l, r float64) Object {
	switch op {
	case "+":
		return &Number{Value: l + r}
	case "-":
		return &Number{Value: l - r}
	case "*":
		return &Number{Value: l * r}
	case "/":
		if r == 0 {
			return &Error{Message: "division by zero"}
		}
		return &Number{Value: l / r}
	case "%":
		if r == 0 {
			return &Error{Message: "modulo by zero"}
		}
		return &Number{Value: math.Mod(l, r)}
	case "<":
		return boolObj(l < r)
	case ">":
		return boolObj(l > r)
	case "<=":
		return boolObj(l <= r)
	case ">=":
		return boolObj(l >= r)
	case "==":
		return boolObj(l == r)
	case "!=":
		return boolObj(l != r)
	}
	return &Error{Message: "unknown num op"}
}

func isTruthy(o Object) bool {
	switch v := o.(type) {
	case *Bool:
		return v.Value
	case *Nil:
		return false
	case *Number:
		return v.Value != 0
	case *Str:
		return len(v.Value) > 0
	default:
		return true
	}
}

func boolObj(b bool) Object {
	if b {
		return TRUE_OBJ
	}
	return FALSE_OBJ
}

func objEquals(a, b Object) bool {
	if a.Type() != b.Type() {
		return false
	}
	switch av := a.(type) {
	case *Number:
		return av.Value == b.(*Number).Value
	case *Str:
		return av.Value == b.(*Str).Value
	case *Bool:
		return av.Value == b.(*Bool).Value
	case *Nil:
		return true
	default:
		// functions / builtins: identity only (two fns are never "equal")
		return a == b
	}
}
