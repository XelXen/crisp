package main

import "strconv"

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
	return p.parseExprStmt()
}

func (p *Parser) parseLet() Statement {
	p.next() // let
	name := p.cur.Literal
	p.next() // name
	p.next() // =
	expr := p.parseExpr()
	for p.cur.Type != SEMICOLON && p.cur.Type != EOF {
		p.next()
	}
	return &LetStatement{Name: name, Value: expr}
}

// BUG: parses strictly left-to-right, so 2 + 3 * 4 becomes ((2+3)*4)
func (p *Parser) parseExpr() Expression {
	left := p.parsePrimary()
	for p.peek.Type == PLUS || p.peek.Type == MINUS || p.peek.Type == ASTERISK || p.peek.Type == SLASH {
		p.next()
		op := p.cur.Literal
		p.next()
		right := p.parsePrimary()
		left = &InfixExpr{Left: left, Op: op, Right: right}
	}
	return left
}

func (p *Parser) parsePrimary() Expression {
	switch p.cur.Type {
	case NUMBER:
		v, _ := strconv.ParseFloat(p.cur.Literal, 64)
		return &NumberLit{Value: v}
	case IDENT:
		return &Ident{Name: p.cur.Literal}
	default:
		return &Ident{Name: p.cur.Literal}
	}
}

func (p *Parser) Errors() []string { return p.errors }
