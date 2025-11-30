package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm/logger"

	"github.com/t-kawata/wfhub/pkg/api"
	"github.com/t-kawata/wfhub/pkg/engine"
	"github.com/t-kawata/wfhub/pkg/plugin"
	"github.com/t-kawata/wfhub/pkg/store"

	// Import plugins
	_ "github.com/t-kawata/wfhub/plugins/control"
	_ "github.com/t-kawata/wfhub/plugins/sender"
	_ "github.com/t-kawata/wfhub/plugins/transform"
)

func TestIntegration_CompleteWorkflow(t *testing.T) {
	// Skip if MySQL is not available
	host := os.Getenv("MYSQL_HOST")
	if host == "" {
		t.Skip("Skipping integration test: MYSQL_HOST not set")
	}

	// Setup
	slogger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	mysqlConfig := store.MySQLConfig{
		Host:         host,
		Port:         3306,
		User:         getEnvOrDefault("MYSQL_USER", "root"),
		Password:     getEnvOrDefault("MYSQL_PASSWORD", "password"),
		Database:     getEnvOrDefault("MYSQL_DATABASE", "workflow_engine_test"),
		MaxOpenConns: 10,
		MaxIdleConns: 5,
		LogLevel:     logger.Silent,
	}

	// Initialize Store
	mysqlStore, err := store.NewMySQLStore(mysqlConfig, slogger)
	require.NoError(t, err)
	defer mysqlStore.Close()

	// Initialize Executor
	executor := engine.NewExecutor(plugin.GlobalRegistry(), 10, slogger)

	// Initialize Handlers & Router
	handlers := api.NewHandlers(mysqlStore, executor, slogger)
	router := api.SetupRouter(handlers)

	// 1. Register Workflow
	workflowID := fmt.Sprintf("test-wf-%d", time.Now().UnixNano())
	workflow := engine.Workflow{
		ID:          workflowID,
		Name:        "Integration Test Workflow",
		Description: "Test workflow for integration testing",
		Nodes: []engine.WorkflowNode{
			{
				NodeID:   "node1",
				PluginID: "transform.jsonmap",
				Config: map[string]interface{}{
					"mapping": map[string]interface{}{
						"input_msg": "output_msg",
					},
				},
			},
		},
		Edges: []engine.WorkflowEdge{},
	}

	body, _ := json.Marshal(workflow)
	w := httptest.NewRecorder()
	req, _ := http.NewRequest("POST", "/api/workflows", bytes.NewBuffer(body))
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusCreated, w.Code)

	// 2. Execute Workflow
	payload := map[string]interface{}{
		"payload": map[string]interface{}{
			"data": map[string]interface{}{
				"input_msg": "hello world",
			},
		},
	}
	body, _ = json.Marshal(payload)
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("POST", "/api/workflows/"+workflowID+"/execute", bytes.NewBuffer(body))
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)

	var execResp map[string]interface{}
	err = json.Unmarshal(w.Body.Bytes(), &execResp)
	require.NoError(t, err)
	executionID := execResp["execution_id"].(string)

	// 3. Wait for completion (polling)
	var result *engine.ExecutionResult
	for i := 0; i < 10; i++ {
		w = httptest.NewRecorder()
		req, _ = http.NewRequest("GET", "/api/executions/"+executionID, nil)
		router.ServeHTTP(w, req)

		if w.Code == http.StatusOK {
			var r engine.ExecutionResult
			err = json.Unmarshal(w.Body.Bytes(), &r)
			require.NoError(t, err)
			if r.Status == "completed" || r.Status == "failed" {
				result = &r
				break
			}
		}
		time.Sleep(100 * time.Millisecond)
	}

	require.NotNil(t, result, "Execution did not complete in time")
	assert.Equal(t, "completed", result.Status)
	assert.Contains(t, result.NodeResults, "node1")

	nodeResult := result.NodeResults["node1"]
	output := nodeResult.Output["result"].(map[string]interface{})
	assert.Equal(t, "hello world", output["output_msg"])

	// 4. List Workflows
	w = httptest.NewRecorder()
	req, _ = http.NewRequest("GET", "/api/workflows", nil)
	router.ServeHTTP(w, req)

	require.Equal(t, http.StatusOK, w.Code)
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
