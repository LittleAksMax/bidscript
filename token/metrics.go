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

func MetricValueKindForType(metricType TokenType) (MetricValueKind, bool) {
	kind, ok := metricValueKinds[metricType]
	return kind, ok
}

func MetricValueKindForLiteral(metric string) (MetricValueKind, bool) {
	return MetricValueKindForType(LookupKeyword(metric))
}
