package ast

import (
	"encoding/json"
	"fmt"
	"os"
)

type jsonProgram struct {
	NodeType  string      `json:"node_type"`
	Statement interface{} `json:"statement"`
}

type jsonConditionStatement struct {
	NodeType string       `json:"node_type"`
	Token    string       `json:"token"`
	Metric   interface{}  `json:"metric"`
	Branches []jsonBranch `json:"branches"`
	Default  interface{}  `json:"default,omitempty"`
}

type jsonTerminalStatement struct {
	NodeType   string      `json:"node_type"`
	Token      string      `json:"token"`
	Operator   string      `json:"operator"`
	Value      interface{} `json:"value"`
	Percentage bool        `json:"percentage"`
}

type jsonBranch struct {
	NodeType string       `json:"node_type"`
	Token    string       `json:"token"`
	Interval jsonInterval `json:"interval"`
	Node     interface{}  `json:"node"`
}

type jsonInterval struct {
	NodeType string      `json:"node_type"`
	Token    string      `json:"token"`
	Lower    interface{} `json:"lower"`
	Upper    interface{} `json:"upper"`
}

type jsonMetricRef struct {
	NodeType string `json:"node_type"`
	Token    string `json:"token"`
	Name     string `json:"name"`
}

type jsonIntegerLiteral struct {
	NodeType string `json:"node_type"`
	Token    string `json:"token"`
	Value    int64  `json:"value"`
}

type jsonDecimalLiteral struct {
	NodeType string  `json:"node_type"`
	Token    string  `json:"token"`
	Value    float64 `json:"value"`
}

type jsonUnboundedLiteral struct {
	NodeType string `json:"node_type"`
	Token    string `json:"token"`
}

func WriteJSONToFile(program *Program, path string) error {
	data, err := MarshalJSON(program)
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0o644)
}

func MarshalJSON(program *Program) ([]byte, error) {
	if program == nil {
		return nil, fmt.Errorf("program cannot be nil")
	}

	payload, err := toJSONProgram(program)
	if err != nil {
		return nil, err
	}

	return json.MarshalIndent(payload, "", "  ")
}

func toJSONProgram(program *Program) (jsonProgram, error) {
	statement, err := toJSONStatement(program.Statement)
	if err != nil {
		return jsonProgram{}, err
	}

	return jsonProgram{
		NodeType:  "Program",
		Statement: statement,
	}, nil
}

func toJSONStatement(statement Statement) (interface{}, error) {
	switch node := statement.(type) {
	case *ConditionStatement:
		metric, err := toJSONExpression(node.Metric)
		if err != nil {
			return nil, err
		}

		branches := make([]jsonBranch, 0, len(node.Branches))
		for _, branch := range node.Branches {
			jsonBranchNode, err := toJSONBranch(branch)
			if err != nil {
				return nil, err
			}
			branches = append(branches, jsonBranchNode)
		}

		payload := jsonConditionStatement{
			NodeType: "ConditionStatement",
			Token:    node.Token.Literal,
			Metric:   metric,
			Branches: branches,
		}

		if node.Default != nil {
			defaultNode, err := toJSONStatement(node.Default)
			if err != nil {
				return nil, err
			}
			payload.Default = defaultNode
		}

		return payload, nil
	case *TerminalStatement:
		value, err := toJSONExpression(node.Value)
		if err != nil {
			return nil, err
		}

		return jsonTerminalStatement{
			NodeType:   "TerminalStatement",
			Token:      node.Token.Literal,
			Operator:   string(node.Operator),
			Value:      value,
			Percentage: node.Percentage,
		}, nil
	case nil:
		return nil, fmt.Errorf("statement cannot be nil")
	default:
		return nil, fmt.Errorf("unsupported statement type %T", statement)
	}
}

func toJSONBranch(branch *Branch) (jsonBranch, error) {
	if branch == nil {
		return jsonBranch{}, fmt.Errorf("branch cannot be nil")
	}

	interval, err := toJSONInterval(branch.Interval)
	if err != nil {
		return jsonBranch{}, err
	}

	node, err := toJSONStatement(branch.Node)
	if err != nil {
		return jsonBranch{}, err
	}

	return jsonBranch{
		NodeType: "Branch",
		Token:    branch.Token.Literal,
		Interval: interval,
		Node:     node,
	}, nil
}

func toJSONInterval(interval *Interval) (jsonInterval, error) {
	if interval == nil {
		return jsonInterval{}, fmt.Errorf("interval cannot be nil")
	}

	lower, err := toJSONExpression(interval.Lower)
	if err != nil {
		return jsonInterval{}, err
	}
	upper, err := toJSONExpression(interval.Upper)
	if err != nil {
		return jsonInterval{}, err
	}

	return jsonInterval{
		NodeType: "Interval",
		Token:    interval.Token.Literal,
		Lower:    lower,
		Upper:    upper,
	}, nil
}

func toJSONExpression(expression Expression) (interface{}, error) {
	switch node := expression.(type) {
	case *MetricRef:
		return jsonMetricRef{
			NodeType: "MetricRef",
			Token:    node.Token.Literal,
			Name:     node.Name,
		}, nil
	case *IntegerLiteral:
		return jsonIntegerLiteral{
			NodeType: "IntegerLiteral",
			Token:    node.Token.Literal,
			Value:    node.Value,
		}, nil
	case *DecimalLiteral:
		return jsonDecimalLiteral{
			NodeType: "DecimalLiteral",
			Token:    node.Token.Literal,
			Value:    node.Value,
		}, nil
	case *UnboundedLiteral:
		return jsonUnboundedLiteral{
			NodeType: "UnboundedLiteral",
			Token:    node.Token.Literal,
		}, nil
	case nil:
		return nil, fmt.Errorf("expression cannot be nil")
	default:
		return nil, fmt.Errorf("unsupported expression type %T", expression)
	}
}
