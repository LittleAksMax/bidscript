package lexer

import "github.com/LittleAksMax/bidscript/token"

func (l *Lexer) peekChar() byte {
	if l.readPosition >= len(l.input) {
		return 0
	} else {
		return l.input[l.readPosition]
	}
}

func (l *Lexer) readLiteral() string {
	position := l.position
	for isLetter(l.ch) {
		l.readChar()
	}
	return l.input[position:l.position]
}

func (l *Lexer) readNumber(line, character int) token.Token {
	position := l.position
	for isDigit(l.ch) {
		l.readChar()
	}

	if l.position-position > 1 && l.input[position] == '0' {
		if l.ch == token.DOT {
			l.readChar()
			for isDigit(l.ch) {
				l.readChar()
			}
		}
		return newErrorToken(l.input[position:l.position], InvalidIntegerError{Line: line, Character: character})
	}

	if l.ch != token.DOT {
		return newLiteralToken(token.INTEGER, l.input[position:l.position])
	}

	l.readChar()

	decimalPlaces := 0
	for isDigit(l.ch) {
		l.readChar()
		decimalPlaces++
	}

	literal := l.input[position:l.position]
	if decimalPlaces != 2 {
		return newErrorToken(literal, InvalidDecimalError{Line: line, Character: character})
	}

	return newLiteralToken(token.DECIMAL, literal)
}

func (l *Lexer) skipWhitespace() {
	for l.ch == token.SPACE || l.ch == token.NEWLINE || l.ch == token.CARRIAGE || l.ch == token.TAB {
		if l.ch == token.NEWLINE {
			l.line++
		}
		l.readChar()
	}
}
