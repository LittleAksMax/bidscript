package parser

import (
	"strings"
	"testing"

	"github.com/LittleAksMax/bidscript/ast"
	"github.com/LittleAksMax/bidscript/lexer"
	"github.com/LittleAksMax/bidscript/token"
)

func parseProgramWithoutErrors(t *testing.T, input string) *ast.Program {
	t.Helper()

	l := lexer.NewLexer(input)
	p := NewParser(l)
	program := p.ParseProgram()

	if len(p.Errors()) > 0 {
		var builder strings.Builder
		for _, err := range p.Errors() {
			builder.WriteString(err.Error())
			builder.WriteByte('\n')
		}
		t.Fatalf("parser returned unexpected errors for %q:\n%s", input, builder.String())
	}
	if program == nil {
		t.Fatalf("ParseProgram returned nil for %q", input)
	}

	return program
}

func parseProgramExpectErrors(t *testing.T, input string) []ParseError {
	t.Helper()

	l := lexer.NewLexer(input)
	p := NewParser(l)
	program := p.ParseProgram()

	if program != nil {
		t.Fatalf("expected ParseProgram to fail for %q, got non-nil program", input)
	}
	if len(p.Errors()) == 0 {
		t.Fatalf("expected parser errors for %q, got none", input)
	}

	return p.Errors()
}

func requireTerminalStatement(t *testing.T, stmt ast.Statement) *ast.TerminalStatement {
	t.Helper()

	terminal, ok := stmt.(*ast.TerminalStatement)
	if !ok {
		t.Fatalf("statement is not *ast.TerminalStatement. got=%T", stmt)
	}

	return terminal
}

func requireConditionStatement(t *testing.T, stmt ast.Statement) *ast.ConditionStatement {
	t.Helper()

	condition, ok := stmt.(*ast.ConditionStatement)
	if !ok {
		t.Fatalf("statement is not *ast.ConditionStatement. got=%T", stmt)
	}

	return condition
}

func requireIntegerLiteral(t *testing.T, expr ast.Expression, expected int64) *ast.IntegerLiteral {
	t.Helper()

	lit, ok := expr.(*ast.IntegerLiteral)
	if !ok {
		t.Fatalf("expression is not *ast.IntegerLiteral. got=%T", expr)
	}
	if lit.Value != expected {
		t.Fatalf("integer literal wrong. expected=%d, got=%d", expected, lit.Value)
	}

	return lit
}

func requireDecimalLiteral(t *testing.T, expr ast.Expression, expected float64, expectedLiteral string) *ast.DecimalLiteral {
	t.Helper()

	lit, ok := expr.(*ast.DecimalLiteral)
	if !ok {
		t.Fatalf("expression is not *ast.DecimalLiteral. got=%T", expr)
	}
	if lit.Value != expected {
		t.Fatalf("decimal literal wrong. expected=%v, got=%v", expected, lit.Value)
	}
	if lit.Token.Literal != expectedLiteral {
		t.Fatalf("decimal literal token wrong. expected=%q, got=%q", expectedLiteral, lit.Token.Literal)
	}

	return lit
}

func requireUnboundedLiteral(t *testing.T, expr ast.Expression) *ast.UnboundedLiteral {
	t.Helper()

	lit, ok := expr.(*ast.UnboundedLiteral)
	if !ok {
		t.Fatalf("expression is not *ast.UnboundedLiteral. got=%T", expr)
	}
	if lit.Token.Type != token.UNDERSCORE {
		t.Fatalf("unbounded literal token wrong. expected=%q, got=%q", token.UNDERSCORE, lit.Token.Type)
	}

	return lit
}

func requireMetricRef(t *testing.T, expr *ast.MetricRef, expected string, expectedType token.TokenType) {
	t.Helper()

	if expr == nil {
		t.Fatal("metric expression is nil")
	}
	if expr.Name != expected {
		t.Fatalf("metric name wrong. expected=%q, got=%q", expected, expr.Name)
	}
	if expr.Token.Type != expectedType {
		t.Fatalf("metric token type wrong. expected=%q, got=%q", expectedType, expr.Token.Type)
	}
}

func TestParseProgramSetTerminal(t *testing.T) {
	program := parseProgramWithoutErrors(t, `=10.50`)

	terminal := requireTerminalStatement(t, program.Statement)
	if terminal.Operator != token.SET {
		t.Fatalf("terminal operator wrong. expected=%q, got=%q", token.SET, terminal.Operator)
	}
	if terminal.Percentage {
		t.Fatal("set terminal should not be percentage-based")
	}
	requireDecimalLiteral(t, terminal.Value, 10.50, "10.50")
}

