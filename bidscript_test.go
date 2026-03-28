package bidscript

import (
	"context"
	"testing"
)

func TestRunTerminalProgram(t *testing.T) {
	result, err := Run(context.Background(), Program{Source: `+0.05%`}, nil)
	if err != nil {
		t.Fatalf("Run returned unexpected error: %v", err)
	}

	if result.Operator != OperatorAdd {
		t.Fatalf("operator mismatch. expected=%q, got=%q", OperatorAdd, result.Operator)
	}
	if result.Amount != 0.05 {
		t.Fatalf("amount mismatch. expected=%v, got=%v", 0.05, result.Amount)
	}
	if !result.Percentage {
		t.Fatal("expected percentage result")
	}
}

func TestRunConditionProgramUsesMetrics(t *testing.T) {
	script := Program{Source: `ctr [0.00, 0.50](=1.25) default (=0.75)`}
	metrics := &Metrics{CTR: 0.40}

	result, err := Run(context.Background(), script, metrics)
	if err != nil {
		t.Fatalf("Run returned unexpected error: %v", err)
	}

	if result.Operator != OperatorEq {
		t.Fatalf("operator mismatch. expected=%q, got=%q", OperatorEq, result.Operator)
	}
	if result.Amount != 1.25 {
		t.Fatalf("amount mismatch. expected=%v, got=%v", 1.25, result.Amount)
	}
	if result.Percentage {
		t.Fatal("expected absolute result")
	}
}

func TestRunConditionProgramReturnsNoopWhenNoBranchMatches(t *testing.T) {
	script := Program{Source: `ctr [1.00, 2.00](=1.25)`}
	metrics := &Metrics{CTR: 0.40}

	result, err := Run(context.Background(), script, metrics)
	if err != nil {
		t.Fatalf("Run returned unexpected error: %v", err)
	}

	if result.Operator != OperatorAdd {
		t.Fatalf("operator mismatch. expected=%q, got=%q", OperatorAdd, result.Operator)
	}
	if result.Amount != 0 {
		t.Fatalf("amount mismatch. expected=%v, got=%v", 0.0, result.Amount)
	}
	if result.Percentage {
		t.Fatal("expected absolute no-op result")
	}
}

func TestMetricValueKindFor(t *testing.T) {
	decimalKind, ok := MetricValueKindFor("spend")
	if !ok {
		t.Fatal("expected spend to be a known metric")
	}
	if decimalKind != MetricValueKindDecimal {
		t.Fatalf("metric kind mismatch. expected=%q, got=%q", MetricValueKindDecimal, decimalKind)
	}

	integerKind, ok := MetricValueKindFor("clicks")
	if !ok {
		t.Fatal("expected clicks to be a known metric")
	}
	if integerKind != MetricValueKindInteger {
		t.Fatalf("metric kind mismatch. expected=%q, got=%q", MetricValueKindInteger, integerKind)
	}

	if _, ok := MetricValueKindFor("default"); ok {
		t.Fatal("default should not be treated as a metric kind")
	}
	if _, ok := MetricValueKindFor("not-a-metric"); ok {
		t.Fatal("unknown names should not be treated as metric kinds")
	}
}

func TestRunReturnsParseErrors(t *testing.T) {
	_, err := Run(context.Background(), Program{Source: `ctr default (=1.00)`}, nil)
	if err == nil {
		t.Fatal("expected Run to return a parse error")
	}

	if _, ok := err.(ParseErrors); !ok {
		t.Fatalf("expected ParseErrors, got=%T", err)
	}
}
