package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/t-kawata/wfhub/pkg/engine"
)

// JSONMap is a custom type for storing map[string]interface{} as JSON in MySQL
type JSONMap map[string]interface{}

// Scan implements sql.Scanner interface
func (j *JSONMap) Scan(value interface{}) error {
	if value == nil {
		*j = make(JSONMap)
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to unmarshal JSON value: %v", value)
	}

	var result map[string]interface{}
	if err := json.Unmarshal(bytes, &result); err != nil {
		return err
	}

	*j = result
	return nil
}

// Value implements driver.Valuer interface
func (j JSONMap) Value() (driver.Value, error) {
	if j == nil {
		return json.Marshal(make(map[string]interface{}))
	}
	return json.Marshal(j)
}

// JSONNodeArray is a custom type for storing []engine.WorkflowNode as JSON
type JSONNodeArray []engine.WorkflowNode

// Scan implements sql.Scanner interface
func (j *JSONNodeArray) Scan(value interface{}) error {
	if value == nil {
		*j = []engine.WorkflowNode{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to unmarshal JSON value: %v", value)
	}

	var result []engine.WorkflowNode
	if err := json.Unmarshal(bytes, &result); err != nil {
		return err
	}

	*j = result
	return nil
}

// Value implements driver.Valuer interface
func (j JSONNodeArray) Value() (driver.Value, error) {
	if j == nil {
		return json.Marshal([]engine.WorkflowNode{})
	}
	return json.Marshal(j)
}

// JSONEdgeArray is a custom type for storing []engine.WorkflowEdge as JSON
type JSONEdgeArray []engine.WorkflowEdge

// Scan implements sql.Scanner interface
func (j *JSONEdgeArray) Scan(value interface{}) error {
	if value == nil {
		*j = []engine.WorkflowEdge{}
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		return fmt.Errorf("failed to unmarshal JSON value: %v", value)
	}

	var result []engine.WorkflowEdge
	if err := json.Unmarshal(bytes, &result); err != nil {
		return err
	}

	*j = result
	return nil
}

// Value implements driver.Valuer interface
func (j JSONEdgeArray) Value() (driver.Value, error) {
	if j == nil {
		return json.Marshal([]engine.WorkflowEdge{})
	}
	return json.Marshal(j)
}

// WorkflowModel is the GORM model for workflows table
type WorkflowModel struct {
	ID          string        `gorm:"column:id;primaryKey"`
	Name        string        `gorm:"column:name;not null"`
	Description string        `gorm:"column:description"`
	NodesJSON   JSONNodeArray `gorm:"column:nodes_json;type:json;not null"`
	EdgesJSON   JSONEdgeArray `gorm:"column:edges_json;type:json;not null"`
	CreatedAt   time.Time     `gorm:"column:created_at;not null"`
	UpdatedAt   time.Time     `gorm:"column:updated_at;not null"`
}

// TableName specifies the table name for GORM
func (WorkflowModel) TableName() string {
	return "workflows"
}

// ToWorkflow converts WorkflowModel to engine.Workflow
func (wm *WorkflowModel) ToWorkflow() *engine.Workflow {
	return &engine.Workflow{
		ID:          wm.ID,
		Name:        wm.Name,
		Description: wm.Description,
		Nodes:       []engine.WorkflowNode(wm.NodesJSON),
		Edges:       []engine.WorkflowEdge(wm.EdgesJSON),
		CreatedAt:   wm.CreatedAt,
		UpdatedAt:   wm.UpdatedAt,
	}
}

// FromWorkflow converts engine.Workflow to WorkflowModel
func (wm *WorkflowModel) FromWorkflow(wf *engine.Workflow) {
	wm.ID = wf.ID
	wm.Name = wf.Name
	wm.Description = wf.Description
	wm.NodesJSON = JSONNodeArray(wf.Nodes)
	wm.EdgesJSON = JSONEdgeArray(wf.Edges)
	wm.CreatedAt = wf.CreatedAt
	wm.UpdatedAt = wf.UpdatedAt
}

// ExecutionModel is the GORM model for executions table
type ExecutionModel struct {
	ExecutionID string     `gorm:"column:execution_id;primaryKey"`
	WorkflowID  string     `gorm:"column:workflow_id;not null;index"`
	Status      string     `gorm:"column:status;not null;index"`
	StartedAt   time.Time  `gorm:"column:started_at;not null;index"`
	CompletedAt *time.Time `gorm:"column:completed_at"`
	Error       string     `gorm:"column:error;type:text"`
	CreatedAt   time.Time  `gorm:"column:created_at;not null"`

	// Relationship
	NodeResults []NodeResultModel `gorm:"foreignKey:ExecutionID;references:ExecutionID"`
}

// TableName specifies the table name for GORM
func (ExecutionModel) TableName() string {
	return "executions"
}

// ToExecutionResult converts ExecutionModel to engine.ExecutionResult
func (em *ExecutionModel) ToExecutionResult() *engine.ExecutionResult {
	nodeResults := make(map[string]engine.NodeResult)
	for _, nr := range em.NodeResults {
		nodeResults[nr.NodeID] = engine.NodeResult{
			NodeID:   nr.NodeID,
			PluginID: nr.PluginID,
			Input:    map[string]interface{}(nr.InputJSON),
			Output:   map[string]interface{}(nr.OutputJSON),
			Error:    nr.Error,
			Duration: time.Duration(nr.DurationMs) * time.Millisecond,
		}
	}

	return &engine.ExecutionResult{
		ExecutionID: em.ExecutionID,
		WorkflowID:  em.WorkflowID,
		Status:      em.Status,
		StartedAt:   em.StartedAt,
		CompletedAt: em.CompletedAt,
		Error:       em.Error,
		NodeResults: nodeResults,
	}
}

// FromExecutionResult converts engine.ExecutionResult to ExecutionModel
func (em *ExecutionModel) FromExecutionResult(result *engine.ExecutionResult) {
	em.ExecutionID = result.ExecutionID
	em.WorkflowID = result.WorkflowID
	em.Status = result.Status
	em.StartedAt = result.StartedAt
	em.CompletedAt = result.CompletedAt
	em.Error = result.Error
	em.CreatedAt = time.Now()

	em.NodeResults = make([]NodeResultModel, 0, len(result.NodeResults))
	for _, nr := range result.NodeResults {
		nrModel := NodeResultModel{
			ExecutionID: result.ExecutionID,
			NodeID:      nr.NodeID,
			PluginID:    nr.PluginID,
			InputJSON:   JSONMap(nr.Input),
			OutputJSON:  JSONMap(nr.Output),
			Error:       nr.Error,
			DurationMs:  int64(nr.Duration.Milliseconds()),
		}
		em.NodeResults = append(em.NodeResults, nrModel)
	}
}

// NodeResultModel is the GORM model for node_results table
type NodeResultModel struct {
	ID          int64     `gorm:"column:id;primaryKey;autoIncrement"`
	ExecutionID string    `gorm:"column:execution_id;not null;index"`
	NodeID      string    `gorm:"column:node_id;not null;index"`
	PluginID    string    `gorm:"column:plugin_id;not null"`
	InputJSON   JSONMap   `gorm:"column:input_json;type:json;not null"`
	OutputJSON  JSONMap   `gorm:"column:output_json;type:json"`
	Error       string    `gorm:"column:error;type:text"`
	DurationMs  int64     `gorm:"column:duration_ms;not null"`
	CreatedAt   time.Time `gorm:"column:created_at;not null"`
}

// TableName specifies the table name for GORM
func (NodeResultModel) TableName() string {
	return "node_results"
}
