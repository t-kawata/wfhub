// Package sender provides plugins for sending data to external services.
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

type SlackInput struct {
	WebhookURL string `zog:"webhook_url"`
	Text       string `zog:"text"`
}

type SlackOutput struct {
	Status string `zog:"status"`
}

func init() {
	inputSchema := z.Struct(z.Schema{
		"webhook_url": z.String().Required(),
		"text":        z.String().Required(),
	})

	outputSchema := z.Struct(z.Schema{
		"status": z.String().Required(),
	})

	plugin.Register(&plugin.Plugin{
		ID:            "sender.slack",
		Description:   "Sends a message to Slack via webhook",
		InputSchema:   inputSchema,
		OutputSchema:  outputSchema,
		InputFactory:  func() interface{} { return &SlackInput{} },
		OutputFactory: func() interface{} { return &SlackOutput{} },
		Handler:       handleSlack,
	})
}

func handleSlack(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error) {
	webhookURL, ok := input["webhook_url"].(string)
	if !ok {
		return nil, fmt.Errorf("webhook_url must be a string")
	}

	text, ok := input["text"].(string)
	if !ok {
		return nil, fmt.Errorf("text must be a string")
	}

	// Prepare Slack message
	payload := map[string]interface{}{
		"text": text,
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal payload: %w", err)
	}

	// Send HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", webhookURL, bytes.NewReader(payloadBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("slack API returned status %d", resp.StatusCode)
	}

	return map[string]interface{}{
		"status": "sent",
	}, nil
}
