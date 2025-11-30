package engine

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/t-kawata/wfhub/pkg/plugin"
)

// Executor orchestrates workflow execution.
type Executor struct {
	pluginRegistry map[string]*plugin.Plugin
	maxWorkers     int
	logger         *slog.Logger
}

// NewExecutor creates a new workflow executor.
func NewExecutor(registry map[string]*plugin.Plugin, maxWorkers int, logger *slog.Logger) *Executor {
	if logger == nil {
		logger = slog.Default()
	}

	return &Executor{
		pluginRegistry: registry,
		maxWorkers:     maxWorkers,
		logger:         logger,
	}
}

// Execute runs a workflow with the given initial data.
func (e *Executor) Execute(ctx context.Context, wf *Workflow, initialData map[string]interface{}) (*ExecutionResult, error) {
	executionID := fmt.Sprintf("exec_%d", time.Now().UnixNano())
	startTime := time.Now()

	result := &ExecutionResult{
		ExecutionID: executionID,
		WorkflowID:  wf.ID,
		Status:      "running",
		StartedAt:   startTime,
		NodeResults: make(map[string]NodeResult),
	}

	e.logger.Info("starting workflow execution",
		"execution_id", executionID,
		"workflow_id", wf.ID,
		"workflow_name", wf.Name)

	// Build DAG
	workflowDAG, err := BuildDAG(wf)
	if err != nil {
		return e.failExecution(result, fmt.Sprintf("DAG construction failed: %v", err))
	}

	// Get execution order (used here to ensure all nodes are iterated, though execution order is dynamic)
	order, err := workflowDAG.TopologicalSort()
	if err != nil {
		return e.failExecution(result, fmt.Sprintf("topological sort failed: %v", err))
	}

	e.logger.Debug("execution plan validated", "execution_id", executionID, "node_count", len(order))

	// Shared state for concurrent execution
	var (
		mu          sync.Mutex                                // Protects nodeOutputs and result.NodeResults
		nodeOutputs = make(map[string]map[string]interface{}) // Store outputs
		nodeDone    = make(map[string]chan struct{})          // Signals when a node is done
		sem         = make(chan struct{}, e.maxWorkers)       // Semaphore for limiting concurrency
		wg          sync.WaitGroup                            // Wait for all nodes to finish
		execErr     error                                     // Capture first execution error
		once        sync.Once                                 // Ensure error is set only once
	)

	// Initialize state
	nodeOutputs["__input__"] = initialData
	for _, nodeID := range order {
		nodeDone[nodeID] = make(chan struct{})
	}

	// Launch a goroutine for every node
	for _, nodeID := range order {
		wg.Add(1)
		go func(nID string) {
			defer wg.Done()
			defer close(nodeDone[nID]) // Always signal completion to avoid deadlocks

			// 1. Wait for dependencies
			deps, _ := workflowDAG.GetDependencies(nID) // Error ignored as DAG is already validated
			for _, depID := range deps {
				select {
				case <-ctx.Done():
					return // Context cancelled
				case <-nodeDone[depID]:
					// Dependency finished, continue
				}
			}

			// Check if we should abort (due to context or previous error)
			if ctx.Err() != nil {
				return
			}
			// Simple check: if global error exists, skip execution (fail fast)
			mu.Lock()
			if execErr != nil {
				mu.Unlock()
				return
			}
			mu.Unlock()

			// 2. Acquire worker slot (limit concurrency)
			select {
			case <-ctx.Done():
				return
			case sem <- struct{}{}:
				defer func() { <-sem }()
			}

			nodeStartTime := time.Now()

			// Get node definition
			node := e.getNodeByID(wf, nID)

			// Get plugin
			p, ok := e.pluginRegistry[node.PluginID]
			if !ok {
				e.setError(&once, &execErr, fmt.Errorf("plugin not found: %s", node.PluginID))
				return
			}

			// Collect input (Requires Lock)
			mu.Lock()
			input := e.collectInput(wf, nID, nodeOutputs, node.Config)
			mu.Unlock()

			// Validate input
			if p.InputSchema != nil {
				var dest interface{}
				if p.InputFactory != nil {
					dest = p.InputFactory()
				} else {
					// Fallback: try to use a generic map if zog supported it, but it doesn't.
					// If InputFactory is nil but InputSchema is set, we might fail or just pass nil and hope zog handles it (it won't).
					// We'll log a warning and skip validation or fail?
					// Let's assume if InputSchema is set, InputFactory MUST be set.
					// But for now, let's create an empty struct as a best effort if nil? No, that won't match fields.
					// Let's just pass &struct{}{} and see if it works for partial validation?
					// Or better, error out if factory is missing.
					e.setError(&once, &execErr, fmt.Errorf("plugin %s has InputSchema but no InputFactory", node.PluginID))
					return
				}

				if errs := p.InputSchema.Parse(input, dest); errs != nil {
					err := fmt.Errorf("input validation failed for node %s: %v", nID, errs)
					e.recordResult(&mu, result, nID, node.PluginID, input, nil, err, time.Since(nodeStartTime))
					e.setError(&once, &execErr, err)
					return
				}
			}

			// Execute handler with panic recovery
			var output map[string]interface{}
			var handlerErr error
			func() {
				defer func() {
					if r := recover(); r != nil {
						handlerErr = fmt.Errorf("handler panicked: %v", r)
					}
				}()
				output, handlerErr = p.Handler(ctx, input)
			}()

			if handlerErr != nil {
				err := fmt.Errorf("handler failed for node %s: %w", nID, handlerErr)
				e.recordResult(&mu, result, nID, node.PluginID, input, nil, err, time.Since(nodeStartTime))
				e.setError(&once, &execErr, err)
				return
			}

			// Validate output
			if p.OutputSchema != nil {
				var dest interface{}
				if p.OutputFactory != nil {
					dest = p.OutputFactory()
				} else {
					e.setError(&once, &execErr, fmt.Errorf("plugin %s has OutputSchema but no OutputFactory", node.PluginID))
					return
				}

				if errs := p.OutputSchema.Parse(output, dest); errs != nil {
					err := fmt.Errorf("output validation failed for node %s: %v", nID, errs)
					e.recordResult(&mu, result, nID, node.PluginID, input, output, err, time.Since(nodeStartTime))
					e.setError(&once, &execErr, err)
					return
				}
			}

			// Store success result (Requires Lock)
			mu.Lock()
			nodeOutputs[nID] = output
			result.NodeResults[nID] = NodeResult{
				NodeID:   nID,
				PluginID: node.PluginID,
				Input:    input,
				Output:   output,
				Duration: time.Since(nodeStartTime),
			}
			mu.Unlock()

			e.logger.Debug("node execution completed", "node_id", nID, "duration_ms", time.Since(nodeStartTime).Milliseconds())
		}(nodeID)
	}

	// Wait for all nodes
	wg.Wait()

	// Check final status
	if ctx.Err() != nil {
		result.Status = "failed"
		result.Error = "execution cancelled"
	} else if execErr != nil {
		result.Status = "failed"
		result.Error = execErr.Error()
	} else {
		result.Status = "completed"
	}

	completedAt := time.Now()
	result.CompletedAt = &completedAt

	e.logger.Info("workflow execution finished",
		"execution_id", executionID,
		"status", result.Status,
		"duration_ms", time.Since(startTime).Milliseconds())

	return result, nil
}

