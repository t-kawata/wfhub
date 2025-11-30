package sender

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	z "github.com/Oudwins/zog"
	"github.com/t-kawata/wfhub/pkg/plugin"
)

type WebhookInput struct {
	URL    string `zog:"url"`
	Method string `zog:"method"`
	// Headers and Body are omitted from validation as they are complex types
}

type WebhookOutput struct {
	StatusCode int    `zog:"status_code"`
	Status     string `zog:"status"`
}

func init() {
	inputSchema := z.Struct(z.Schema{
		"url":    z.String().Required(),
		"method": z.String().Required(),
		// "headers" and "body" omitted from schema
	})

	outputSchema := z.Struct(z.Schema{
		"status_code": z.Int().Required(),
		"status":      z.String().Required(),
	})

	plugin.Register(&plugin.Plugin{
		ID:            "sender.webhook",
		Description:   "Sends an HTTP request to any URL",
		InputSchema:   inputSchema,
		OutputSchema:  outputSchema,
		InputFactory:  func() interface{} { return &WebhookInput{} },
		OutputFactory: func() interface{} { return &WebhookOutput{} },
		Handler:       handleWebhook,
	})
}

func handleWebhook(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
	url, ok := input["url"].(string)
	if !ok {
		return nil, fmt.Errorf("url must be a string")
	}

	method, ok := input["method"].(string)
	if !ok {
		return nil, fmt.Errorf("method must be a string")
	}

	// Prepare body
	var bodyBytes []byte
	if body, exists := input["body"]; exists && body != nil {
		var err error
		bodyBytes, err = json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal body: %w", err)
		}
	}

	// Create request
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(bodyBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	if headers, exists := input["headers"]; exists {
		if headerMap, ok := headers.(map[string]interface{}); ok {
			for k, v := range headerMap {
				if vStr, ok := v.(string); ok {
					req.Header.Set(k, vStr)
				}
			}
		}
	}

	// Default content type for JSON body
	if len(bodyBytes) > 0 && req.Header.Get("Content-Type") == "" {
		req.Header.Set("Content-Type", "application/json")
	}

	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	return map[string]interface{}{
		"status_code": resp.StatusCode,
		"status":      "sent",
	}, nil
}
