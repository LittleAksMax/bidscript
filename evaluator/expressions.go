package evaluator

import (
	"fmt"

	"github.com/LittleAksMax/bidscript/ast"
	"github.com/LittleAksMax/bidscript/token"
)

func evalExpression(expr ast.Expression, metrics *Metrics) (float64, error) {
	switch expr := expr.(type) {
	case nil:
		return 0, fmt.Errorf("expression cannot be nil")
	case *ast.IntegerLiteral:
		return float64(expr.Value), nil
	case *ast.DecimalLiteral:
		return expr.Value, nil
	case *ast.MetricRef:
		return evalMetricRef(expr, metrics)
	default:
		return 0, fmt.Errorf("unsupported expression type %T", expr)
	}
}

func evalMetricRef(expr *ast.MetricRef, metrics *Metrics) (float64, error) {
	if expr == nil {
		return 0, fmt.Errorf("metric ref cannot be nil")
	}
	if metrics == nil {
		return 0, fmt.Errorf("metrics cannot be nil when evaluating metric %q", expr.Name)
	}

	switch expr.Token.Type {
	case token.IMPRESSIONS:
		return float64(metrics.Impressions), nil
	case token.CLICKS:
		return float64(metrics.Clicks), nil
	case token.ORDERS:
		return float64(metrics.Orders), nil
	case token.SALES:
		return metrics.Sales, nil
	case token.SPEND:
		return metrics.Spend, nil
	case token.CPC:
		return metrics.CPC, nil
	case token.CTR:
		return metrics.CTR, nil
	case token.ACOS:
		return metrics.ACoS, nil
	case token.ROAS:
		return metrics.RoaS, nil
	default:
		return 0, fmt.Errorf("unsupported metric ref %q", expr.Name)
	}
}
