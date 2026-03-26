package evaluator

import "github.com/LittleAksMax/bidscript/ast"

func Eval(program ast.Program, metrics *Metrics) (Result, error) {
	return evalStatement(program.Statement, metrics)
}
