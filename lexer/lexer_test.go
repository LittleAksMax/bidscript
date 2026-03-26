package lexer

import (
	"testing"

	"github.com/LittleAksMax/bidscript/token"
)

type nextTokenTest struct {
	expectedType    token.TokenType
	expectedLiteral string
}

type nextTokenErrorTest struct {
	expectedType    token.TokenType
	expectedLiteral string
	expectedError   ErrorMessage
	expectedLine    int
	expectedChar    int
}

func compareToExpected(t *testing.T, l *Lexer, tests []nextTokenTest, input string) {
	for i, tt := range tests {
		tok := l.NextToken()

		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q",
				i, tt.expectedType, tok.Type)
		}
		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q",
				i, tt.expectedLiteral, tok.Literal)
		}
		if tok.Error != nil {
			t.Fatalf("tests[%d] - unexpected error for input %q: %v",
				i, input, tok.Error)
		}
	}
}

func compareErrorsToExpected(t *testing.T, l *Lexer, tests []nextTokenErrorTest, input string) {
	for i, tt := range tests {
		tok := l.NextToken()
		if tok.Type != tt.expectedType {
			t.Fatalf("tests[%d] - tokentype wrong. expected=%q, got=%q",
				i, tt.expectedType, tok.Type)
		}
		if tok.Literal != tt.expectedLiteral {
			t.Fatalf("tests[%d] - literal wrong. expected=%q, got=%q",
				i, tt.expectedLiteral, tok.Literal)
		}
		if tok.Error == nil {
			t.Fatalf("tests[%d] - expected error %q, got nil", i, tt.expectedError)
		}

		positionedErr, ok := tok.Error.(PositionedError)
		if !ok {
			t.Fatalf("tests[%d] - error does not expose line/character: %T", i, tok.Error)
		}

		if positionedErr.LineNumber() != tt.expectedLine {
			t.Fatalf("tests[%d] - error line wrong. expected=%d, got=%d",
				i, tt.expectedLine, positionedErr.LineNumber())
		}
		if positionedErr.CharacterNumber() != tt.expectedChar {
			t.Fatalf("tests[%d] - error character wrong. expected=%d, got=%d",
				i, tt.expectedChar, positionedErr.CharacterNumber())
		}

		expectedErr := formatError(tt.expectedError, tt.expectedLine, tt.expectedChar)
		if tok.Error.Error() != expectedErr {
			t.Fatalf("tests[%d] - error message wrong. expected=%q, got=%q",
				i, expectedErr, tok.Error.Error())
		}
	}
}

func TestNextTokenSymbols(t *testing.T) {
	input := `=+-%()[],_`
	tests := []nextTokenTest{
		{token.SET, "="},
		{token.ADD, "+"},
		{token.SUB, "-"},
		{token.PERC, "%"},
		{token.LPAREN, "("},
		{token.RPAREN, ")"},
		{token.LBRACKET, "["},
		{token.RBRACKET, "]"},
		{token.COMMA, ","},
		{token.UNDERSCORE, "_"},
		{token.EOF, ""},
	}
	l := NewLexer(input)
	compareToExpected(t, l, tests, input)
}

func TestNextTokenNumber(t *testing.T) {
	input := `10 20.50 3.50`
	tests := []nextTokenTest{
		{token.INTEGER, "10"},
		{token.DECIMAL, "20.50"},
		{token.DECIMAL, "3.50"},
		{token.EOF, ""},
	}

	l := NewLexer(input)
	compareToExpected(t, l, tests, input)
}

func TestNextTokenInvalidDecimalFailFast(t *testing.T) {
	input := `3. acos`
	tests := []nextTokenErrorTest{
		{token.ILLEGAL, "3.", invalidDecimalErrorMessage, 1, 1},
	}
	eofTests := []nextTokenTest{
		{token.EOF, ""},
	}

	l := NewLexer(input)
	compareErrorsToExpected(t, l, tests, input)
	compareToExpected(t, l, eofTests, input)
}

func TestNextTokenInvalidIntegerFailFast(t *testing.T) {
	input := `012`
	tests := []nextTokenErrorTest{
		{token.ILLEGAL, "012", invalidIntegerErrorMessage, 1, 1},
	}
	eofTests := []nextTokenTest{
		{token.EOF, ""},
	}

	l := NewLexer(input)
	compareErrorsToExpected(t, l, tests, input)
	compareToExpected(t, l, eofTests, input)
}

func TestNextTokenInvalidKeywordFailFast(t *testing.T) {
	input := `unknown`
	tests := []nextTokenErrorTest{
		{token.ILLEGAL, "unknown", invalidKeywordErrorMessage, 1, 1},
	}
	eofTests := []nextTokenTest{
		{token.EOF, ""},
	}

	l := NewLexer(input)
	compareErrorsToExpected(t, l, tests, input)
	compareToExpected(t, l, eofTests, input)
}

func TestNextTokenIllegalTokenTracksLineAndCharacter(t *testing.T) {
	input := "\n@"
	tests := []nextTokenErrorTest{
		{token.ILLEGAL, "@", illegalTokenErrorMessage, 2, 1},
	}
	eofTests := []nextTokenTest{
		{token.EOF, ""},
	}

	l := NewLexer(input)
	compareErrorsToExpected(t, l, tests, input)
	compareToExpected(t, l, eofTests, input)
}

func TestNextTokenTerminal(t *testing.T) {
	input := `acos[_,_]()`
	tests := []nextTokenTest{
		{token.ACOS, "acos"},
		{token.LBRACKET, "["},
		{token.UNDERSCORE, "_"},
		{token.COMMA, ","},
		{token.UNDERSCORE, "_"},
		{token.RBRACKET, "]"},
		{token.LPAREN, "("},
		{token.RPAREN, ")"},
	}
	l := NewLexer(input)
	compareToExpected(t, l, tests, input)
}

func TestNextTokenTerminalWithWhitespace(t *testing.T) {
	input := `
acos [ _ , _ ] (
)
`
	tests := []nextTokenTest{
		{token.ACOS, "acos"},
		{token.LBRACKET, "["},
		{token.UNDERSCORE, "_"},
		{token.COMMA, ","},
		{token.UNDERSCORE, "_"},
		{token.RBRACKET, "]"},
		{token.LPAREN, "("},
		{token.RPAREN, ")"},
	}
	l := NewLexer(input)
	compareToExpected(t, l, tests, input)
}
