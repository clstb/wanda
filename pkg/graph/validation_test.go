package graph

import (
	"testing"
)

func TestGraph_Validate_ValidGraph(t *testing.T) {
	graph := NewGraph(
		[]Node{
			{ID: "n1", Value: "Node 1"},
			{ID: "n2", Value: "Node 2"},
		},
		[]Edge{
			{ID: "e1", Source: "n1", Target: "n2"},
		},
	)

	if err := graph.Validate(); err != nil {
		t.Errorf("Expected valid graph, got error: %v", err)
	}
}

func TestGraph_Validate_DuplicateNodeID(t *testing.T) {
	graph := NewGraph(
		[]Node{
			{ID: "n1", Value: "Node 1"},
			{ID: "n1", Value: "Node 1 Duplicate"},
		},
		[]Edge{},
	)

	err := graph.Validate()
	if err == nil {
		t.Error("Expected error for duplicate node ID, got nil")
	}
}

func TestGraph_Validate_DuplicateEdgeID(t *testing.T) {
	graph := NewGraph(
		[]Node{
			{ID: "n1", Value: "Node 1"},
			{ID: "n2", Value: "Node 2"},
		},
		[]Edge{
			{ID: "e1", Source: "n1", Target: "n2"},
			{ID: "e1", Source: "n2", Target: "n1"},
		},
	)

	err := graph.Validate()
	if err == nil {
		t.Error("Expected error for duplicate edge ID, got nil")
	}
}

func TestGraph_Validate_InvalidEdgeReference(t *testing.T) {
	graph := NewGraph(
		[]Node{
			{ID: "n1", Value: "Node 1"},
		},
		[]Edge{
			{ID: "e1", Source: "n1", Target: "n_nonexistent"},
		},
	)

	err := graph.Validate()
	if err == nil {
		t.Error("Expected error for invalid edge reference, got nil")
	}
}

func TestGraph_Validate_MissingNodeID(t *testing.T) {
	graph := NewGraph(
		[]Node{
			{ID: "", Value: "Node with no ID"},
		},
		[]Edge{},
	)

	err := graph.Validate()
	if err == nil {
		t.Error("Expected error for missing node ID, got nil")
	}
}

func TestGraph_Validate_MissingNodeValue(t *testing.T) {
	graph := NewGraph(
		[]Node{
			{ID: "n1", Value: ""},
		},
		[]Edge{},
	)

	err := graph.Validate()
	if err == nil {
		t.Error("Expected error for missing node value, got nil")
	}
}

func TestGraph_Validate_MissingEdgeFields(t *testing.T) {
	tests := []struct {
		name string
		edge Edge
	}{
		{"missing ID", Edge{ID: "", Source: "n1", Target: "n2"}},
		{"missing Source", Edge{ID: "e1", Source: "", Target: "n2"}},
		{"missing Target", Edge{ID: "e1", Source: "n1", Target: ""}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			graph := NewGraph(
				[]Node{
					{ID: "n1", Value: "Node 1"},
					{ID: "n2", Value: "Node 2"},
				},
				[]Edge{tt.edge},
			)

			err := graph.Validate()
			if err == nil {
				t.Errorf("Expected error for %s, got nil", tt.name)
			}
		})
	}
}

func TestGraph_GetNode(t *testing.T) {
	graph := NewGraph(
		[]Node{
			{ID: "n1", Value: "Node 1"},
			{ID: "n2", Value: "Node 2"},
		},
		[]Edge{},
	)

	node := graph.GetNode("n1")
	if node == nil {
		t.Fatal("Expected to find node n1, got nil")
	}
	if node.ID != "n1" {
		t.Errorf("Expected node ID n1, got %s", node.ID)
	}

	node = graph.GetNode("n_nonexistent")
	if node != nil {
		t.Error("Expected nil for nonexistent node, got node")
	}
}

func TestGraph_GetEdge(t *testing.T) {
	graph := NewGraph(
		[]Node{
			{ID: "n1", Value: "Node 1"},
			{ID: "n2", Value: "Node 2"},
		},
		[]Edge{
			{ID: "e1", Source: "n1", Target: "n2"},
		},
	)

	edge := graph.GetEdge("e1")
	if edge == nil {
		t.Fatal("Expected to find edge e1, got nil")
	}
	if edge.ID != "e1" {
		t.Errorf("Expected edge ID e1, got %s", edge.ID)
	}

	edge = graph.GetEdge("e_nonexistent")
	if edge != nil {
		t.Error("Expected nil for nonexistent edge, got edge")
	}
}

func TestGraph_GetEdgesForNode(t *testing.T) {
	graph := NewGraph(
		[]Node{
			{ID: "n1", Value: "Node 1"},
			{ID: "n2", Value: "Node 2"},
			{ID: "n3", Value: "Node 3"},
		},
		[]Edge{
			{ID: "e1", Source: "n1", Target: "n2"},
			{ID: "e2", Source: "n2", Target: "n3"},
			{ID: "e3", Source: "n1", Target: "n3"},
		},
	)

	// Node n1 has 2 edges (e1, e3)
	edges := graph.GetEdgesForNode("n1")
	if len(edges) != 2 {
		t.Errorf("Expected 2 edges for node n1, got %d", len(edges))
	}

	// Node n2 has 2 edges (e1, e2)
	edges = graph.GetEdgesForNode("n2")
	if len(edges) != 2 {
		t.Errorf("Expected 2 edges for node n2, got %d", len(edges))
	}

	// Node n3 has 2 edges (e2, e3)
	edges = graph.GetEdgesForNode("n3")
	if len(edges) != 2 {
		t.Errorf("Expected 2 edges for node n3, got %d", len(edges))
	}

	// Nonexistent node has 0 edges
	edges = graph.GetEdgesForNode("n_nonexistent")
	if len(edges) != 0 {
		t.Errorf("Expected 0 edges for nonexistent node, got %d", len(edges))
	}
}
