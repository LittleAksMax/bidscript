package ast

import "github.com/LittleAksMax/bidscript/token"

type Statement interface {
	Node
	statementNode()
}

type ConditionStatement struct {
	Token    token.Token
	Metric   *MetricRef
	Branches []*Branch
	Default  Statement
}

func (*ConditionStatement) statementNode() {}

func (s *ConditionStatement) TokenLiteral() string {
	return s.Token.Literal
}

type TerminalStatement struct {
	Token      token.Token
	Operator   token.TokenType
	Value      Expression
	Percentage bool
}

func (*TerminalStatement) statementNode() {}

func (s *TerminalStatement) TokenLiteral() string {
	return s.Token.Literal
}

type Branch struct {
	Token    token.Token
	Interval *Interval
	Node     Statement
}

type Interval struct {
	Token token.Token
	Lower Expression
	Upper Expression
}
