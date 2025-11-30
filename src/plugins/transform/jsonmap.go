// Package transform provides data transformation plugins.
package transform

import (
	"context"
	"fmt"

	"github.com/t-kawata/wfhub/pkg/plugin"
)

func init() {
	// Register plugin
	// InputSchema and OutputSchema are nil because we handle validation manually
	// since zog doesn't support map/any types.
	plugin.Register(&plugin.Plugin{
		ID:            "transform.jsonmap",
		Description:   "Renames fields in a JSON object according to a mapping",
		InputSchema:   nil,
		OutputSchema:  nil,
		InputFactory:  nil,
		OutputFactory: nil,
		Handler:       handleJSONMap,
	})
}

func handleJSONMap(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
	// Extract fields manually
	mappingRaw, ok := input["mapping"].(map[string]interface{})
	if !ok {
		// Try to see if it's already map[string]string
		if m, ok := input["mapping"].(map[string]string); ok {
			stringMapping := make(map[string]string)
			for k, v := range m {
				stringMapping[k] = v
			}
			return processData(input, stringMapping)
		}
		return nil, fmt.Errorf("mapping must be a map")
	}

	// Convert mapping to string map
	stringMapping := make(map[string]string)
	for k, v := range mappingRaw {
		vStr, ok := v.(string)
		if !ok {
			return nil, fmt.Errorf("mapping values must be strings")
		}
		stringMapping[k] = vStr
	}

	return processData(input, stringMapping)
}

func processData(input map[string]interface{}, stringMapping map[string]string) (map[string]interface{}, error) {
	data, ok := input["data"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("data must be a map")
	}

	// Apply mapping
	result := make(map[string]interface{})
	for oldKey, value := range data {
		newKey, exists := stringMapping[oldKey]
		if exists {
			result[newKey] = value
		} else {
			// Keep unmapped fields as-is
			result[oldKey] = value
		}
	}

	return map[string]interface{}{
		"result": result,
	}, nil
}
