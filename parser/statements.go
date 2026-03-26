package parser

import (
	"github.com/LittleAksMax/bidscript/ast"
	"github.com/LittleAksMax/bidscript/token"
)

func (p *Parser) parseStatement() ast.Statement {
	switch p.curToken.Type {
	case token.SET, token.ADD, token.SUB:
		return p.parseTerminal()
	case token.IMPRESSIONS, token.CLICKS, token.ORDERS, token.SALES, token.SPEND, token.CPC, token.CTR, token.ACOS, token.ROAS:
		return p.parseCondition()
	default:
		p.errors = append(p.errors, UnexpectedStatementTokenError{
			baseParseError: parseErrorLocation(p.curToken),
			Token:          p.curToken,
		})
		return nil
	}
}

func (p *Parser) parseCondition() *ast.ConditionStatement {
	metric := p.parseMetricExpression()
	stmt := &ast.ConditionStatement{
		Token:  p.curToken,
		Metric: metric,
	}

	if !p.expectPeek(token.LBRACKET) {
		return nil
	}

	for p.curTokenIs(token.LBRACKET) {
		branch := p.parseBranch()
		if branch == nil {
			return nil
		}
		stmt.Branches = append(stmt.Branches, branch)

		if !p.peekTokenIs(token.LBRACKET) {
			break
		}
		p.nextToken()
	}

	if p.peekTokenIs(token.DEFAULT) {
		p.nextToken()
		if !p.expectPeek(token.LPAREN) {
			return nil
		}
		p.nextToken()
		stmt.Default = p.parseStatement()
		if stmt.Default == nil {
			return nil
		}
		if !p.expectPeek(token.RPAREN) {
			return nil
		}
	}

	return stmt
}

func (p *Parser) parseBranch() *ast.Branch {
	branch := &ast.Branch{Token: p.curToken}
	branch.Interval = p.parseInterval()
	if branch.Interval == nil {
		return nil
	}

	if !p.expectPeek(token.LPAREN) {
		return nil
	}

	p.nextToken()
	branch.Node = p.parseStatement()
	if branch.Node == nil {
		return nil
	}

	if !p.expectPeek(token.RPAREN) {
		return nil
	}

	return branch
}

func (p *Parser) parseInterval() *ast.Interval {
	interval := &ast.Interval{Token: p.curToken}

	p.nextToken()
	interval.Lower = p.parseIntervalValue()
	if interval.Lower == nil {
		return nil
	}

	if !p.expectPeek(token.COMMA) {
		return nil
	}

	p.nextToken()
	interval.Upper = p.parseIntervalValue()
	if interval.Upper == nil {
		return nil
	}

	if !p.expectPeek(token.RBRACKET) {
		return nil
	}

	return interval
}

func (p *Parser) parseTerminal() *ast.TerminalStatement {
	stmt := &ast.TerminalStatement{
		Token:    p.curToken,
		Operator: p.curToken.Type,
	}

	p.nextToken()
	stmt.Value = p.parseNumericExpression()
	if stmt.Value == nil {
		return nil
	}

	if (stmt.Operator == token.ADD || stmt.Operator == token.SUB) && p.peekTokenIs(token.PERC) {
		p.nextToken()
		stmt.Percentage = true
	}

	return stmt
}
