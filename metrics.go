package bidscript

type Metric string

const (
	MetricImpressions Metric = "impressions"
	MetricClicks      Metric = "clicks"
	MetricCTR         Metric = "ctr"
	MetricSpend       Metric = "spend"
	MetricCPC         Metric = "cpc"
	MetricOrders      Metric = "orders"
	MetricSales       Metric = "sales"
	MetricACoS        Metric = "acos"
	MetricRoaS        Metric = "roas"
)

// Metrics is the struct containing all the used metrics for the language
type Metrics struct {
	Impressions int
	Clicks      int
	CTR         float64
	Spend       float64
	CPC         float64
	Orders      int
	Sales       float64
	ACoS        float64
	RoaS        float64
}
