package main

func Eval(node Node, env map[string]Object) Object {
	switch n := node.(type) {
	case *Program:
		var res Object = NIL_OBJ_V
		for _, s := range n.Statements {
			res = Eval(s, env)
			if e, ok := res.(*Error); ok {
				return e
			}
		}
		return res
	case *LetStatement:
		v := Eval(n.Value, env)
		if isError(v) {
			return v
		}
		env[n.Name] = v
		return v
	case *AssignStatement:
		v := Eval(n.Value, env)
		if isError(v) {
			return v
		}
		env[n.Name] = v
		return v
	case *ExprStatement:
		return Eval(n.Expr, env)
	case *BlockStmt:
		var res Object = NIL_OBJ_V
		for _, s := range n.Statements {
			res = Eval(s, env)
			if res != nil && (res.Type() == ERROR_OBJ || res.Type() == "RETURN") {
				return res
			}
		}
		return res
	case *WhileStmt:
		var res Object = NIL_OBJ_V
		guard := 0
		for {
			cond := Eval(n.Cond, env)
			if isError(cond) {
				return cond
			}
			if !isTruthy(cond) {
				break
			}
			res = Eval(n.Body, env)
			if e, ok := res.(*Error); ok {
				return e
			}
			if rv, ok := res.(*ReturnValue); ok {
				return rv
			}
			guard++
			if guard > 100000 {
				return &Error{Message: "loop budget exceeded"}
			}
		}
		return res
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
		if v, ok := env[n.Name]; ok {
			return v
		}
		return &Error{Message: "undefined variable: " + n.Name}
	case *FnLit:
		return &Function{Params: n.Params, Body: n.Body, Env: env}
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
		return applyBuiltin(fn, args)
	case *PrefixExpr:
		right := Eval(n.Right, env)
		if isError(right) {
			return right
		}
		return evalPrefix(n.Op, right)
	case *InfixExpr:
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
			}
			return &Error{Message: "bad string op: " + op}
		}
	}
	switch op {
	case "==":
		return boolObj(left.Inspect() == right.Inspect() && left.Type() == right.Type())
	case "!=":
		return boolObj(! (left.Inspect() == right.Inspect() && left.Type() == right.Type()))
	}
	if left.Type() != right.Type() {
		return &Error{Message: "type mismatch: " + string(left.Type()) + " " + op + " " + string(right.Type())}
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
		return &Number{Value: l / r}
	case "%":
		// BUG: modulo on floats via int cast, wrong for negatives (will fix later)
		return &Number{Value: float64(int(l) % int(r))}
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

func applyBuiltin(fn Object, args []Object) Object {
	if b, ok := fn.(*Builtin); ok {
		return b.Fn(args...)
	}
	if f, ok := fn.(*Function); ok {
		if len(args) != len(f.Params) {
			// BUG: no arity check yet, just pad/truncate (will crash later, fix soon)
		}
		newEnv := map[string]Object{}
		for k, v := range f.Env {
			newEnv[k] = v
		}
		for i, par := range f.Params {
			if i < len(args) {
				newEnv[par] = args[i]
			} else {
				newEnv[par] = NIL_OBJ_V
			}
		}
		res := Eval(f.Body, newEnv)
		if rv, ok := res.(*ReturnValue); ok {
			return rv.Value
		}
		return res
	}
	return &Error{Message: "not a function"}
}
