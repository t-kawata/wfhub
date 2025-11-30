// Package store provides data persistence interfaces and implementations.
package store

import (
	"github.com/t-kawata/wfhub/pkg/engine"
)

// WorkflowStore manages workflow definitions.
type WorkflowStore interface {
	// Save stores or updates a workflow
	Save(wf *engine.Workflow) error

	// Get retrieves a workflow by ID
	Get(id string) (*engine.Workflow, error)

	// Delete removes a workflow
	Delete(id string) error

	// List returns all workflows
	List() ([]*engine.Workflow, error)
}

// ExecutionStore manages execution history.
type ExecutionStore interface {
	// Save stores an execution result
	Save(result *engine.ExecutionResult) error

	// Get retrieves an execution result by ID
	Get(id string) (*engine.ExecutionResult, error)

	// ListByWorkflow returns all executions for a workflow
	ListByWorkflow(workflowID string) ([]*engine.ExecutionResult, error)
}
