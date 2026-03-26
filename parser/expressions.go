package parser

import (
	"strconv"

	"github.com/LittleAksMax/bidscript/ast"
	"github.com/LittleAksMax/bidscript/token"
)

func (p *Parser) parseExpression() ast.Expression {
	switch p.curToken.Type {
	case token.INTEGER:
		return p.parseInteger()
	case token.DECIMAL:
		return p.parseDecimal()
	case token.IMPRESSIONS, token.CLICKS, token.ORDERS, token.SALES, token.SPEND, token.CPC, token.CTR, token.ACOS, token.ROAS:
		return p.parseMetricExpression()
	}

	p.errors = append(p.errors, UnexpectedExpressionTokenError{
		baseParseError: parseErrorLocation(p.curToken),
		Token:          p.curToken,
	})
	return nil
}

func (p *Parser) parseNumericExpression() ast.Expression {
	switch p.curToken.Type {
	case token.INTEGER:
		return p.parseInteger()
	case token.DECIMAL:
		return p.parseDecimal()
	default:
		p.errors = append(p.errors, UnexpectedExpressionTokenError{
			baseParseError: parseErrorLocation(p.curToken),
			Token:          p.curToken,
		})
		return nil
	}
}

func (p *Parser) parseIntervalValue() ast.Expression {
	switch p.curToken.Type {
	case token.INTEGER:
		return p.parseInteger()
	case token.DECIMAL:
		return p.parseDecimal()
	case token.UNDERSCORE:
		return p.parseUnbounded()
	default:
		p.errors = append(p.errors, UnexpectedExpressionTokenError{
			baseParseError: parseErrorLocation(p.curToken),
			Token:          p.curToken,
		})
		return nil
	}
}

func (p *Parser) parseMetricExpression() *ast.MetricRef {
	return &ast.MetricRef{
		Token: p.curToken,
		Name:  p.curToken.Literal,
	}
}

func (p *Parser) parseInteger() *ast.IntegerLiteral {
	lit := &ast.IntegerLiteral{Token: p.curToken}

	value, err := strconv.ParseInt(p.curToken.Literal, 10, 64)
	if err != nil {
		p.errors = append(p.errors, InvalidIntegerLiteralParseError{
			baseParseError: parseErrorLocation(p.curToken),
			Literal:        p.curToken.Literal,
			Cause:          err,
		})
		return nil
	}

	lit.Value = value
	return lit
}

func (p *Parser) parseDecimal() *ast.DecimalLiteral {
	lit := &ast.DecimalLiteral{Token: p.curToken}

	value, err := strconv.ParseFloat(p.curToken.Literal, 64)
	if err != nil {
		p.errors = append(p.errors, InvalidDecimalLiteralParseError{
			baseParseError: parseErrorLocation(p.curToken),
			Literal:        p.curToken.Literal,
			Cause:          err,
		})
		return nil
	}

	lit.Value = value
	return lit
}

func (p *Parser) parseUnbounded() *ast.UnboundedLiteral {
	return &ast.UnboundedLiteral{Token: p.curToken}
}
