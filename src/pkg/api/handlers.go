// Package api provides HTTP handlers for the REST API.
package api

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/t-kawata/wfhub/pkg/engine"
	"github.com/t-kawata/wfhub/pkg/plugin"
	"github.com/t-kawata/wfhub/pkg/store"
)

// Handlers contains all HTTP request handlers.
type Handlers struct {
	store    *store.MySQLStore
	executor *engine.Executor
	logger   *slog.Logger
}

// NewHandlers creates a new Handlers instance.
func NewHandlers(s *store.MySQLStore, exec *engine.Executor, logger *slog.Logger) *Handlers {
	if logger == nil {
		logger = slog.Default()
	}

	return &Handlers{
		store:    s,
		executor: exec,
		logger:   logger,
	}
}

// RegisterWorkflow handles POST /api/workflows
func (h *Handlers) RegisterWorkflow(c *gin.Context) {
	var wf engine.Workflow
	if err := c.ShouldBindJSON(&wf); err != nil {
		h.logger.Error("failed to parse workflow JSON", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid request body",
			"details": err.Error(),
		})
		return
	}

	// Set timestamps
	now := time.Now()
	if wf.CreatedAt.IsZero() {
		wf.CreatedAt = now
	}
	wf.UpdatedAt = now

	// Validate workflow structure
	if wf.ID == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "workflow ID is required",
		})
		return
	}

	if len(wf.Nodes) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "workflow must have at least one node",
		})
		return
	}

	// Save to store
	if err := h.store.Save(&wf); err != nil {
		h.logger.Error("failed to save workflow", "workflow_id", wf.ID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to save workflow",
			"details": err.Error(),
		})
		return
	}

	h.logger.Info("workflow registered", "workflow_id", wf.ID, "workflow_name", wf.Name)

	c.JSON(http.StatusCreated, gin.H{
		"id":      wf.ID,
		"name":    wf.Name,
		"message": "workflow registered successfully",
	})
}

// GetWorkflow handles GET /api/workflows/:id
func (h *Handlers) GetWorkflow(c *gin.Context) {
	workflowID := c.Param("id")

	wf, err := h.store.Get(workflowID)
	if err != nil {
		h.logger.Warn("workflow not found", "workflow_id", workflowID)
		c.JSON(http.StatusNotFound, gin.H{
			"error": "workflow not found",
			"id":    workflowID,
		})
		return
	}

	c.JSON(http.StatusOK, wf)
}

// ListWorkflows handles GET /api/workflows
func (h *Handlers) ListWorkflows(c *gin.Context) {
	workflows, err := h.store.List()
	if err != nil {
		h.logger.Error("failed to list workflows", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error":   "failed to list workflows",
			"details": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"workflows": workflows,
		"count":     len(workflows),
	})
}

// ExecuteWorkflow handles POST /api/workflows/:id/execute
func (h *Handlers) ExecuteWorkflow(c *gin.Context) {
	workflowID := c.Param("id")

	// Get workflow
	wf, err := h.store.Get(workflowID)
	if err != nil {
		h.logger.Warn("workflow not found for execution", "workflow_id", workflowID)
		c.JSON(http.StatusNotFound, gin.H{
			"error": "workflow not found",
			"id":    workflowID,
		})
		return
	}

	// Parse event data
	var event engine.Event
	if err := c.ShouldBindJSON(&event); err != nil {
		h.logger.Error("failed to parse event JSON", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "invalid event payload",
			"details": err.Error(),
		})
		return
	}

	// Execute workflow with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	result, err := h.executor.Execute(ctx, wf, event.Payload)
	if err != nil {
		h.logger.Error("workflow execution failed",
			"workflow_id", workflowID,
			"execution_id", result.ExecutionID,
			"error", err)

		// Save failed execution
		_ = h.store.SaveExecution(result)

		c.JSON(http.StatusInternalServerError, gin.H{
			"error":        "workflow execution failed",
			"details":      err.Error(),
			"execution_id": result.ExecutionID,
		})
		return
	}

	// Save successful execution
	if err := h.store.SaveExecution(result); err != nil {
		h.logger.Error("failed to save execution result", "execution_id", result.ExecutionID, "error", err)
	}

	c.JSON(http.StatusOK, gin.H{
		"status":       result.Status,
		"workflow_id":  workflowID,
		"execution_id": result.ExecutionID,
	})
}

// GetExecution handles GET /api/executions/:id
func (h *Handlers) GetExecution(c *gin.Context) {
	executionID := c.Param("id")

	result, err := h.store.GetExecution(executionID)
	if err != nil {
		h.logger.Warn("execution not found", "execution_id", executionID)
		c.JSON(http.StatusNotFound, gin.H{
			"error": "execution not found",
			"id":    executionID,
		})
		return
	}

	c.JSON(http.StatusOK, result)
}

// GetPlugins handles GET /api/plugins
func (h *Handlers) GetPlugins(c *gin.Context) {
	plugins := plugin.List()

	pluginInfos := make([]gin.H, 0, len(plugins))
	for _, p := range plugins {
		pluginInfos = append(pluginInfos, gin.H{
			"id":                p.ID,
			"description":       p.Description,
			"has_input_schema":  p.InputSchema != nil,
			"has_output_schema": p.OutputSchema != nil,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"plugins": pluginInfos,
		"count":   len(pluginInfos),
	})
}
