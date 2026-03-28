package bidscript

import "github.com/LittleAksMax/bidscript/token"

type MetricValueKind = token.MetricValueKind

const (
	MetricValueKindInteger = token.MetricValueKindInteger
	MetricValueKindDecimal = token.MetricValueKindDecimal
)

func MetricValueKindFor(metric string) (MetricValueKind, bool) {
	return token.MetricValueKindForLiteral(metric)
}
