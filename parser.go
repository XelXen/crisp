package main

import "strconv"

func itoa(i int) string { return strconv.Itoa(i) }

const (
	_ int = iota
	LOWEST
	OR_PREC
	AND_PREC
	EQUALS
	LESSGREATER
	SUM
	PRODUCT
	PREFIX
	CALL
)

var precedences = map[TokenType]int{
	LPAREN:   CALL,
	OR:       OR_PREC,
	AND:      AND_PREC,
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
		if p.cur.Type == SEMICOLON {
			p.next()
			continue
		}
		st := p.parseStmt()
		if st != nil {
			prog.Statements = append(prog.Statements, st)
		}
		p.next()
	}
	return prog
}

func (p *Parser) parseReturn() Statement {
	p.next() // return
	expr := p.parseExpr(LOWEST)
	if p.peek.Type == SEMICOLON {
		p.next()
	}
	return &ReturnStmt{Value: expr}
}

func (p *Parser) parseStmt() Statement {
	if p.cur.Type == BREAK {
		if p.peek.Type == SEMICOLON {
			p.next()
		}
		return &BreakStmt{}
	}
	if p.cur.Type == CONTINUE {
		if p.peek.Type == SEMICOLON {
			p.next()
		}
		return &ContinueStmt{}
	}
	if p.cur.Type == RETURN {
		return p.parseReturn()
	}
	if p.cur.Type == WHILE {
		return p.parseWhile()
	}
	if p.cur.Type == IF {
		e := p.parseIf()
		if ex, ok := e.(Statement); ok {
			return ex
		}
		return &ExprStatement{Expr: e}
	}
	if p.cur.Type == FUNCTION && p.peek.Type == IDENT {
		// named fn statement
		p.next() // fn
		name := p.cur.Literal
		p.next() // name -> should be (
		fn := p.parseFnTail()
		return &LetStatement{Name: name, Value: fn}
	}
	if p.cur.Type == LET {
		return p.parseLet()
	}
	if p.cur.Type == IDENT && p.peek.Type == ASSIGN {
		return p.parseAssign()
	}
	return p.parseExprStmt()
}

func (p *Parser) parseLet() Statement {
	p.next()
	name := p.cur.Literal
	if p.peek.Type == SEMICOLON || p.peek.Type == RBRACE || p.peek.Type == EOF {
		return &LetStatement{Name: name, Value: &NilLit{}}
	}
	if p.peek.Type != ASSIGN {
		p.errors = append(p.errors, "line "+itoa(p.cur.Line)+": expected = after let name")
		return nil
	}
	p.next()
	p.next()
	expr := p.parseExpr(LOWEST)
	if p.peek.Type == SEMICOLON {
		p.next()
	}
	return &LetStatement{Name: name, Value: expr}
}

