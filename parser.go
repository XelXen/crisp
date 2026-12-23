package main

import (
	"fmt"
	"strconv"
)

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
	LBRACKET: CALL,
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

func (p *Parser) Errors() []string { return p.errors }

// next moves one token forward. After an error every token reads as EOF, so
// the parser unwinds on its own and reports the real mistake, not its echoes.
func (p *Parser) next() {
	if len(p.errors) > 0 {
		p.cur = Token{Type: EOF, Line: p.cur.Line}
		p.peek = p.cur
		return
	}
	p.cur = p.peek
	p.peek = p.l.NextToken()
}

func (p *Parser) fail(line int, format string, args ...any) {
	if len(p.errors) > 0 {
		return
	}
	p.errors = append(p.errors, "line "+strconv.Itoa(line)+": "+fmt.Sprintf(format, args...))
	p.next()
}

// expectPeek steps onto the next token if it has type t, else reports it.
func (p *Parser) expectPeek(t TokenType, where string) bool {
	if p.peek.Type != t {
		p.fail(p.peek.Line, "expected %s %s, got %s", describe(Token{Type: t}), where, describe(p.peek))
		return false
	}
	p.next()
	return true
}

// skipSemicolon consumes the optional ; that ends a statement.
func (p *Parser) skipSemicolon() {
	if p.peek.Type == SEMICOLON {
		p.next()
	}
}

func (p *Parser) ParseProgram() *Program {
	prog := &Program{}
	for p.cur.Type != EOF {
		if p.cur.Type == SEMICOLON {
			p.next()
			continue
		}
		if st := p.parseStmt(); st != nil {
			prog.Statements = append(prog.Statements, st)
		}
		p.next()
	}
	return prog
}

// Every parse function starts on the first token of its construct and leaves
// cur on the last one.
func (p *Parser) parseStmt() Statement {
	line := p.cur.Line
	switch p.cur.Type {
	case BREAK:
		p.skipSemicolon()
		return &BreakStmt{Line: line}
	case CONTINUE:
		p.skipSemicolon()
		return &ContinueStmt{Line: line}
	case RETURN:
		return p.parseReturn()
	case WHILE:
		return p.parseWhile()
	case IF:
		return p.parseIf()
	case LET:
		return p.parseLet()
	case FUNCTION:
		if p.peek.Type == IDENT { // named fn statement
			p.next()
			name := p.cur.Literal
			return &LetStatement{Name: name, Value: p.parseFn(name)}
		}
	case IDENT:
		if p.peek.Type == ASSIGN {
			return p.parseAssign()
		}
	}
	expr := p.parseExpr(LOWEST)
	if p.peek.Type == ASSIGN {
		target, ok := expr.(*IndexExpr)
		if !ok {
			p.fail(p.peek.Line, "can only assign to a name or an element like a[i]")
			return nil
		}
		p.next()
		p.next()
		value := p.parseExpr(LOWEST)
		p.skipSemicolon()
		return &IndexAssign{Target: target, Value: value}
	}
	p.skipSemicolon()
	return &ExprStatement{Expr: expr}
}

func (p *Parser) parseReturn() Statement {
	// a bare return gives nil
	if p.peek.Type == SEMICOLON || p.peek.Type == RBRACE || p.peek.Type == EOF {
		p.skipSemicolon()
		return &ReturnStmt{Value: &NilLit{}}
	}
	p.next() // return
	expr := p.parseExpr(LOWEST)
	p.skipSemicolon()
	return &ReturnStmt{Value: expr}
}

func (p *Parser) parseLet() Statement {
	if !p.expectPeek(IDENT, "after let") {
		return nil
	}
	name := p.cur.Literal
	if p.peek.Type == SEMICOLON || p.peek.Type == RBRACE || p.peek.Type == EOF {
		p.skipSemicolon()
		return &LetStatement{Name: name, Value: &NilLit{}}
	}
	if !p.expectPeek(ASSIGN, "after let "+name) {
		return nil
	}
	p.next()
	expr := p.parseExpr(LOWEST)
	p.skipSemicolon()
	return &LetStatement{Name: name, Value: expr}
}

func (p *Parser) parseAssign() Statement {
	name := p.cur.Literal
	p.next()
	p.next()
	expr := p.parseExpr(LOWEST)
	p.skipSemicolon()
	return &AssignStatement{Name: name, Value: expr}
}

