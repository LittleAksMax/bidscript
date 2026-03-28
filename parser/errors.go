package parser

import (
	"fmt"

	"github.com/LittleAksMax/bidscript/token"
)

type ParseError interface {
	error
	LineNumber() int
	PositionNumber() int
}

type baseParseError struct {
	line     int
	position int
}

func (e baseParseError) LineNumber() int {
	return e.line
}

func (e baseParseError) PositionNumber() int {
	return e.position
}

type tokenPositioner interface {
	LineNumber() int
	CharacterNumber() int
}

func parseErrorLocation(tok token.Token) baseParseError {
	if positionedErr, ok := tok.Error.(tokenPositioner); ok {
		return baseParseError{
			line:     positionedErr.LineNumber(),
			position: positionedErr.CharacterNumber(),
		}
	}

	return baseParseError{}
}

type UnexpectedExpressionTokenError struct {
	baseParseError
	Token token.Token
}

func (e UnexpectedExpressionTokenError) Error() string {
	return fmt.Sprintf("unexpected token in expression: %q", e.Token.Type)
}

type UnexpectedStatementTokenError struct {
	baseParseError
	Token token.Token
}

func (e UnexpectedStatementTokenError) Error() string {
	return fmt.Sprintf("unexpected token in statement: %q", e.Token.Type)
}

type UnexpectedPeekTokenError struct {
	baseParseError
	Expected token.TokenType
	Actual   token.TokenType
}

func (e UnexpectedPeekTokenError) Error() string {
	return fmt.Sprintf("expected next token to be %q, got %q instead", e.Expected, e.Actual)
}

type UnexpectedTrailingTokenError struct {
	baseParseError
	Token token.Token
}

func (e UnexpectedTrailingTokenError) Error() string {
	return fmt.Sprintf("unexpected trailing token: %q", e.Token.Type)
}

type InvalidIntegerLiteralParseError struct {
	baseParseError
	Literal string
	Cause   error
}

func (e InvalidIntegerLiteralParseError) Error() string {
	return fmt.Sprintf("invalid integer literal %q: %v", e.Literal, e.Cause)
}

type InvalidDecimalLiteralParseError struct {
	baseParseError
	Literal string
	Cause   error
}

func (e InvalidDecimalLiteralParseError) Error() string {
	return fmt.Sprintf("invalid decimal literal %q: %v", e.Literal, e.Cause)
}

type InvalidIntervalBoundsError struct {
	baseParseError
	Lower string
	Upper string
}

func (e InvalidIntervalBoundsError) Error() string {
	return fmt.Sprintf("invalid interval bounds: lower bound %q must be less than or equal to upper bound %q", e.Lower, e.Upper)
}

type InvalidIntervalValueTypeError struct {
	baseParseError
	Metric   string
	Bound    string
	Literal  string
	Expected string
}

func (e InvalidIntervalValueTypeError) Error() string {
	return fmt.Sprintf("invalid %s interval bound %q for metric %q: expected %s literal", e.Bound, e.Literal, e.Metric, e.Expected)
}
