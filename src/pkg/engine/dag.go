package engine

import (
	"fmt"

	"github.com/gammazero/toposort"
	"github.com/heimdalr/dag"
)

// WorkflowDAG represents a workflow as a directed acyclic graph.
type WorkflowDAG struct {
	dag      *dag.DAG
	nodeMap  map[string]string // nodeID -> dag vertex ID
	workflow *Workflow
}

// BuildDAG constructs a DAG from a workflow definition.
// It validates that:
// 1. All edge references point to existing nodes
// 2. The graph is acyclic (enforced by heimdalr/dag)
// 3. All nodes have valid plugin references (checked later by executor)
func BuildDAG(wf *Workflow) (*WorkflowDAG, error) {
	d := dag.NewDAG()
	nodeMap := make(map[string]string)

	// Create a map for quick node lookup
	nodeExists := make(map[string]bool)
	for i := range wf.Nodes {
		nodeExists[wf.Nodes[i].NodeID] = true
	}

	// Add all nodes as vertices
	for i := range wf.Nodes {
		node := &wf.Nodes[i]

		// Add vertex to DAG
		// Since WorkflowNode implements IDInterface, AddVertex uses node.ID() as the vertex ID.
		vertexID, err := d.AddVertex(node)
		if err != nil {
			return nil, fmt.Errorf("failed to add vertex %s: %w", node.NodeID, err)
		}

		nodeMap[node.NodeID] = vertexID
	}

	// Add all edges
	for _, edge := range wf.Edges {
		// Validate edge references
		if !nodeExists[edge.From] {
			return nil, fmt.Errorf("edge references non-existent source node: %s", edge.From)
		}
		if !nodeExists[edge.To] {
			return nil, fmt.Errorf("edge references non-existent target node: %s", edge.To)
		}

		fromVertexID := nodeMap[edge.From]
		toVertexID := nodeMap[edge.To]

		// AddEdge automatically detects cycles and returns an error
		if err := d.AddEdge(fromVertexID, toVertexID); err != nil {
			return nil, fmt.Errorf("failed to add edge %s->%s (possible cycle): %w",
				edge.From, edge.To, err)
		}
	}

	return &WorkflowDAG{
		dag:      d,
		nodeMap:  nodeMap,
		workflow: wf,
	}, nil
}

// TopologicalSort returns nodes in execution order.
// Nodes with no dependencies come first, and all dependencies are
// guaranteed to appear before their dependents.
func (wd *WorkflowDAG) TopologicalSort() ([]string, error) {
	// Build reverse map: vertex ID -> node ID
	// Since we use node.ID as vertex ID, they are the same.
	// But let's keep the abstraction.

	// Extract all edges from the DAG
	var edges []toposort.Edge

	// We need to iterate over all vertices to find edges
	// heimdalr/dag doesn't expose edges directly easily without iterating vertices

	// Let's iterate over all nodes in the workflow
	for _, node := range wd.workflow.Nodes {
		vertexID := wd.nodeMap[node.NodeID]

		children, err := wd.dag.GetChildren(vertexID)
		if err != nil {
			continue
		}

		for childVertexID := range children {
			// In our case, vertexID IS the nodeID because we implemented IDInterface
			// But strictly speaking, we should map back if they were different.
			// Since nodeMap maps nodeID -> vertexID, and vertexID == nodeID, it's simple.

			// toposort expects the values used in edges to be the items to sort.
			// We will use node IDs.

			// childVertexID is a string (vertex ID)
			childID := childVertexID

			edges = append(edges, toposort.Edge{node.NodeID, childID})
		}
	}

	// Perform topological sort
	sortedResult, err := toposort.Toposort(edges)
	if err != nil {
		// Check for isolated nodes
		if len(edges) == 0 && len(wd.workflow.Nodes) > 0 {
			nodes := make([]string, 0, len(wd.workflow.Nodes))
			for _, n := range wd.workflow.Nodes {
				nodes = append(nodes, n.NodeID)
			}
			return nodes, nil
		}
		return nil, fmt.Errorf("topological sort failed: %w", err)
	}

	// Convert []interface{} to []string
	sortedNodes := make([]string, len(sortedResult))
	for i, v := range sortedResult {
		sortedNodes[i] = v.(string)
	}

	// Add missing nodes (isolated nodes)
	seen := make(map[string]bool)
	for _, node := range sortedNodes {
		seen[node] = true
	}

	for _, node := range wd.workflow.Nodes {
		if !seen[node.NodeID] {
			sortedNodes = append(sortedNodes, node.NodeID)
		}
	}

	return sortedNodes, nil
}

// GetDependencies returns all nodes that must execute before the given node.
func (wd *WorkflowDAG) GetDependencies(nodeID string) ([]string, error) {
	vertexID, ok := wd.nodeMap[nodeID]
	if !ok {
		return nil, fmt.Errorf("node not found: %s", nodeID)
	}

	// Get all ancestors (nodes that must execute before this one)
	ancestors, err := wd.dag.GetAncestors(vertexID)
	if err != nil {
		return nil, fmt.Errorf("failed to get ancestors: %w", err)
	}

	deps := make([]string, 0, len(ancestors))
	for ancestorVertexID := range ancestors {
		// ancestorVertexID is string because our IDs are strings
		deps = append(deps, ancestorVertexID)
	}

	return deps, nil
}
