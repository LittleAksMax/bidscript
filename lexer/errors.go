package lexer

import "fmt"

type ErrorMessage string

const (
	invalidKeywordErrorMessage ErrorMessage = "keywords must be metrics, or 'default'"
	invalidIntegerErrorMessage ErrorMessage = "integers must not start with '0'"
	invalidDecimalErrorMessage ErrorMessage = "decimals must be to 2 decimal places exactly"
	illegalTokenErrorMessage   ErrorMessage = "illegal token"
)

type PositionedError interface {
	error
	LineNumber() int
	CharacterNumber() int
}

func formatError(message ErrorMessage, line, character int) string {
	return fmt.Sprintf("line %d, character %d: %s", line, character, message)
}

type InvalidKeywordError struct {
	Line      int
	Character int
}

func (e InvalidKeywordError) Error() string {
	return formatError(invalidKeywordErrorMessage, e.Line, e.Character)
}

func (e InvalidKeywordError) LineNumber() int {
	return e.Line
}

func (e InvalidKeywordError) CharacterNumber() int {
	return e.Character
}

type InvalidIntegerError struct {
	Line      int
	Character int
}

func (e InvalidIntegerError) Error() string {
	return formatError(invalidIntegerErrorMessage, e.Line, e.Character)
}

func (e InvalidIntegerError) LineNumber() int {
	return e.Line
}

func (e InvalidIntegerError) CharacterNumber() int {
	return e.Character
}

type InvalidDecimalError struct {
	Line      int
	Character int
}

func (e InvalidDecimalError) Error() string {
	return formatError(invalidDecimalErrorMessage, e.Line, e.Character)
}

func (e InvalidDecimalError) LineNumber() int {
	return e.Line
}

func (e InvalidDecimalError) CharacterNumber() int {
	return e.Character
}

type IllegalTokenError struct {
	Line      int
	Character int
}

func (e IllegalTokenError) Error() string {
	return formatError(illegalTokenErrorMessage, e.Line, e.Character)
}

func (e IllegalTokenError) LineNumber() int {
	return e.Line
}

func (e IllegalTokenError) CharacterNumber() int {
	return e.Character
}
