package bidscript

import (
	"context"
	"fmt"
	"strings"

	"github.com/LittleAksMax/bidscript/evaluator"
	"github.com/LittleAksMax/bidscript/lexer"
	"github.com/LittleAksMax/bidscript/parser"
)

type Metrics = evaluator.Metrics
type Result = evaluator.Result
type Operator = evaluator.Operator

const (
	OperatorAdd = evaluator.OperatorAdd
	OperatorSub = evaluator.OperatorSub
	OperatorEq  = evaluator.OperatorEq
)

type ParseErrors []parser.ParseError

func (e ParseErrors) Error() string {
	if len(e) == 0 {
		return "parse failed"
	}

	var builder strings.Builder
	for i, err := range e {
		if i > 0 {
			builder.WriteByte('\n')
		}

		line, position := err.LineNumber(), err.PositionNumber()
		if line > 0 || position > 0 {
			builder.WriteString(fmt.Sprintf("line %d, position %d: ", line, position))
		}
		builder.WriteString(err.Error())
	}

	return builder.String()
}

func Run(ctx context.Context, script Program, metrics *Metrics) (Result, error) {
	if err := contextErr(ctx); err != nil {
		return Result{}, err
	}

	l := lexer.NewLexer(script.Source)
	p := parser.NewParser(l)
	program := p.ParseProgram()
	if err := contextErr(ctx); err != nil {
		return Result{}, err
	}
	if program == nil {
		if errs := p.Errors(); len(errs) > 0 {
			return Result{}, ParseErrors(errs)
		}
		return Result{}, fmt.Errorf("parse failed")
	}

	return evaluator.Eval(*program, metrics)
}

func Eval(ctx context.Context, script Program, metrics *Metrics) (Result, error) {
	return Run(ctx, script, metrics)
}

func contextErr(ctx context.Context) error {
	if ctx == nil {
		return nil
	}
	return ctx.Err()
}
