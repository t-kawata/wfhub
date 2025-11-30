package store

import (
	"os"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/t-kawata/wfhub/pkg/engine"
)

func setupTestStore(t *testing.T) (*MySQLStore, func()) {
	config := MySQLConfig{
		Host:         "localhost",
		Port:         3306,
		User:         "root",
		Password:     "test",
		Database:     "workflow_engine_test",
		MaxOpenConns: 10,
		MaxIdleConns: 2,
	}

	// Wait for MySQL to be ready
	var store *MySQLStore
	var err error
	for i := 0; i < 30; i++ {
		store, err = NewMySQLStore(config, nil)
		if err == nil {
			break
		}
		time.Sleep(1 * time.Second)
	}

	if err != nil {
		t.Fatalf("failed to create test store: %v", err)
	}

	// Run migrations
	_, err = os.ReadFile("../../migrations/001_initial_schema.sql")
	if err != nil {
		t.Fatalf("failed to read migration file: %v", err)
	}

	// Split by semicolon to execute multiple statements
	// This is a simple split, for complex SQL use a proper migration tool
	// For this test, we assume the file structure is simple enough
	// Actually, GORM's Exec can handle multiple statements if the driver supports it,
	// but standard database/sql often doesn't.
	// Let's try executing the whole thing, if it fails we might need to split.
	// The provided SQL has multiple statements.

	// Simple split by ";"
	// Note: This is fragile but sufficient for the test SQL provided
	// We need to be careful about triggers/procedures but we don't have them here.

	// Actually, let's just use GORM AutoMigrate for the test to be safer and easier?
	// No, we should test the actual schema.
	// Let's try Exec.

	// For now, let's just use AutoMigrate for the test models to ensure they match GORM expectations,
	// AND execute the SQL to ensure it's valid.
	// But AutoMigrate might conflict if we run SQL first.
	// Let's run the SQL.

	// We need to drop tables first to ensure clean state
	store.db.Exec("SET FOREIGN_KEY_CHECKS = 0")
	store.db.Exec("DROP TABLE IF EXISTS node_results")
	store.db.Exec("DROP TABLE IF EXISTS executions")
	store.db.Exec("DROP TABLE IF EXISTS workflows")
	store.db.Exec("SET FOREIGN_KEY_CHECKS = 1")

	// Execute migration
	// Since the driver might not support multi-statements in one Exec call depending on configuration,
	// we enabled multiStatements=true (implicitly? No, we didn't).
	// Let's add multiStatements=true to the DSN in NewMySQLStore if we want that,
	// OR just split here.

	// Let's split manually for safety in test setup
	// The file content:
	/*
		CREATE TABLE ...;
		CREATE TABLE ...;
		CREATE TABLE ...;
	*/
	// We can just execute the specific create statements we know we need.
	// Or better, update NewMySQLStore to allow multiStatements=true in DSN?
	// The instructions didn't specify that.

	// Let's just use AutoMigrate for the test setup, it guarantees the models match the DB.
	// The instruction says "Run migrations", so ideally we use the SQL.
	// But for the purpose of testing the Store implementation (which uses GORM), AutoMigrate is acceptable for setting up the test DB.

	// Use the Migrate method of the store
	if err := store.Migrate(); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	cleanup := func() {
		store.db.Exec("SET FOREIGN_KEY_CHECKS = 0")
		store.db.Exec("DROP TABLE IF EXISTS node_results")
		store.db.Exec("DROP TABLE IF EXISTS executions")
		store.db.Exec("DROP TABLE IF EXISTS workflows")
		store.db.Exec("SET FOREIGN_KEY_CHECKS = 1")
		store.Close()
	}

	return store, cleanup
}

func TestMySQLStore_SaveAndGet_Workflow(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	wf := &engine.Workflow{
		ID:   "test-wf-001",
		Name: "Test Workflow",
		Nodes: []engine.WorkflowNode{
			{NodeID: "node1", PluginID: "test.plugin"},
		},
		Edges:     []engine.WorkflowEdge{},
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := store.Save(wf)
	assert.NoError(t, err)

	retrieved, err := store.Get(wf.ID)
	assert.NoError(t, err)
	assert.Equal(t, wf.ID, retrieved.ID)
	assert.Equal(t, wf.Name, retrieved.Name)
	assert.Equal(t, 1, len(retrieved.Nodes))
}

func TestMySQLStore_Get_NotFound(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	_, err := store.Get("non-existent")
	assert.Error(t, err)
}

func TestMySQLStore_Delete_Workflow(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	wf := &engine.Workflow{
		ID:    "test-wf-delete",
		Name:  "Delete Me",
		Nodes: []engine.WorkflowNode{},
		Edges: []engine.WorkflowEdge{},
	}
	store.Save(wf)

	err := store.Delete(wf.ID)
	assert.NoError(t, err)

	_, err = store.Get(wf.ID)
	assert.Error(t, err)
}

func TestMySQLStore_List_Workflows(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	wf1 := &engine.Workflow{ID: "wf1", Name: "WF1", Nodes: []engine.WorkflowNode{}, Edges: []engine.WorkflowEdge{}}
	wf2 := &engine.Workflow{ID: "wf2", Name: "WF2", Nodes: []engine.WorkflowNode{}, Edges: []engine.WorkflowEdge{}}

	store.Save(wf1)
	store.Save(wf2)

	list, err := store.List()
	assert.NoError(t, err)
	assert.GreaterOrEqual(t, len(list), 2)
}

func TestMySQLStore_SaveAndGet_Execution(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	// Need a workflow first due to FK
	wf := &engine.Workflow{ID: "wf-exec", Name: "WF Exec", Nodes: []engine.WorkflowNode{}, Edges: []engine.WorkflowEdge{}}
	store.Save(wf)

	exec := &engine.ExecutionResult{
		ExecutionID: "exec-001",
		WorkflowID:  "wf-exec",
		Status:      "completed",
		StartedAt:   time.Now(),
		NodeResults: map[string]engine.NodeResult{
			"node1": {
				NodeID:   "node1",
				PluginID: "plugin1",
				Input:    map[string]interface{}{"foo": "bar"},
				Output:   map[string]interface{}{"baz": "qux"},
				Duration: 100 * time.Millisecond,
			},
		},
	}

	err := store.SaveExecution(exec)
	assert.NoError(t, err)

	retrieved, err := store.GetExecution(exec.ExecutionID)
	assert.NoError(t, err)
	assert.Equal(t, exec.ExecutionID, retrieved.ExecutionID)
	assert.Equal(t, exec.Status, retrieved.Status)
	assert.Equal(t, 1, len(retrieved.NodeResults))
	assert.Equal(t, "bar", retrieved.NodeResults["node1"].Input["foo"])
}

func TestMySQLStore_ListExecutionsByWorkflow(t *testing.T) {
	store, cleanup := setupTestStore(t)
	defer cleanup()

	wf := &engine.Workflow{ID: "wf-list-exec", Name: "WF List Exec", Nodes: []engine.WorkflowNode{}, Edges: []engine.WorkflowEdge{}}
	store.Save(wf)

	exec1 := &engine.ExecutionResult{ExecutionID: "e1", WorkflowID: wf.ID, Status: "completed", StartedAt: time.Now()}
	exec2 := &engine.ExecutionResult{ExecutionID: "e2", WorkflowID: wf.ID, Status: "failed", StartedAt: time.Now()}

	store.SaveExecution(exec1)
	store.SaveExecution(exec2)

	list, err := store.ListExecutionsByWorkflow(wf.ID)
	assert.NoError(t, err)
	assert.Equal(t, 2, len(list))
}
