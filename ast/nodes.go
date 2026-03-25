package ast

type Node interface {
	TokenLiteral() string
}

type Program struct {
	// We only have a single statement
	Statement Statement
}

func (p *Program) TokenLiteral() string {
	return p.Statement.TokenLiteral()
}