// Helper methods

func (e *Executor) getNodeByID(wf *Workflow, nodeID string) *WorkflowNode {
	for i := range wf.Nodes {
		if wf.Nodes[i].NodeID == nodeID {
			return &wf.Nodes[i]
		}
	}
	return nil
}

func (e *Executor) collectInput(wf *Workflow, nodeID string, outputs map[string]map[string]interface{}, config map[string]interface{}) map[string]interface{} {
	merged := make(map[string]interface{})
	for _, edge := range wf.Edges {
		if edge.To == nodeID {
			for k, v := range outputs[edge.From] {
				merged[k] = v
			}
		}
	}
	// If no incoming edges, use initial input
	hasIncoming := false
	for _, edge := range wf.Edges {
		if edge.To == nodeID {
			hasIncoming = true
			break
		}
	}
	if !hasIncoming {
		for k, v := range outputs["__input__"] {
			merged[k] = v
		}
	}
	// Config overrides
	for k, v := range config {
		merged[k] = v
	}
	return merged
}

func (e *Executor) failExecution(result *ExecutionResult, msg string) (*ExecutionResult, error) {
	result.Status = "failed"
	result.Error = msg
	completedAt := time.Now()
	result.CompletedAt = &completedAt
	return result, fmt.Errorf("%s", msg)
}

func (e *Executor) setError(once *sync.Once, target *error, err error) {
	once.Do(func() {
		*target = err
	})
}

func (e *Executor) recordResult(mu *sync.Mutex, result *ExecutionResult, nodeID, pluginID string, input, output map[string]interface{}, err error, duration time.Duration) {
	mu.Lock()
	defer mu.Unlock()

	errMsg := ""
	if err != nil {
		errMsg = err.Error()
	}

	result.NodeResults[nodeID] = NodeResult{
		NodeID:   nodeID,
		PluginID: pluginID,
		Input:    input,
		Output:   output,
		Error:    errMsg,
		Duration: duration,
	}
}
