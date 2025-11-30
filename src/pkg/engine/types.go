// Package engine provides the core workflow execution engine.
package engine

import (
	"time"
)

// Event represents an incoming event from external applications.
// It follows a standardized format for consistent processing across workflows.
type Event struct {
	// Topic identifies the event type (e.g., "user.created", "order.completed")
	Topic string `json:"topic"`

	// Tenant identifies the source tenant/organization
	Tenant string `json:"tenant"`

	// Payload contains the main event data
	Payload map[string]interface{} `json:"payload"`

	// Context contains metadata (timestamps, user info, etc.)
	Context map[string]interface{} `json:"context"`
}

// Workflow defines a directed acyclic graph (DAG) of processing nodes.
type Workflow struct {
	// ID is the unique identifier for this workflow
	ID string `json:"id"`

	// Name is a human-readable name
	Name string `json:"name"`

	// Description explains the workflow's purpose
	Description string `json:"description"`

	// Nodes are the processing steps in the workflow
	Nodes []WorkflowNode `json:"nodes"`

	// Edges define the execution order and data flow
	Edges []WorkflowEdge `json:"edges"`

	// CreatedAt is the workflow creation timestamp
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is the last modification timestamp
	UpdatedAt time.Time `json:"updated_at"`
}

// WorkflowNode represents a single processing step in the workflow.
type WorkflowNode struct {
	// NodeID is the unique identifier within this workflow
	NodeID string `json:"id"`

	// PluginID references the plugin to execute (e.g., "transform.jsonmap")
	PluginID string `json:"plugin_id"`

	// Config contains plugin-specific configuration
	Config map[string]interface{} `json:"config"`
}

// ID returns the node ID, implementing dag.IDInterface
func (n *WorkflowNode) ID() string {
	return n.NodeID
}

// WorkflowEdge defines a dependency between two nodes.
type WorkflowEdge struct {
	// From is the source node ID
	From string `json:"from"`

	// To is the target node ID
	To string `json:"to"`
}

// ExecutionResult stores the result of a workflow execution.
type ExecutionResult struct {
	// ExecutionID is the unique identifier for this execution
	ExecutionID string `json:"execution_id"`

	// WorkflowID is the workflow that was executed
	WorkflowID string `json:"workflow_id"`

	// Status is "running", "completed", or "failed"
	Status string `json:"status"`

	// StartedAt is when execution began
	StartedAt time.Time `json:"started_at"`

	// CompletedAt is when execution finished (nil if still running)
	CompletedAt *time.Time `json:"completed_at,omitempty"`

	// Error contains error details if Status is "failed"
	Error string `json:"error,omitempty"`

	// NodeResults stores the output of each node
	NodeResults map[string]NodeResult `json:"node_results"`
}

// NodeResult stores the result of a single node execution.
type NodeResult struct {
	// NodeID is the node that was executed
	NodeID string `json:"node_id"`

	// PluginID is the plugin that was used
	PluginID string `json:"plugin_id"`

	// Input is the data passed to the handler
	Input map[string]interface{} `json:"input"`

	// Output is the data returned from the handler
	Output map[string]interface{} `json:"output"`

	// Error contains error details if the node failed
	Error string `json:"error,omitempty"`

	// Duration is how long the node took to execute
	Duration time.Duration `json:"duration"`
}
