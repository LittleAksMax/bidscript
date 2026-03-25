package parser

import "github.com/LittleAksMax/bidscript/token"

func (p *Parser) curTokenIs(t token.TokenType) bool {
	return p.curToken.Type == t
}
func (p *Parser) peekTokenIs(t token.TokenType) bool {
	return p.peekToken.Type == t
}
func (p *Parser) expectPeek(t token.TokenType) bool {
	if p.peekTokenIs(t) {
		p.nextToken()
		return true
	} else {
		p.errors = append(p.errors, UnexpectedPeekTokenError{
			baseParseError: parseErrorLocation(p.peekToken),
			Expected:       t,
			Actual:         p.peekToken.Type,
		})
		return false
	}
}
