package ast

import "github.com/LittleAksMax/bidscript/token"

type Expression interface {
	Node
	expressionNode()
}

type MetricRef struct {
	Token token.Token
	Name  string
}

func (*MetricRef) expressionNode() {}

func (e *MetricRef) TokenLiteral() string {
	return e.Token.Literal
}

type IntegerLiteral struct {
	Token token.Token
	Value int64
}

func (*IntegerLiteral) expressionNode() {}

func (e *IntegerLiteral) TokenLiteral() string {
	return e.Token.Literal
}

type DecimalLiteral struct {
	Token token.Token
	Value float64
}

func (*DecimalLiteral) expressionNode() {}

func (e *DecimalLiteral) TokenLiteral() string {
	return e.Token.Literal
}

type UnboundedLiteral struct {
	Token token.Token
}

func (*UnboundedLiteral) expressionNode() {}

func (e *UnboundedLiteral) TokenLiteral() string {
	return e.Token.Literal
}
