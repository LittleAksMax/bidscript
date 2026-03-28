package evaluator

import (
	"strings"
	"testing"

	"github.com/LittleAksMax/bidscript/ast"
	"github.com/LittleAksMax/bidscript/token"
)

func TestEvalTerminalStatements(t *testing.T) {
	tests := []struct {
		name      string
		statement *ast.TerminalStatement
		expected  Result
	}{
		{
			name: "set decimal amount",
			statement: &ast.TerminalStatement{
				Token:    token.Token{Type: token.SET, Literal: "="},
				Operator: token.SET,
				Value: &ast.DecimalLiteral{
					Token: token.Token{Type: token.DECIMAL, Literal: "0.10"},
					Value: 0.10,
				},
			},
			expected: Result{
				Operator: OperatorEq,
				Amount:   0.10,
			},
		},
		{
			name: "add percentage amount",
			statement: &ast.TerminalStatement{
				Token:      token.Token{Type: token.ADD, Literal: "+"},
				Operator:   token.ADD,
				Percentage: true,
				Value: &ast.DecimalLiteral{
					Token: token.Token{Type: token.DECIMAL, Literal: "0.02"},
					Value: 0.02,
				},
			},
			expected: Result{
				Operator:   OperatorAdd,
				Amount:     0.02,
				Percentage: true,
			},
		},
		{
			name: "subtract integer amount",
			statement: &ast.TerminalStatement{
				Token:    token.Token{Type: token.SUB, Literal: "-"},
				Operator: token.SUB,
				Value: &ast.IntegerLiteral{
					Token: token.Token{Type: token.INTEGER, Literal: "1"},
					Value: 1,
				},
			},
			expected: Result{
				Operator: OperatorSub,
				Amount:   1,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := evalStatement(tt.statement, nil)
			if err != nil {
				t.Fatalf("evalStatement returned unexpected error: %v", err)
			}

			assertResultEqual(t, got, tt.expected)
		})
	}
}

func TestEvalTerminalStatementRejectsInvalidPercentageSet(t *testing.T) {
	statement := &ast.TerminalStatement{
		Token:      token.Token{Type: token.SET, Literal: "="},
		Operator:   token.SET,
		Percentage: true,
		Value: &ast.DecimalLiteral{
			Token: token.Token{Type: token.DECIMAL, Literal: "1.00"},
			Value: 1.00,
		},
	}

	if _, err := evalStatement(statement, nil); err == nil {
		t.Fatal("expected evalStatement to reject percentage-based set terminal")
	}
}

func TestEvalExpressionMetricRefUsesMetrics(t *testing.T) {
	metrics := &Metrics{Clicks: 42}

	got, err := evalExpression(&ast.MetricRef{
		Token: token.Token{Type: token.CLICKS, Literal: "clicks"},
		Name:  "clicks",
	}, metrics)
	if err != nil {
		t.Fatalf("evalExpression returned unexpected error: %v", err)
	}
	if got != 42 {
		t.Fatalf("metric value mismatch. expected=%v, got=%v", 42.0, got)
	}
}

func TestEvalConditionStatementUsesMetrics(t *testing.T) {
	metrics := &Metrics{CTR: 0.40}

	statement := &ast.ConditionStatement{
		Metric: &ast.MetricRef{
			Token: token.Token{Type: token.CTR, Literal: "ctr"},
			Name:  "ctr",
		},
		Branches: []*ast.Branch{
			{
				Interval: &ast.Interval{
					Lower: &ast.IntegerLiteral{
						Token: token.Token{Type: token.INTEGER, Literal: "0"},
						Value: 0,
					},
					Upper: &ast.DecimalLiteral{
						Token: token.Token{Type: token.DECIMAL, Literal: "0.50"},
						Value: 0.50,
					},
				},
				Node: &ast.TerminalStatement{
					Token:    token.Token{Type: token.SET, Literal: "="},
					Operator: token.SET,
					Value: &ast.DecimalLiteral{
						Token: token.Token{Type: token.DECIMAL, Literal: "1.25"},
						Value: 1.25,
					},
				},
			},
		},
		Default: &ast.TerminalStatement{
			Token:    token.Token{Type: token.SET, Literal: "="},
			Operator: token.SET,
			Value: &ast.DecimalLiteral{
				Token: token.Token{Type: token.DECIMAL, Literal: "0.75"},
				Value: 0.75,
			},
		},
	}

	got, err := evalStatement(statement, metrics)
	if err != nil {
		t.Fatalf("evalStatement returned unexpected error: %v", err)
	}

	assertResultEqual(t, got, Result{
		Operator: OperatorEq,
		Amount:   1.25,
	})
}

func TestEvalMetricRefRequiresMetrics(t *testing.T) {
	_, err := evalExpression(&ast.MetricRef{
		Token: token.Token{Type: token.SPEND, Literal: "spend"},
		Name:  "spend",
	}, nil)
	if err == nil {
		t.Fatal("expected evalExpression to require metrics for metric refs")
	}
}

