package main

import "strconv"

const (
	_ int = iota
	LOWEST
	EQUALS
	LESSGREATER
	SUM
	PRODUCT
	PREFIX
)

var precedences = map[TokenType]int{
	EQ:       EQUALS,
	NOT_EQ:   EQUALS,
	LT:       LESSGREATER,
	GT:       LESSGREATER,
	LTE:      LESSGREATER,
	GTE:      LESSGREATER,
	PLUS:     SUM,
	MINUS:    SUM,
	SLASH:    PRODUCT,
	ASTERISK: PRODUCT,
	PERCENT:  PRODUCT,
}

type Parser struct {
	l      *Lexer
	cur    Token
	peek   Token
	errors []string
}

func NewParser(l *Lexer) *Parser {
	p := &Parser{l: l}
	p.next()
	p.next()
	return p
}

func (p *Parser) next() {
	p.cur = p.peek
	p.peek = p.l.NextToken()
}

func (p *Parser) ParseProgram() *Program {
	prog := &Program{}
	for p.cur.Type != EOF {
		st := p.parseStmt()
		if st != nil {
			prog.Statements = append(prog.Statements, st)
		}
		p.next()
	}
	return prog
}

func (p *Parser) parseStmt() Statement {
	if p.cur.Type == LET {
		return p.parseLet()
	}
	if p.cur.Type == IDENT && p.peek.Type == ASSIGN {
		return p.parseAssign()
	}
	return p.parseExprStmt()
}

func (p *Parser) parseAssign() Statement {
	name := p.cur.Literal
	p.next() // name
	p.next() // =
	expr := p.parseExpr(LOWEST)
	if p.peek.Type == SEMICOLON {
		p.next()
	}
	return &AssignStatement{Name: name, Value: expr}
}

func (p *Parser) parseLet() Statement {
	p.next()
	name := p.cur.Literal
	// expect =
	if p.peek.Type != ASSIGN {
		p.errors = append(p.errors, "expected = after let name")
		return nil
	}
	p.next()
	p.next()
	expr := p.parseExpr(LOWEST)
	for p.peek.Type == SEMICOLON {
		p.next()
	}
	return &LetStatement{Name: name, Value: expr}
}

func (p *Parser) parseExprStmt() Statement {
	expr := p.parseExpr(LOWEST)
	if p.peek.Type == SEMICOLON {
		p.next()
	}
	return &ExprStatement{Expr: expr}
}

func (p *Parser) parseExpr(prec int) Expression {
	var left Expression
	switch p.cur.Type {
	case NUMBER:
		v, _ := strconv.ParseFloat(p.cur.Literal, 64)
		left = &NumberLit{Value: v}
	case IDENT:
		left = &Ident{Name: p.cur.Literal}
	case LPAREN:
		p.next()
		left = p.parseExpr(LOWEST)
		if p.peek.Type != RPAREN {
			p.errors = append(p.errors, "expected )")
			return left
		}
		p.next()
	default:
		return &Ident{Name: p.cur.Literal}
	}
	for p.peek.Type != SEMICOLON && prec < p.peekPrec() {
		if p.peek.Type != PLUS && p.peek.Type != MINUS && p.peek.Type != SLASH && p.peek.Type != ASTERISK && p.peek.Type != PERCENT && p.peek.Type != EQ && p.peek.Type != NOT_EQ && p.peek.Type != LT && p.peek.Type != GT && p.peek.Type != LTE && p.peek.Type != GTE {
			return left
		}
		p.next()
		op := p.cur.Literal
		curPrec := p.curPrec()
		p.next()
		right := p.parseExpr(curPrec)
		left = &InfixExpr{Left: left, Op: op, Right: right}
	}
	return left
}

func (p *Parser) peekPrec() int {
	if v, ok := precedences[p.peek.Type]; ok {
		return v
	}
	return LOWEST
}

func (p *Parser) curPrec() int {
	if v, ok := precedences[p.cur.Type]; ok {
		return v
	}
	return LOWEST
}

func (p *Parser) Errors() []string { return p.errors }
