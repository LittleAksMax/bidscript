package bidscript

import "context"

func Eval(ctx context.Context, script Program, metrics *Metrics) (Result, error) {
	return Result{}, nil
}

func EvalMany(ctx context.Context, scripts Program, metrics []*Metrics) (Result, error) {
	return Result{}, nil
}