func TestEvalConditionStatementReturnsNoopWhenNoBranchMatches(t *testing.T) {
	statement := &ast.ConditionStatement{
		Metric: &ast.MetricRef{
			Token: token.Token{Type: token.CTR, Literal: "ctr"},
			Name:  "ctr",
		},
		Branches: []*ast.Branch{
			{
				Interval: &ast.Interval{
					Lower: &ast.IntegerLiteral{
						Token: token.Token{Type: token.INTEGER, Literal: "1"},
						Value: 1,
					},
					Upper: &ast.IntegerLiteral{
						Token: token.Token{Type: token.INTEGER, Literal: "2"},
						Value: 2,
					},
				},
				Node: &ast.TerminalStatement{
					Token:    token.Token{Type: token.SET, Literal: "="},
					Operator: token.SET,
					Value: &ast.DecimalLiteral{
						Token: token.Token{Type: token.DECIMAL, Literal: "1.25"},
						Value: 1.25,
					},
				},
			},
		},
	}

	got, err := evalStatement(statement, &Metrics{CTR: 0.5})
	if err != nil {
		t.Fatalf("evalStatement returned unexpected error: %v", err)
	}

	assertResultEqual(t, got, Result{
		Operator: OperatorAdd,
		Amount:   0,
	})
}

func TestEvalConditionStatementReturnsNoopWhenNestedConditionFallsThrough(t *testing.T) {
	statement := &ast.ConditionStatement{
		Metric: &ast.MetricRef{
			Token: token.Token{Type: token.CTR, Literal: "ctr"},
			Name:  "ctr",
		},
		Branches: []*ast.Branch{
			{
				Interval: &ast.Interval{
					Lower: &ast.IntegerLiteral{
						Token: token.Token{Type: token.INTEGER, Literal: "0"},
						Value: 0,
					},
					Upper: &ast.IntegerLiteral{
						Token: token.Token{Type: token.INTEGER, Literal: "1"},
						Value: 1,
					},
				},
				Node: &ast.ConditionStatement{
					Metric: &ast.MetricRef{
						Token: token.Token{Type: token.ACOS, Literal: "acos"},
						Name:  "acos",
					},
					Branches: []*ast.Branch{
						{
							Interval: &ast.Interval{
								Lower: &ast.IntegerLiteral{
									Token: token.Token{Type: token.INTEGER, Literal: "2"},
									Value: 2,
								},
								Upper: &ast.IntegerLiteral{
									Token: token.Token{Type: token.INTEGER, Literal: "3"},
									Value: 3,
								},
							},
							Node: &ast.TerminalStatement{
								Token:    token.Token{Type: token.SUB, Literal: "-"},
								Operator: token.SUB,
								Value: &ast.DecimalLiteral{
									Token: token.Token{Type: token.DECIMAL, Literal: "0.10"},
									Value: 0.10,
								},
							},
						},
					},
				},
			},
		},
	}

	got, err := evalStatement(statement, &Metrics{CTR: 0.5, ACoS: 1.0})
	if err != nil {
		t.Fatalf("evalStatement returned unexpected error: %v", err)
	}

	assertResultEqual(t, got, Result{
		Operator: OperatorAdd,
		Amount:   0,
	})
}

func TestEvalConditionStatementRejectsInvalidIntervalBounds(t *testing.T) {
	statement := &ast.ConditionStatement{
		Metric: &ast.MetricRef{
			Token: token.Token{Type: token.CTR, Literal: "ctr"},
			Name:  "ctr",
		},
		Branches: []*ast.Branch{
			{
				Interval: &ast.Interval{
					Lower: &ast.IntegerLiteral{
						Token: token.Token{Type: token.INTEGER, Literal: "2"},
						Value: 2,
					},
					Upper: &ast.IntegerLiteral{
						Token: token.Token{Type: token.INTEGER, Literal: "1"},
						Value: 1,
					},
				},
				Node: &ast.TerminalStatement{
					Token:    token.Token{Type: token.SET, Literal: "="},
					Operator: token.SET,
					Value: &ast.DecimalLiteral{
						Token: token.Token{Type: token.DECIMAL, Literal: "1.00"},
						Value: 1.00,
					},
				},
			},
		},
	}

	_, err := evalStatement(statement, &Metrics{CTR: 1.5})
	if err == nil {
		t.Fatal("expected evalStatement to reject invalid interval bounds")
	}
	if !strings.Contains(err.Error(), "invalid interval") {
		t.Fatalf("expected invalid interval error, got=%v", err)
	}
}

func assertResultEqual(t *testing.T, got, expected Result) {
	t.Helper()

	if got.Operator != expected.Operator {
		t.Fatalf("operator mismatch. expected=%q, got=%q", expected.Operator, got.Operator)
	}
	if got.Amount != expected.Amount {
		t.Fatalf("amount mismatch. expected=%v, got=%v", expected.Amount, got.Amount)
	}
	if got.Percentage != expected.Percentage {
		t.Fatalf("percentage mismatch. expected=%t, got=%t", expected.Percentage, got.Percentage)
	}
}
