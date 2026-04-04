package token

type MetricValueKind string

const (
	MetricValueKindInteger MetricValueKind = "integer"
	MetricValueKindDecimal MetricValueKind = "decimal"
)

var metricValueKinds = map[TokenType]MetricValueKind{
	IMPRESSIONS: MetricValueKindInteger,
	CLICKS:      MetricValueKindInteger,
	ORDERS:      MetricValueKindInteger,
	SALES:       MetricValueKindDecimal,
	SPEND:       MetricValueKindDecimal,
	CPC:         MetricValueKindDecimal,
	CTR:         MetricValueKindDecimal,
	ACOS:        MetricValueKindDecimal,
	ROAS:        MetricValueKindDecimal,
}

// MetricValueKindForType return whether the metric is a decimal or integer,
// and a boolean for whether the token is actually a metric.
func MetricValueKindForType(metricType TokenType) (MetricValueKind, bool) {
	kind, ok := metricValueKinds[metricType]
	return kind, ok
}

// MetricValueKindForLiteral is the same as MetricValueKindForType but for a string literal.
func MetricValueKindForLiteral(metric string) (MetricValueKind, bool) {
	return MetricValueKindForType(LookupKeyword(metric))
}
