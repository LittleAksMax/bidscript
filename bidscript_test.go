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
	script := Program{Source: `ctr [0, 0.50](=1.25) default (=0.75)`}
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

func TestRunReturnsParseErrors(t *testing.T) {
	_, err := Run(context.Background(), Program{Source: `ctr default (=1.00)`}, nil)
	if err == nil {
		t.Fatal("expected Run to return a parse error")
	}

	if _, ok := err.(ParseErrors); !ok {
		t.Fatalf("expected ParseErrors, got=%T", err)
	}
}
