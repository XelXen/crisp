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
	Line int
}

func (i *Ident) exprNode()      {}
func (i *Ident) String() string { return i.Name }

type NumberLit struct {
	Value float64
}

func (n *NumberLit) exprNode()      {}
func (n *NumberLit) String() string { return formatNum(n.Value) }

type StringLit struct {
	Value string
}

func (s *StringLit) exprNode()      {}
func (s *StringLit) String() string { return "\"" + s.Value + "\"" }

type BoolLit struct {
	Value bool
}

func (b *BoolLit) exprNode()      {}
func (b *BoolLit) String() string { return fmt.Sprintf("%v", b.Value) }

type NilLit struct{}

func (n *NilLit) exprNode()      {}
func (n *NilLit) String() string { return "nil" }

type BlockStmt struct {
	Statements []Statement
}

func (b *BlockStmt) stmtNode() {}
func (b *BlockStmt) exprNode() {}
func (b *BlockStmt) String() string {
	s := "{"
	for _, st := range b.Statements {
		s += st.String()
	}
	return s + "}"
}

type WhileStmt struct {
	Cond Expression
	Body *BlockStmt
}

func (w2 *WhileStmt) stmtNode()      {}
func (w2 *WhileStmt) String() string { return "while " + w2.Cond.String() + " " + w2.Body.String() }

type IfExpr struct {
	Cond   Expression
	Conseq *BlockStmt
	Altern *BlockStmt
}

func (i *IfExpr) exprNode() {}
func (i *IfExpr) stmtNode() {}
func (i *IfExpr) String() string {
	s := "if " + i.Cond.String() + " " + i.Conseq.String()
	if i.Altern != nil {
		s += " else " + i.Altern.String()
	}
	return s
}

type FnLit struct {
	Name   string // empty for anonymous functions
	Params []string
	Body   *BlockStmt
}

func (f *FnLit) exprNode()      {}
func (f *FnLit) String() string { return "fn(...){...}" }

type BreakStmt struct{ Line int }

func (b *BreakStmt) stmtNode()      {}
func (b *BreakStmt) String() string { return "break" }

type ContinueStmt struct{ Line int }

func (c *ContinueStmt) stmtNode()      {}
func (c *ContinueStmt) String() string { return "continue" }

type ReturnStmt struct {
	Value Expression
}

func (r *ReturnStmt) stmtNode()      {}
func (r *ReturnStmt) String() string { return "return " + r.Value.String() }

type CallExpr struct {
	Fn   Expression
	Args []Expression
	Line int
}

func (c *CallExpr) exprNode() {}
func (c *CallExpr) String() string {
	s := c.Fn.String() + "("
	for i, a := range c.Args {
		if i > 0 {
			s += ", "
		}
		s += a.String()
	}
	return s + ")"
}

type ArrayLit struct {
	Items []Expression
}

func (a *ArrayLit) exprNode() {}
func (a *ArrayLit) String() string {
	s := "["
	for i, it := range a.Items {
		if i > 0 {
			s += ", "
		}
		s += it.String()
	}
	return s + "]"
}

type IndexExpr struct {
	Left  Expression
	Index Expression
	Line  int
}

func (i *IndexExpr) exprNode()      {}
func (i *IndexExpr) String() string { return i.Left.String() + "[" + i.Index.String() + "]" }

// IndexAssign is a[i] = v.
type IndexAssign struct {
	Target *IndexExpr
	Value  Expression
}

func (a *IndexAssign) stmtNode()      {}
func (a *IndexAssign) String() string { return a.Target.String() + " = " + a.Value.String() }

type PrefixExpr struct {
	Op    string
	Right Expression
	Line  int
}

func (p *PrefixExpr) exprNode()      {}
func (p *PrefixExpr) String() string { return "(" + p.Op + p.Right.String() + ")" }

type InfixExpr struct {
	Left  Expression
	Op    string
	Right Expression
	Line  int
}

func (i *InfixExpr) exprNode()      {}
func (i *InfixExpr) String() string { return "(" + i.Left.String() + i.Op + i.Right.String() + ")" }
