package main

import "fmt"

type Node interface {
	String() string
}

type Statement interface {
	Node
	stmtNode()
}

type Expression interface {
	Node
	exprNode()
}

type Program struct {
	Statements []Statement
}

func (p *Program) String() string {
	s := ""
	for _, st := range p.Statements {
		s += st.String() + ";"
	}
	return s
}

type LetStatement struct {
	Name  string
	Value Expression
}

func (l *LetStatement) stmtNode()      {}
func (l *LetStatement) String() string { return "let " + l.Name + " = " + l.Value.String() }

type AssignStatement struct {
	Name  string
	Value Expression
}

func (a *AssignStatement) stmtNode()      {}
func (a *AssignStatement) String() string { return a.Name + " = " + a.Value.String() }

type ExprStatement struct {
	Expr Expression
}

func (e *ExprStatement) stmtNode()      {}
func (e *ExprStatement) String() string { return e.Expr.String() }

type Ident struct {
	Name string
}

func (i *Ident) exprNode()      {}
func (i *Ident) String() string { return i.Name }

type NumberLit struct {
	Value float64
}

func (n *NumberLit) exprNode()      {}
func (n *NumberLit) String() string { return fmt.Sprintf("%v", n.Value) }

type InfixExpr struct {
	Left  Expression
	Op    string
	Right Expression
}

func (i *InfixExpr) exprNode()      {}
func (i *InfixExpr) String() string { return "(" + i.Left.String() + i.Op + i.Right.String() + ")" }
