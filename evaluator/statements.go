package evaluator

import (
	"fmt"
	"math"

	"github.com/LittleAksMax/bidscript/ast"
	"github.com/LittleAksMax/bidscript/token"
)

func evalStatement(stmt ast.Statement, metrics *Metrics) (Result, error) {
	switch stmt := stmt.(type) {
	case nil:
		return Result{}, fmt.Errorf("statement cannot be nil")
	case *ast.TerminalStatement:
		return evalTerminalStatement(stmt, metrics)
	case *ast.ConditionStatement:
		return evalConditionStatement(stmt, metrics)
	default:
		return Result{}, fmt.Errorf("unsupported statement type %T", stmt)
	}
}

func evalTerminalStatement(stmt *ast.TerminalStatement, metrics *Metrics) (Result, error) {
	if stmt == nil {
		return Result{}, fmt.Errorf("terminal statement cannot be nil")
	}

	amount, err := evalExpression(stmt.Value, metrics)
	if err != nil {
		return Result{}, err
	}

	result := Result{
		Operator:   evalOperator(stmt.Operator),
		Amount:     amount,
		Percentage: stmt.Percentage,
	}
	if !result.IsValid() {
		return Result{}, fmt.Errorf("invalid terminal result")
	}

	return result, nil
}

func evalConditionStatement(stmt *ast.ConditionStatement, metrics *Metrics) (Result, error) {
	if stmt == nil {
		return Result{}, fmt.Errorf("condition statement cannot be nil")
	}

	metricValue, err := evalExpression(stmt.Metric, metrics)
	if err != nil {
		return Result{}, err
	}

	for _, branch := range stmt.Branches {
		matches, err := intervalMatches(branch.Interval, metricValue, metrics)
		if err != nil {
			return Result{}, err
		}
		if matches {
			return evalStatement(branch.Node, metrics)
		}
	}

	if stmt.Default != nil {
		return evalStatement(stmt.Default, metrics)
	}

	return noopResult(), nil
}

func intervalMatches(interval *ast.Interval, value float64, metrics *Metrics) (bool, error) {
	if interval == nil {
		return false, fmt.Errorf("interval cannot be nil")
	}

	lower, err := evalIntervalBound(interval.Lower, metrics, math.Inf(-1))
	if err != nil {
		return false, err
	}
	upper, err := evalIntervalBound(interval.Upper, metrics, math.Inf(1))
	if err != nil {
		return false, err
	}
	if lower > upper {
		return false, fmt.Errorf("invalid interval: lower bound %v exceeds upper bound %v", lower, upper)
	}

	return lower <= value && value <= upper, nil
}

func evalIntervalBound(expr ast.Expression, metrics *Metrics, unboundedValue float64) (float64, error) {
	switch expr.(type) {
	case *ast.UnboundedLiteral:
		return unboundedValue, nil
	default:
		return evalExpression(expr, metrics)
	}
}

func evalOperator(operator token.TokenType) Operator {
	switch operator {
	case token.ADD:
		return OperatorAdd
	case token.SUB:
		return OperatorSub
	default:
		return OperatorEq
	}
}

func noopResult() Result {
	return Result{
		Operator: OperatorAdd,
		Amount:   0,
	}
}
