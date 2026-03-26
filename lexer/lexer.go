package lexer

import "github.com/LittleAksMax/bidscript/token"

type Lexer struct {
	input        string
	position     int // index of current char in input
	readPosition int // reading
	ch           byte
	line         int
	character    int
	failed       bool
}

func NewLexer(input string) *Lexer {
	l := &Lexer{input: input, line: 1}
	l.readChar() // Puts lexer into working condition
	return l
}

// readChar Get the next character in input, and set it as ch field
func (l *Lexer) readChar() {
	previousChar := l.ch

	// We have reached the end of the input, read null char
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		// Otherwise set char to current position
		l.ch = l.input[l.readPosition]
	}

	// set new positions
	l.position = l.readPosition
	l.readPosition++

	if previousChar == token.NEWLINE {
		l.character = 0
	}

	if l.ch != 0 {
		l.character++
	}
}

func (l *Lexer) NextToken() token.Token {
	if l.failed {
		return token.Token{Type: token.EOF, Literal: ""}
	}

	var tok token.Token

	// Jump over any and all whitespace
	l.skipWhitespace()

	line, character := l.line, l.character

	switch l.ch {
	case '=':
		tok = newToken(token.SET, l.ch)
	case '+':
		tok = newToken(token.ADD, l.ch)
	case '-':
		tok = newToken(token.SUB, l.ch)
	case '%':
		tok = newToken(token.PERC, l.ch)
	case '(':
		tok = newToken(token.LPAREN, l.ch)
	case ')':
		tok = newToken(token.RPAREN, l.ch)
	case '[':
		tok = newToken(token.LBRACKET, l.ch)
	case ']':
		tok = newToken(token.RBRACKET, l.ch)
	case ',':
		tok = newToken(token.COMMA, l.ch)
	case '_':
		tok = newToken(token.UNDERSCORE, l.ch)
	case 0:
		return token.Token{Type: token.EOF, Literal: ""}
	default:
		if isLetter(l.ch) {
			literal := l.readLiteral()
			tokenType := token.LookupKeyword(literal)

			if tokenType == token.ILLEGAL {
				tok = newErrorToken(literal, InvalidKeywordError{Line: line, Character: character})
			} else {
				tok = newLiteralToken(tokenType, literal)
			}

			if tok.Error != nil {
				l.failed = true
			}
			return tok
		} else if isDigit(l.ch) {
			tok = l.readNumber(line, character)
			if tok.Type == token.ILLEGAL {
				l.failed = true
			}

			return tok
		} else {
			// Any unhandled token must be illegal
			tok = newErrorToken(string(l.ch), IllegalTokenError{Line: line, Character: character})
		}
	}

	l.readChar()
	if tok.Error != nil {
		l.failed = true
	}
	return tok
}