func TestParseProgramShiftTerminal(t *testing.T) {
	program := parseProgramWithoutErrors(t, `-3.50%`)

	terminal := requireTerminalStatement(t, program.Statement)
	if terminal.Operator != token.SUB {
		t.Fatalf("terminal operator wrong. expected=%q, got=%q", token.SUB, terminal.Operator)
	}
	if !terminal.Percentage {
		t.Fatal("shift terminal should be marked as percentage-based")
	}
	requireDecimalLiteral(t, terminal.Value, 3.50, "3.50")
}

func TestParseProgramConditionSingleBranch(t *testing.T) {
	program := parseProgramWithoutErrors(t, `ctr [0.00, 0.50](=1.25)`)

	condition := requireConditionStatement(t, program.Statement)
	requireMetricRef(t, condition.Metric, "ctr", token.CTR)

	if len(condition.Branches) != 1 {
		t.Fatalf("condition branch count wrong. expected=%d, got=%d", 1, len(condition.Branches))
	}
	if condition.Default != nil {
		t.Fatal("condition should not have a default branch")
	}

	branch := condition.Branches[0]
	requireDecimalLiteral(t, branch.Interval.Lower, 0.00, "0.00")
	requireDecimalLiteral(t, branch.Interval.Upper, 0.50, "0.50")

	terminal := requireTerminalStatement(t, branch.Node)
	if terminal.Operator != token.SET {
		t.Fatalf("branch terminal operator wrong. expected=%q, got=%q", token.SET, terminal.Operator)
	}
	requireDecimalLiteral(t, terminal.Value, 1.25, "1.25")
}

func TestParseProgramIntegerMetricConditionSingleBranch(t *testing.T) {
	program := parseProgramWithoutErrors(t, `clicks [0, 2](=1.25)`)

	condition := requireConditionStatement(t, program.Statement)
	requireMetricRef(t, condition.Metric, "clicks", token.CLICKS)

	if len(condition.Branches) != 1 {
		t.Fatalf("condition branch count wrong. expected=%d, got=%d", 1, len(condition.Branches))
	}

	branch := condition.Branches[0]
	requireIntegerLiteral(t, branch.Interval.Lower, 0)
	requireIntegerLiteral(t, branch.Interval.Upper, 2)
}

func TestParseProgramConditionWithDefaultAndNesting(t *testing.T) {
	input := `ctr [0.00, 0.50](acos [1.00, 2.00](+3.00%) default (=4.00)) default (-1.00%)`
	program := parseProgramWithoutErrors(t, input)

	outer := requireConditionStatement(t, program.Statement)
	requireMetricRef(t, outer.Metric, "ctr", token.CTR)

	if len(outer.Branches) != 1 {
		t.Fatalf("outer branch count wrong. expected=%d, got=%d", 1, len(outer.Branches))
	}
	if outer.Default == nil {
		t.Fatal("outer condition should have a default branch")
	}

	nested := requireConditionStatement(t, outer.Branches[0].Node)
	requireMetricRef(t, nested.Metric, "acos", token.ACOS)

	if len(nested.Branches) != 1 {
		t.Fatalf("nested branch count wrong. expected=%d, got=%d", 1, len(nested.Branches))
	}
	if nested.Default == nil {
		t.Fatal("nested condition should have a default branch")
	}

	nestedShift := requireTerminalStatement(t, nested.Branches[0].Node)
	if nestedShift.Operator != token.ADD {
		t.Fatalf("nested shift operator wrong. expected=%q, got=%q", token.ADD, nestedShift.Operator)
	}
	if !nestedShift.Percentage {
		t.Fatal("nested shift should be percentage-based")
	}
	requireDecimalLiteral(t, nestedShift.Value, 3.00, "3.00")

	nestedDefault := requireTerminalStatement(t, nested.Default)
	if nestedDefault.Operator != token.SET {
		t.Fatalf("nested default operator wrong. expected=%q, got=%q", token.SET, nestedDefault.Operator)
	}
	requireDecimalLiteral(t, nestedDefault.Value, 4.00, "4.00")

	outerDefault := requireTerminalStatement(t, outer.Default)
	if outerDefault.Operator != token.SUB {
		t.Fatalf("outer default operator wrong. expected=%q, got=%q", token.SUB, outerDefault.Operator)
	}
	if !outerDefault.Percentage {
		t.Fatal("outer default shift should be percentage-based")
	}
	requireDecimalLiteral(t, outerDefault.Value, 1.00, "1.00")
}

