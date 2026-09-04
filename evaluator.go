package main

import (
	"fmt"
	"math"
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
			if res != nil && (res.Type() == "BREAK" || res.Type() == "CONTINUE") {
				return &Error{Message: "break/continue outside loop"}
			}
		}
		return res
	case *LetStatement:
		v := Eval(n.Value, env)
		if isError(v) {
			return v
		}
		env.Set(n.Name, v)
		return v
	case *AssignStatement:
		v := Eval(n.Value, env)
		if isError(v) {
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
		if isError(cond) {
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
		return &BreakObj{}
	case *ContinueStmt:
		return &ContinueObj{}
	case *ReturnStmt:
		v := Eval(n.Value, env)
		if isError(v) {
			return v
		}
		return &ReturnValue{Value: v}
	case *CallExpr:
		fn := Eval(n.Fn, env)
		if isError(fn) {
			return fn
		}
		args := []Object{}
		for _, a := range n.Args {
			ev := Eval(a, env)
			if isError(ev) {
				return ev
			}
			args = append(args, ev)
		}
		return applyFn(fn, args)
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
		return &Error{Message: "undefined variable: " + n.Name + " (did you forget let?)"}
	case *PrefixExpr:
		right := Eval(n.Right, env)
		if isError(right) {
			return right
		}
		return evalPrefix(n.Op, right)
	case *InfixExpr:
		if n.Op == "&&" {
			left := Eval(n.Left, env)
			if isError(left) {
				return left
			}
			if !isTruthy(left) {
				return FALSE_OBJ
			}
			right := Eval(n.Right, env)
			if isError(right) {
				return right
			}
			return boolObj(isTruthy(right))
		}
		if n.Op == "||" {
			left := Eval(n.Left, env)
			if isError(left) {
				return left
			}
			if isTruthy(left) {
				return TRUE_OBJ
			}
			right := Eval(n.Right, env)
			if isError(right) {
				return right
			}
			return boolObj(isTruthy(right))
		}
		left := Eval(n.Left, env)
		if isError(left) {
			return left
		}
		right := Eval(n.Right, env)
		if isError(right) {
			return right
		}
		return evalInfix(n.Op, left, right)
	}
	return NIL_OBJ_V
}

func evalBlock(b *BlockStmt, env *Env) Object {
	var res Object = NIL_OBJ_V
	for _, s := range b.Statements {
		res = Eval(s, env)
		if res != nil && (res.Type() == ERROR_OBJ || res.Type() == "RETURN" || res.Type() == "BREAK" || res.Type() == "CONTINUE") {
			return res
		}
	}
	return res
}

func evalWhile(w *WhileStmt, env *Env) Object {
	var res Object = NIL_OBJ_V
	last := res
	guard := 0
	for {
		cond := Eval(w.Cond, env)
		if isError(cond) {
			return cond
		}
		if !isTruthy(cond) {
			break
		}
		res = Eval(w.Body, env)
		if e, ok := res.(*Error); ok {
			return e
		}
		if _, ok := res.(*BreakObj); ok {
			break
		}
		if _, ok := res.(*ContinueObj); ok {
			continue
		}
		if rv, ok := res.(*ReturnValue); ok {
			return rv
		}
		last = res
		guard++
		if guard > 1000000 {
			return &Error{Message: "loop budget exceeded (infinite loop?)"}
		}
	}
	return last
}

var callDepth = 0

func applyFn(fn Object, args []Object) Object {
	if b, ok := fn.(*Builtin); ok {
		return b.Fn(args...)
	}
	if f, ok := fn.(*Function); ok {
		callDepth++
		if callDepth > 1000 {
			callDepth--
			return &Error{Message: "stack overflow (recursion too deep?)"}
		}
		if len(args) != len(f.Params) {
			callDepth--
			return &Error{Message: fmt.Sprintf("wrong number of args: want %d got %d", len(f.Params), len(args))}
		}
		callEnv := NewEnclosed(f.Env)
		for i, par := range f.Params {
			if i < len(args) {
				callEnv.Set(par, args[i])
			} else {
				callEnv.Set(par, NIL_OBJ_V)
			}
		}
		res := Eval(f.Body, callEnv)
		callDepth--
		if rv, ok := res.(*ReturnValue); ok {
			return rv.Value
		}
		if res != nil && (res.Type() == "BREAK" || res.Type() == "CONTINUE") {
			return &Error{Message: "break/continue outside loop"}
		}
		return res
	}
	return &Error{Message: "not a function: got " + string(fn.Type())}
}

func isError(o Object) bool {
	if o == nil {
		return false
	}
	_, ok := o.(*Error)
	return ok
}

func evalPrefix(op string, right Object) Object {
	switch op {
	case "!":
		return evalBang(right)
	case "-":
		if n, ok := right.(*Number); ok {
			return &Number{Value: -n.Value}
		}
		return &Error{Message: "minus on non-number"}
	}
	return &Error{Message: "unknown prefix: " + op}
}

func evalBang(o Object) Object {
	switch v := o.(type) {
	case *Bool:
		if v.Value {
			return FALSE_OBJ
		}
		return TRUE_OBJ
	case *Nil:
		return TRUE_OBJ
	case *Number:
		if v.Value == 0 {
			return TRUE_OBJ
		}
		return FALSE_OBJ
	default:
		return FALSE_OBJ
	}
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
