// Package plugin provides the plugin system for extending workflow functionality.
package plugin

import (
	"context"

	z "github.com/Oudwins/zog"
)

// HandlerFunc is the function signature for plugin handlers.
// It receives a context (for cancellation/timeout) and input data,
// and returns output data or an error.
type HandlerFunc func(ctx context.Context, input map[string]interface{}) (map[string]interface{}, error)

// SchemaValidator defines the interface for Zog schemas.
type SchemaValidator interface {
	Parse(data any, destPtr any, options ...z.ParsingOption) z.ZogErrMap
}

// Plugin defines a reusable processing component.
// Each plugin must provide input/output schemas and a handler function.
type Plugin struct {
	// ID is the unique identifier (e.g., "transform.jsonmap")
	ID string

	// Description explains what the plugin does
	Description string

	// InputSchema validates the handler's input data
	InputSchema SchemaValidator

	// InputFactory returns a pointer to a new input struct instance
	InputFactory func() interface{}

	// OutputSchema validates the handler's output data
	OutputSchema SchemaValidator

	// OutputFactory returns a pointer to a new output struct instance
	OutputFactory func() interface{}

	// Handler is the function that performs the actual work
	Handler HandlerFunc
}