func (p *Parser) parseExpr(prec int) Expression {
	var left Expression
	line := p.cur.Line
	switch p.cur.Type {
	case NUMBER:
		// out of range literals become +Inf, which is what we want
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
		left = &Ident{Name: p.cur.Literal, Line: line}
	case BANG, MINUS:
		op := p.cur.Literal
		p.next()
		left = &PrefixExpr{Op: op, Right: p.parseExpr(PREFIX), Line: line}
	case LPAREN:
		p.next()
		left = p.parseExpr(LOWEST)
		if !p.expectPeek(RPAREN, "to close ( from line "+strconv.Itoa(line)) {
			return left
		}
	case LBRACKET:
		left = &ArrayLit{Items: p.parseList(RBRACKET, "after array items")}
	// fn, if and { } end at their closing brace. nothing may follow it, so a
	// new statement can start right after without a semicolon.
	case FUNCTION:
		return p.parseFn("")
	case IF:
		return p.parseIf()
	case LBRACE:
		return p.parseBlock()
	default:
		p.fail(line, "expected an expression, got %s", describe(p.cur))
		return &NilLit{}
	}
	for prec < p.peekPrec() {
		p.next()
		if p.cur.Type == LPAREN {
			line := p.cur.Line
			left = &CallExpr{Fn: left, Args: p.parseList(RPAREN, "after arguments"), Line: line}
			continue
		}
		if p.cur.Type == LBRACKET {
			ix := &IndexExpr{Left: left, Line: p.cur.Line}
			p.next()
			ix.Index = p.parseExpr(LOWEST)
			left = ix
			if !p.expectPeek(RBRACKET, "after index") {
				return left
			}
			continue
		}
		op, line, opPrec := p.cur.Literal, p.cur.Line, precedences[p.cur.Type]
		p.next()
		left = &InfixExpr{Left: left, Op: op, Right: p.parseExpr(opPrec), Line: line}
	}
	return left
}

func (p *Parser) peekPrec() int {
	if v, ok := precedences[p.peek.Type]; ok {
		return v
	}
	return LOWEST
}

func (p *Parser) parseBlock() *BlockStmt {
	b := &BlockStmt{}
	open := p.cur.Line
	p.next() // {
	for p.cur.Type != RBRACE {
		if p.cur.Type == EOF {
			p.fail(p.cur.Line, "expected } to close { from line %d", open)
			return b
		}
		if p.cur.Type == SEMICOLON {
			p.next()
			continue
		}
		if st := p.parseStmt(); st != nil {
			b.Statements = append(b.Statements, st)
		}
		p.next()
	}
	return b
}

func (p *Parser) parseIf() *IfExpr {
	p.next() // if
	e := &IfExpr{Cond: p.parseExpr(LOWEST)}
	if !p.expectPeek(LBRACE, "after if condition") {
		e.Conseq = &BlockStmt{}
		return e
	}
	e.Conseq = p.parseBlock()
	if p.peek.Type != ELSE {
		return e
	}
	p.next()
	if p.peek.Type == IF {
		p.next()
		e.Altern = &BlockStmt{Statements: []Statement{p.parseIf()}}
	} else if p.expectPeek(LBRACE, "after else") {
		e.Altern = p.parseBlock()
	}
	return e
}

func (p *Parser) parseWhile() Statement {
	p.next() // while
	w := &WhileStmt{Cond: p.parseExpr(LOWEST), Body: &BlockStmt{}}
	if p.expectPeek(LBRACE, "after while condition") {
		w.Body = p.parseBlock()
	}
	return w
}

// parseList reads comma separated expressions up to the closing token. It
// starts on the opening one. A trailing comma is fine.
func (p *Parser) parseList(closing TokenType, where string) []Expression {
	list := []Expression{}
	for p.peek.Type != closing {
		p.next()
		list = append(list, p.parseExpr(LOWEST))
		if p.peek.Type != COMMA {
			break
		}
		p.next()
	}
	p.expectPeek(closing, where)
	return list
}

// parseFn starts on the token before the ( of the parameter list.
func (p *Parser) parseFn(name string) Expression {
	fn := &FnLit{Name: name, Params: []string{}, Body: &BlockStmt{}}
	if !p.expectPeek(LPAREN, "after fn") {
		return fn
	}
	if p.peek.Type == RPAREN {
		p.next()
	} else {
		for {
			if !p.expectPeek(IDENT, "as parameter name") {
				return fn
			}
			fn.Params = append(fn.Params, p.cur.Literal)
			if p.peek.Type != COMMA {
				break
			}
			p.next()
		}
		if !p.expectPeek(RPAREN, "after parameters") {
			return fn
		}
	}
	if p.expectPeek(LBRACE, "to start the fn body") {
		fn.Body = p.parseBlock()
	}
	return fn
}

// describe names a token the way a person would.
func describe(t Token) string {
	switch t.Type {
	case EOF:
		return "end of file"
	case IDENT:
		if t.Literal == "" {
			return "a name"
		}
		return "name " + t.Literal
	case NUMBER:
		return "number " + t.Literal
	case STRING:
		return "a string"
	case ILLEGAL:
		if len(t.Literal) > 1 {
			return t.Literal // lexer message
		}
		return "unexpected character " + strconv.Quote(t.Literal)
	}
	if t.Literal != "" {
		return t.Literal
	}
	return string(t.Type)
}
