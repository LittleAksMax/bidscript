package bidscript

type Operator byte

const (
	OperatorAdd = '+'
	OperatorSub = '-'
	OperatorEq  = '='
)

type Result struct {
	Operator   Operator
	Amount     float64
	Percentage bool
}

func (r *Result) IsValid() bool {
	// You shouldn't be able to set something to a percentage (even though
	// it's technically not incorrect mathematically)
	if r.Operator == OperatorEq && r.Percentage {
		return false
	}
	return true
}
