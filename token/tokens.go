package token

type TokenType string

const (
	// Control
	ILLEGAL TokenType = "ILLEGAL"
	EOF     TokenType = "EOF"

	// Types
	INTEGER TokenType = "INTEGER"
	DECIMAL TokenType = "DECIMAL"

	// Reserved Symbols
	LPAREN     TokenType = "("
	RPAREN     TokenType = ")"
	LBRACKET   TokenType = "["
	RBRACKET   TokenType = "]"
	COMMA      TokenType = ","
	UNDERSCORE TokenType = "_"
	SET        TokenType = "="
	ADD        TokenType = "+"
	SUB        TokenType = "-"
	PERC       TokenType = "%"

	// Reserved keywords
	IMPRESSIONS TokenType = "IMPRESSIONS"
	CLICKS      TokenType = "CLICKS"
	ORDERS      TokenType = "ORDERS"
	ROAS        TokenType = "ROAS"
	ACOS        TokenType = "ACOS"
	CPC         TokenType = "CPC"
	CTR         TokenType = "CTR"
	SALES       TokenType = "SALES"
	SPEND       TokenType = "SPEND"
	DEFAULT     TokenType = "DEFAULT"
)

type Token struct {
	Type    TokenType
	Literal string
	Error   error
}
