package ast

import (
	"encoding/json"
	"testing"

	"github.com/LittleAksMax/bidscript/token"
)

func TestMarshalJSON(t *testing.T) {
	program := &Program{
		Statement: &ConditionStatement{
			Token:  token.Token{Type: token.CTR, Literal: "ctr"},
			Metric: &MetricRef{Token: token.Token{Type: token.CTR, Literal: "ctr"}, Name: "ctr"},
			Branches: []*Branch{
				{
					Token: token.Token{Type: token.LBRACKET, Literal: "["},
					Interval: &Interval{
						Token: token.Token{Type: token.LBRACKET, Literal: "["},
						Lower: &UnboundedLiteral{Token: token.Token{Type: token.UNDERSCORE, Literal: "_"}},
						Upper: &DecimalLiteral{Token: token.Token{Type: token.DECIMAL, Literal: "0.50"}, Value: 0.50},
					},
					Node: &TerminalStatement{
						Token:      token.Token{Type: token.ADD, Literal: "+"},
						Operator:   token.ADD,
						Value:      &DecimalLiteral{Token: token.Token{Type: token.DECIMAL, Literal: "2.50"}, Value: 2.50},
						Percentage: true,
					},
				},
			},
			Default: &TerminalStatement{
				Token:      token.Token{Type: token.SET, Literal: "="},
				Operator:   token.SET,
				Value:      &DecimalLiteral{Token: token.Token{Type: token.DECIMAL, Literal: "1.00"}, Value: 1.00},
				Percentage: false,
			},
		},
	}

	data, err := MarshalJSON(program)
	if err != nil {
		t.Fatalf("MarshalJSON returned error: %v", err)
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatalf("unmarshal of emitted JSON failed: %v", err)
	}

	if payload["node_type"] != "Program" {
		t.Fatalf("program node_type wrong. expected=%q, got=%v", "Program", payload["node_type"])
	}

	statement, ok := payload["statement"].(map[string]interface{})
	if !ok {
		t.Fatalf("statement payload wrong type. got=%T", payload["statement"])
	}
	if statement["node_type"] != "ConditionStatement" {
		t.Fatalf("statement node_type wrong. expected=%q, got=%v", "ConditionStatement", statement["node_type"])
	}

	metric, ok := statement["metric"].(map[string]interface{})
	if !ok {
		t.Fatalf("metric payload wrong type. got=%T", statement["metric"])
	}
	if metric["node_type"] != "MetricRef" {
		t.Fatalf("metric node_type wrong. expected=%q, got=%v", "MetricRef", metric["node_type"])
	}

	branches, ok := statement["branches"].([]interface{})
	if !ok || len(branches) != 1 {
		t.Fatalf("branches payload wrong. got=%T len=%d", statement["branches"], len(branches))
	}

	branch, ok := branches[0].(map[string]interface{})
	if !ok {
		t.Fatalf("branch payload wrong type. got=%T", branches[0])
	}
	if branch["node_type"] != "Branch" {
		t.Fatalf("branch node_type wrong. expected=%q, got=%v", "Branch", branch["node_type"])
	}

	interval, ok := branch["interval"].(map[string]interface{})
	if !ok {
		t.Fatalf("interval payload wrong type. got=%T", branch["interval"])
	}

	lower, ok := interval["lower"].(map[string]interface{})
	if !ok {
		t.Fatalf("interval lower payload wrong type. got=%T", interval["lower"])
	}
	if lower["node_type"] != "UnboundedLiteral" {
		t.Fatalf("interval lower node_type wrong. expected=%q, got=%v", "UnboundedLiteral", lower["node_type"])
	}

	defaultNode, ok := statement["default"].(map[string]interface{})
	if !ok {
		t.Fatalf("default payload wrong type. got=%T", statement["default"])
	}
	if defaultNode["node_type"] != "TerminalStatement" {
		t.Fatalf("default node_type wrong. expected=%q, got=%v", "TerminalStatement", defaultNode["node_type"])
	}
}

func TestMarshalJSONTerminalStatement(t *testing.T) {
	program := &Program{
		Statement: &TerminalStatement{
			Token:      token.Token{Type: token.SET, Literal: "="},
			Operator:   token.SET,
			Value:      &DecimalLiteral{Token: token.Token{Type: token.DECIMAL, Literal: "1.25"}, Value: 1.25},
			Percentage: false,
		},
	}

	data, err := MarshalJSON(program)
	if err != nil {
		t.Fatalf("MarshalJSON returned error: %v", err)
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatalf("unmarshal of emitted JSON failed: %v", err)
	}

	statement, ok := payload["statement"].(map[string]interface{})
	if !ok {
		t.Fatalf("statement payload wrong type. got=%T", payload["statement"])
	}
	if statement["node_type"] != "TerminalStatement" {
		t.Fatalf("statement node_type wrong. expected=%q, got=%v", "TerminalStatement", statement["node_type"])
	}
	if statement["operator"] != "=" {
		t.Fatalf("statement operator wrong. expected=%q, got=%v", "=", statement["operator"])
	}
	if statement["percentage"] != false {
		t.Fatalf("statement percentage wrong. expected=%t, got=%v", false, statement["percentage"])
	}
}