func (p *Parser) parseAssign() Statement {
	name := p.cur.Literal
	p.next()
	p.next()
	expr := p.parseExpr(LOWEST)
	if p.peek.Type == SEMICOLON {
		p.next()
	}
	return &AssignStatement{Name: name, Value: expr}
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
	case STRING:
		left = &StringLit{Value: p.cur.Literal}
	case TRUE:
		left = &BoolLit{Value: true}
	case FALSE:
		left = &BoolLit{Value: false}
	case NIL:
		left = &NilLit{}
	case IDENT:
		left = &Ident{Name: p.cur.Literal}
	case FUNCTION:
		return p.parseFn()
	case BANG, MINUS:
		op := p.cur.Literal
		p.next()
		right := p.parseExpr(PREFIX)
		left = &PrefixExpr{Op: op, Right: right}
	case IF:
		return p.parseIf()
	case LBRACE:
		return p.parseBlockAsExpr()
	case LPAREN:
		p.next()
		left = p.parseExpr(LOWEST)
		if p.peek.Type != RPAREN {
			p.errors = append(p.errors, "line "+itoa(p.cur.Line)+": expected )")
			return left
		}
		p.next()
	default:
		p.errors = append(p.errors, "line "+itoa(p.cur.Line)+": no prefix for "+string(p.cur.Type))
		return &NilLit{}
	}
	for p.peek.Type != SEMICOLON && prec < p.peekPrec() {
		if p.peek.Type == LPAREN {
			p.next()
			left = p.parseCall(left)
			continue
		}
		switch p.peek.Type {
		case PLUS, MINUS, SLASH, ASTERISK, PERCENT, EQ, NOT_EQ, LT, GT, LTE, GTE, AND, OR:
			p.next()
			op := p.cur.Literal
			curPrec := p.curPrec()
			p.next()
			right := p.parseExpr(curPrec)
			left = &InfixExpr{Left: left, Op: op, Right: right}
		default:
			return left
		}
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

func (p *Parser) parseBlock() *BlockStmt {
	b := &BlockStmt{}
	p.next() // {
	for p.cur.Type != RBRACE && p.cur.Type != EOF {
		if p.cur.Type == SEMICOLON {
			p.next()
			continue
		}
		st := p.parseStmt()
		if st != nil {
			b.Statements = append(b.Statements, st)
		}
		p.next()
	}
	return b
}

func (p *Parser) parseBlockAsExpr() Expression {
	return p.parseBlock()
}

func (p *Parser) parseIf() Expression {
	p.next() // if
	// optional parens
	if p.cur.Type == LPAREN {
		p.next()
		cond := p.parseExpr(LOWEST)
		if p.peek.Type == RPAREN {
			p.next()
		}
		p.next() // move to {
		conseq := p.parseBlock()
		var altern *BlockStmt
		if p.peek.Type == ELSE {
			p.next()
			p.next()
			if p.cur.Type == IF {
				e := p.parseIf()
				if st, ok := e.(Statement); ok {
					altern = &BlockStmt{Statements: []Statement{st}}
				}
			} else {
				altern = p.parseBlockAt()
			}
		}
		_ = cond
		return &IfExpr{Cond: cond, Conseq: conseq, Altern: altern}
	}
	cond := p.parseExpr(LOWEST)
	// advance to {
	for p.peek.Type != LBRACE && p.peek.Type != EOF {
		p.next()
	}
	p.next()
	conseq := p.parseBlock()
	var altern *BlockStmt
	if p.peek.Type == ELSE {
		p.next()
		p.next()
		if p.cur.Type == IF {
			e := p.parseIf()
			if st, ok := e.(Statement); ok {
				altern = &BlockStmt{Statements: []Statement{st}}
			}
		} else {
			altern = p.parseBlockAt()
		}
	}
	return &IfExpr{Cond: cond, Conseq: conseq, Altern: altern}
}

func (p *Parser) parseWhile() Statement {
	p.next() // while
	var cond Expression
	if p.cur.Type == LPAREN {
		p.next()
		cond = p.parseExpr(LOWEST)
		if p.peek.Type == RPAREN {
			p.next()
		}
		p.next()
	} else {
		cond = p.parseExpr(LOWEST)
		for p.peek.Type != LBRACE && p.peek.Type != EOF {
			p.next()
		}
		p.next()
	}
	body := p.parseBlock()
	return &WhileStmt{Cond: cond, Body: body}
}

func (p *Parser) parseCall(fn Expression) Expression {
	args := []Expression{}
	p.next() // (
	if p.cur.Type == RPAREN {
		return &CallExpr{Fn: fn, Args: args}
	}
	expr := p.parseExpr(LOWEST)
	if expr != nil {
		args = append(args, expr)
	}
	for p.peek.Type == COMMA {
		p.next()
		p.next()
		expr = p.parseExpr(LOWEST)
		args = append(args, expr)
	}
	if p.peek.Type != RPAREN {
		p.errors = append(p.errors, "line "+itoa(p.cur.Line)+": expected ) in call")
		return &CallExpr{Fn: fn, Args: args}
	}
	p.next()
	return &CallExpr{Fn: fn, Args: args}
}

func (p *Parser) parseFn() Expression {
	p.next() // fn
	return p.parseFnTail()
}

func (p *Parser) parseFnTail() Expression {
	// cur should be (
	if p.cur.Type != LPAREN {
		p.errors = append(p.errors, "line "+itoa(p.cur.Line)+": expected ( after fn")
		return &NilLit{}
	}
	params := []string{}
	p.next()
	if p.cur.Type == RPAREN {
		// no params
	} else {
		if p.cur.Type != IDENT {
			p.errors = append(p.errors, "line "+itoa(p.cur.Line)+": expected param name")
			return &NilLit{}
		}
		params = append(params, p.cur.Literal)
		for p.peek.Type == COMMA {
			p.next()
			p.next()
			params = append(params, p.cur.Literal)
		}
		if p.peek.Type != RPAREN {
			p.errors = append(p.errors, "line "+itoa(p.cur.Line)+": expected ) after params")
			return &NilLit{}
		}
		p.next()
	}
	if p.peek.Type != LBRACE {
		p.errors = append(p.errors, "line "+itoa(p.cur.Line)+": expected { for fn body")
		return &NilLit{}
	}
	p.next() // )
	p.next() // {
	// parseBlock expects cur == { ; step back trick: we already moved past, so build manually
	b := &BlockStmt{}
	for p.cur.Type != RBRACE && p.cur.Type != EOF {
		st := p.parseStmt()
		if st != nil {
			b.Statements = append(b.Statements, st)
		}
		p.next()
	}
	return &FnLit{Params: params, Body: b}
}

// parseBlockAt parses a block when cur is already at '{'.
func (p *Parser) parseBlockAt() *BlockStmt {
	if p.cur.Type != LBRACE {
		p.errors = append(p.errors, "line "+itoa(p.cur.Line)+": expected {")
		return &BlockStmt{}
	}
	return p.parseBlock()
}
