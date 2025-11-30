package engine

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBuildDAG_Success(t *testing.T) {
	wf := &Workflow{
		Nodes: []WorkflowNode{{NodeID: "n1"}, {NodeID: "n2"}},
		Edges: []WorkflowEdge{{From: "n1", To: "n2"}},
	}

	dag, err := BuildDAG(wf)
	assert.NoError(t, err)
	assert.NotNil(t, dag)
}

func TestBuildDAG_CycleDetection(t *testing.T) {
	wf := &Workflow{
		Nodes: []WorkflowNode{{NodeID: "n1"}, {NodeID: "n2"}},
		Edges: []WorkflowEdge{
			{From: "n1", To: "n2"},
			{From: "n2", To: "n1"},
		},
	}

	_, err := BuildDAG(wf)
	assert.Error(t, err)
}

func TestTopologicalSort_Linear(t *testing.T) {
	wf := &Workflow{
		Nodes: []WorkflowNode{{NodeID: "n1"}, {NodeID: "n2"}, {NodeID: "n3"}},
		Edges: []WorkflowEdge{
			{From: "n1", To: "n2"},
			{From: "n2", To: "n3"},
		},
	}

	dag, _ := BuildDAG(wf)
	order, err := dag.TopologicalSort()

	assert.NoError(t, err)
	assert.Equal(t, []string{"n1", "n2", "n3"}, order)
}

func TestTopologicalSort_Isolated(t *testing.T) {
	wf := &Workflow{
		Nodes: []WorkflowNode{{NodeID: "n1"}, {NodeID: "n2"}},
		Edges: []WorkflowEdge{},
	}

	dag, _ := BuildDAG(wf)
	order, err := dag.TopologicalSort()

	assert.NoError(t, err)
	assert.Contains(t, order, "n1")
	assert.Contains(t, order, "n2")
	assert.Equal(t, 2, len(order))
}

func TestTopologicalSort_Mixed(t *testing.T) {
	// n1 -> n2, n3 (isolated)
	wf := &Workflow{
		Nodes: []WorkflowNode{{NodeID: "n1"}, {NodeID: "n2"}, {NodeID: "n3"}},
		Edges: []WorkflowEdge{
			{From: "n1", To: "n2"},
		},
	}

	dag, _ := BuildDAG(wf)
	order, err := dag.TopologicalSort()

	assert.NoError(t, err)
	assert.Equal(t, 3, len(order))

	// Check order constraint: n1 before n2
	n1Idx := -1
	n2Idx := -1
	for i, n := range order {
		if n == "n1" {
			n1Idx = i
		}
		if n == "n2" {
			n2Idx = i
		}
	}
	assert.True(t, n1Idx < n2Idx, "n1 should be before n2")
}

func TestGetDependencies(t *testing.T) {
	wf := &Workflow{
		Nodes: []WorkflowNode{{NodeID: "n1"}, {NodeID: "n2"}, {NodeID: "n3"}},
		Edges: []WorkflowEdge{
			{From: "n1", To: "n2"},
			{From: "n2", To: "n3"},
		},
	}

	dag, _ := BuildDAG(wf)

	deps, err := dag.GetDependencies("n3")
	assert.NoError(t, err)
	assert.Contains(t, deps, "n1")
	assert.Contains(t, deps, "n2")
	assert.Equal(t, 2, len(deps))
}
