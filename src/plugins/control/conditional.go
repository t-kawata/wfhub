// Package control provides workflow control flow plugins.
package control

import (
	"context"
	"fmt"

	z "github.com/Oudwins/zog"
	"github.com/t-kawata/wfhub/pkg/plugin"
)

type ConditionalInput struct {
	Condition bool `zog:"condition"`
	// TrueOutput and FalseOutput omitted
}

type ConditionalOutput struct {
	// Result omitted
}

func init() {
	inputSchema := z.Struct(z.Schema{
		"condition": z.Bool().Required(),
		// "true_output" and "false_output" omitted
	})

	outputSchema := z.Struct(z.Schema{
		// "result" omitted
	})

	plugin.Register(&plugin.Plugin{
		ID:            "control.conditional",
		Description:   "Returns different outputs based on a boolean condition",
		InputSchema:   inputSchema,
		OutputSchema:  outputSchema,
		InputFactory:  func() interface{} { return &ConditionalInput{} },
		OutputFactory: func() interface{} { return &ConditionalOutput{} },
		Handler:       handleConditional,
	})
}

func handleConditional(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
	condition, ok := input["condition"].(bool)
	if !ok {
		return nil, fmt.Errorf("condition must be a boolean")
	}

	trueOutput, hasTrueOutput := input["true_output"]
	falseOutput, hasFalseOutput := input["false_output"]

	if !hasTrueOutput || !hasFalseOutput {
		return nil, fmt.Errorf("both true_output and false_output are required")
	}

	var result interface{}
	if condition {
		result = trueOutput
	} else {
		result = falseOutput
	}

	return map[string]interface{}{
		"result": result,
	}, nil
}
