package parser

import (
	"github.com/LittleAksMax/bidscript/ast"
	"github.com/LittleAksMax/bidscript/lexer"
	"github.com/LittleAksMax/bidscript/token"
)

type Parser struct {
	l         *lexer.Lexer
	curToken  token.Token
	peekToken token.Token
	errors    []ParseError
}

func NewParser(l *lexer.Lexer) *Parser {
	p := &Parser{l: l}

	p.nextToken()
	p.nextToken()

	return p
}

func (p *Parser) Errors() []ParseError {
	return p.errors
}

func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	p.peekToken = p.l.NextToken()
}

func (p *Parser) ParseProgram() *ast.Program {
	program := &ast.Program{}
	program.Statement = nil

	// Assign singular statement
	program.Statement = p.parseStatement()
	if program.Statement == nil {
		return nil
	}

	// Entire program should consist of a single statement
	if !p.curTokenIs(token.EOF) {
		p.nextToken()
	}
	if !p.curTokenIs(token.EOF) {
		p.errors = append(p.errors, UnexpectedTrailingTokenError{
			baseParseError: parseErrorLocation(p.curToken),
			Token:          p.curToken,
		})
		return nil
	}

	return program
}