func TestParseProgramConditionWithUnboundedIntervalValues(t *testing.T) {
	program := parseProgramWithoutErrors(t, `acos [_, 1.00](+0.05) [1.00, _](-0.05)`)

	condition := requireConditionStatement(t, program.Statement)
	requireMetricRef(t, condition.Metric, "acos", token.ACOS)

	if len(condition.Branches) != 2 {
		t.Fatalf("condition branch count wrong. expected=%d, got=%d", 2, len(condition.Branches))
	}

	requireUnboundedLiteral(t, condition.Branches[0].Interval.Lower)
	requireDecimalLiteral(t, condition.Branches[0].Interval.Upper, 1.00, "1.00")
	requireDecimalLiteral(t, condition.Branches[1].Interval.Lower, 1.00, "1.00")
	requireUnboundedLiteral(t, condition.Branches[1].Interval.Upper)
}

func TestParseProgramRejectsIntervalWithLowerGreaterThanUpper(t *testing.T) {
	errors := parseProgramExpectErrors(t, `ctr [2.00, 1.00](=1.00)`)

	intervalErr, ok := errors[0].(InvalidIntervalBoundsError)
	if !ok {
		t.Fatalf("expected first error to be InvalidIntervalBoundsError, got=%T", errors[0])
	}
	if intervalErr.Lower != "2.00" {
		t.Fatalf("invalid interval lower bound wrong. expected=%q, got=%q", "2.00", intervalErr.Lower)
	}
	if intervalErr.Upper != "1.00" {
		t.Fatalf("invalid interval upper bound wrong. expected=%q, got=%q", "1.00", intervalErr.Upper)
	}
}

func TestParseProgramRejectsDecimalBoundForIntegerMetric(t *testing.T) {
	errors := parseProgramExpectErrors(t, `clicks [0.50, 2](=1.00)`)

	valueTypeErr, ok := errors[0].(InvalidIntervalValueTypeError)
	if !ok {
		t.Fatalf("expected first error to be InvalidIntervalValueTypeError, got=%T", errors[0])
	}
	if valueTypeErr.Metric != "clicks" {
		t.Fatalf("invalid metric wrong. expected=%q, got=%q", "clicks", valueTypeErr.Metric)
	}
	if valueTypeErr.Bound != "lower" {
		t.Fatalf("invalid bound wrong. expected=%q, got=%q", "lower", valueTypeErr.Bound)
	}
	if valueTypeErr.Literal != "0.50" {
		t.Fatalf("invalid literal wrong. expected=%q, got=%q", "0.50", valueTypeErr.Literal)
	}
	if valueTypeErr.Expected != "integer" {
		t.Fatalf("invalid expected kind wrong. expected=%q, got=%q", "integer", valueTypeErr.Expected)
	}
}

func TestParseProgramRejectsIntegerBoundForDecimalMetric(t *testing.T) {
	errors := parseProgramExpectErrors(t, `ctr [0, 1.00](=1.00)`)

	valueTypeErr, ok := errors[0].(InvalidIntervalValueTypeError)
	if !ok {
		t.Fatalf("expected first error to be InvalidIntervalValueTypeError, got=%T", errors[0])
	}
	if valueTypeErr.Metric != "ctr" {
		t.Fatalf("invalid metric wrong. expected=%q, got=%q", "ctr", valueTypeErr.Metric)
	}
	if valueTypeErr.Bound != "lower" {
		t.Fatalf("invalid bound wrong. expected=%q, got=%q", "lower", valueTypeErr.Bound)
	}
	if valueTypeErr.Literal != "0" {
		t.Fatalf("invalid literal wrong. expected=%q, got=%q", "0", valueTypeErr.Literal)
	}
	if valueTypeErr.Expected != "decimal" {
		t.Fatalf("invalid expected kind wrong. expected=%q, got=%q", "decimal", valueTypeErr.Expected)
	}
}

func TestParseProgramRejectsConditionWithoutBranch(t *testing.T) {
	errors := parseProgramExpectErrors(t, `ctr default (=1.00)`)

	if _, ok := errors[0].(UnexpectedPeekTokenError); !ok {
		t.Fatalf("expected first error to be UnexpectedPeekTokenError, got=%T", errors[0])
	}
}

func TestParseProgramRejectsTrailingPercentAfterSet(t *testing.T) {
	errors := parseProgramExpectErrors(t, `=10.00%`)

	if _, ok := errors[0].(UnexpectedTrailingTokenError); !ok {
		t.Fatalf("expected first error to be UnexpectedTrailingTokenError, got=%T", errors[0])
	}
}
