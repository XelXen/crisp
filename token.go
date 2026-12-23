package main

// TokenType identifies the kind of a token.
type TokenType string

const (
	ILLEGAL   = "ILLEGAL"
	EOF       = "EOF"
	IDENT     = "IDENT"
	NUMBER    = "NUMBER"
	STRING    = "STRING"
	ASSIGN    = "="
	PLUS      = "+"
	MINUS     = "-"
	BANG      = "!"
	SLASH     = "/"
	ASTERISK  = "*"
	PERCENT   = "%"
	LT        = "<"
	GT        = ">"
	EQ        = "=="
	NOT_EQ    = "!="
	LTE       = "<="
	GTE       = ">="
	COMMA     = ","
	SEMICOLON = ";"
	LPAREN    = "("
	RPAREN    = ")"
	LBRACE    = "{"
	RBRACE    = "}"
	LBRACKET  = "["
	RBRACKET  = "]"
	AND       = "&&"
	OR        = "||"
	FUNCTION  = "FN"
	LET       = "LET"
	IF        = "IF"
	ELSE      = "ELSE"
	WHILE     = "WHILE"
	RETURN    = "RETURN"
	BREAK     = "BREAK"
	CONTINUE  = "CONTINUE"
	TRUE      = "TRUE"
	FALSE     = "FALSE"
	NIL       = "NIL"
)

var keywords = map[string]TokenType{
	"fn":       FUNCTION,
	"let":      LET,
	"if":       IF,
	"else":     ELSE,
	"while":    WHILE,
	"return":   RETURN,
	"break":    BREAK,
	"continue": CONTINUE,
	"true":     TRUE,
	"false":    FALSE,
	"nil":      NIL,
}

func LookupIdent(ident string) TokenType {
	if t, ok := keywords[ident]; ok {
		return t
	}
	return IDENT
}

// Token is a single lexical unit with its source line.
type Token struct {
	Type    TokenType
	Literal string
	Line    int
}
