package main

type TokenType string

const (
	ILLEGAL = "ILLEGAL"
	EOF     = "EOF"
	IDENT   = "IDENT"
	NUMBER  = "NUMBER"
	STRING  = "STRING"
	ASSIGN  = "="
	PLUS    = "+"
	MINUS   = "-"
	BANG    = "!"
	SLASH   = "/"
	ASTERISK = "*"
	LT      = "<"
	GT      = ">"
	EQ      = "=="
	NOT_EQ  = "!="
	LTE     = "<="
	GTE     = ">="
	COMMA   = ","
	SEMICOLON = ";"
	LPAREN  = "("
	RPAREN  = ")"
	LBRACE  = "{"
	RBRACE  = "}"
	FUNCTION = "FN"
	LET     = "LET"
	IF      = "IF"
	ELSE    = "ELSE"
	TRUE    = "TRUE"
	FALSE   = "FALSE"
	NIL     = "NIL"
)

var keywords = map[string]TokenType{
	"fn":    FUNCTION,
	"let":   LET,
	"if":    IF,
	"else":  ELSE,
	"true":  TRUE,
	"false": FALSE,
	"nil":   NIL,
}

func LookupIdent(ident string) TokenType {
	if t, ok := keywords[ident]; ok {
		return t
	}
	return IDENT
}

type Token struct {
	Type    TokenType
	Literal string
}
