package main

func Eval(node Node, env map[string]float64) float64 {
	switch n := node.(type) {
	case *Program:
		var v float64
		for _, s := range n.Statements {
			v = Eval(s, env)
		}
		return v
	case *LetStatement:
		v := Eval(n.Value, env)
		env[n.Name] = v
		return v
	case *AssignStatement:
		v := Eval(n.Value, env)
		env[n.Name] = v
		return v
	case *ExprStatement:
		return Eval(n.Expr, env)
	case *NumberLit:
		return n.Value
	case *Ident:
		return env[n.Name]
	case *InfixExpr:
		l := Eval(n.Left, env)
		r := Eval(n.Right, env)
		switch n.Op {
		case "+":
			return l + r
		case "-":
			return l - r
		case "*":
			return l * r
		case "/":
			return l / r
		}
	}
	return 0
}
