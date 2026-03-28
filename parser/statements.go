package parser

import (
	"math"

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
		branch := p.parseBranch(metric)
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

func (p *Parser) parseBranch(metric *ast.MetricRef) *ast.Branch {
	branch := &ast.Branch{Token: p.curToken}
	branch.Interval = p.parseInterval(metric)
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

func (p *Parser) parseInterval(metric *ast.MetricRef) *ast.Interval {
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
	if !p.validateIntervalValueTypes(metric, interval) {
		return nil
	}
	if !p.validateIntervalBounds(interval) {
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

func (p *Parser) validateIntervalValueTypes(metric *ast.MetricRef, interval *ast.Interval) bool {
	if metric == nil || interval == nil {
		return true
	}
	if !p.validateIntervalValueType(metric, "lower", interval.Lower) {
		return false
	}
	if !p.validateIntervalValueType(metric, "upper", interval.Upper) {
		return false
	}
	return true
}

func (p *Parser) validateIntervalBounds(interval *ast.Interval) bool {
	lower, ok := intervalBoundValue(interval.Lower, math.Inf(-1))
	if !ok {
		return true
	}

	upper, ok := intervalBoundValue(interval.Upper, math.Inf(1))
	if !ok {
		return true
	}

	if lower <= upper {
		return true
	}

	p.errors = append(p.errors, InvalidIntervalBoundsError{
		baseParseError: parseErrorLocation(interval.Token),
		Lower:          interval.Lower.TokenLiteral(),
		Upper:          interval.Upper.TokenLiteral(),
	})
	return false
}

func (p *Parser) validateIntervalValueType(metric *ast.MetricRef, bound string, expr ast.Expression) bool {
	if metric == nil || expr == nil {
		return true
	}
	expected, ok := token.MetricValueKindForType(metric.Token.Type)
	if !ok || intervalValueMatchesKind(expr, expected) {
		return true
	}

	p.errors = append(p.errors, InvalidIntervalValueTypeError{
		baseParseError: parseErrorLocation(intervalValueToken(expr)),
		Metric:         metric.Name,
		Bound:          bound,
		Literal:        expr.TokenLiteral(),
		Expected:       string(expected),
	})
	return false
}

func intervalBoundValue(expr ast.Expression, unboundedValue float64) (float64, bool) {
	switch expr := expr.(type) {
	case *ast.IntegerLiteral:
		return float64(expr.Value), true
	case *ast.DecimalLiteral:
		return expr.Value, true
	case *ast.UnboundedLiteral:
		return unboundedValue, true
	default:
		return 0, false
	}
}

func intervalValueMatchesKind(expr ast.Expression, expected token.MetricValueKind) bool {
	switch expr.(type) {
	case *ast.UnboundedLiteral:
		return true
	case *ast.IntegerLiteral:
		return expected == token.MetricValueKindInteger
	case *ast.DecimalLiteral:
		return expected == token.MetricValueKindDecimal
	default:
		return false
	}
}

func intervalValueToken(expr ast.Expression) token.Token {
	switch expr := expr.(type) {
	case *ast.IntegerLiteral:
		return expr.Token
	case *ast.DecimalLiteral:
		return expr.Token
	case *ast.UnboundedLiteral:
		return expr.Token
	default:
		return token.Token{}
	}
}
