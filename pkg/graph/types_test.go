package graph

import (
	"encoding/json"
	"testing"

	"gopkg.in/yaml.v3"
)

func TestNode_JSONMarshaling(t *testing.T) {
	node := Node{
		ID:    "n1",
		Value: "Node 1",
		Position: &Coordinate{
			X: 10,
			Y: 20,
		},
	}

	// Marshal to JSON
	data, err := json.Marshal(node)
	if err != nil {
		t.Fatalf("Failed to marshal node: %v", err)
	}

	// Unmarshal from JSON
	var decoded Node
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal node: %v", err)
	}

	// Verify
	if decoded.ID != node.ID {
		t.Errorf("Expected ID %s, got %s", node.ID, decoded.ID)
	}
	if decoded.Value != node.Value {
		t.Errorf("Expected Value %s, got %s", node.Value, decoded.Value)
	}
	if decoded.Position == nil {
		t.Fatal("Position is nil")
	}
	if decoded.Position.X != node.Position.X || decoded.Position.Y != node.Position.Y {
		t.Errorf("Expected position (%d,%d), got (%d,%d)",
			node.Position.X, node.Position.Y, decoded.Position.X, decoded.Position.Y)
	}
}

func TestNode_YAMLMarshaling(t *testing.T) {
	node := Node{
		ID:    "n1",
		Value: "Node 1",
		Position: &Coordinate{
			X: 10,
			Y: 20,
		},
	}

	// Marshal to YAML
	data, err := yaml.Marshal(node)
	if err != nil {
		t.Fatalf("Failed to marshal node: %v", err)
	}

	// Unmarshal from YAML
	var decoded Node
	if err := yaml.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal node: %v", err)
	}

	// Verify
	if decoded.ID != node.ID {
		t.Errorf("Expected ID %s, got %s", node.ID, decoded.ID)
	}
	if decoded.Value != node.Value {
		t.Errorf("Expected Value %s, got %s", node.Value, decoded.Value)
	}
}

func TestGraph_JSONMarshaling(t *testing.T) {
	graph := Graph{
		Nodes: []Node{
			{ID: "n1", Value: "Node 1"},
			{ID: "n2", Value: "Node 2"},
		},
		Edges: []Edge{
			{ID: "e1", Source: "n1", Target: "n2"},
		},
	}

	// Marshal to JSON
	data, err := json.Marshal(graph)
	if err != nil {
		t.Fatalf("Failed to marshal graph: %v", err)
	}

	// Unmarshal from JSON
	var decoded Graph
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal graph: %v", err)
	}

	// Verify
	if len(decoded.Nodes) != len(graph.Nodes) {
		t.Errorf("Expected %d nodes, got %d", len(graph.Nodes), len(decoded.Nodes))
	}
	if len(decoded.Edges) != len(graph.Edges) {
		t.Errorf("Expected %d edges, got %d", len(graph.Edges), len(decoded.Edges))
	}
}

func TestGraph_YAMLMarshaling(t *testing.T) {
	graph := Graph{
		Nodes: []Node{
			{ID: "n1", Value: "Node 1"},
			{ID: "n2", Value: "Node 2"},
		},
		Edges: []Edge{
			{ID: "e1", Source: "n1", Target: "n2"},
		},
	}

	// Marshal to YAML
	data, err := yaml.Marshal(graph)
	if err != nil {
		t.Fatalf("Failed to marshal graph: %v", err)
	}

	// Unmarshal from YAML
	var decoded Graph
	if err := yaml.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Failed to unmarshal graph: %v", err)
	}

	// Verify
	if len(decoded.Nodes) != len(graph.Nodes) {
		t.Errorf("Expected %d nodes, got %d", len(graph.Nodes), len(decoded.Nodes))
	}
	if len(decoded.Edges) != len(graph.Edges) {
		t.Errorf("Expected %d edges, got %d", len(graph.Edges), len(decoded.Edges))
	}
}

func TestNewGraph(t *testing.T) {
	nodes := []Node{
		{ID: "n1", Value: "Node 1"},
		{ID: "n2", Value: "Node 2"},
	}
	edges := []Edge{
		{ID: "e1", Source: "n1", Target: "n2"},
	}

	graph := NewGraph(nodes, edges)

	if graph == nil {
		t.Fatal("NewGraph returned nil")
	}
	if len(graph.Nodes) != len(nodes) {
		t.Errorf("Expected %d nodes, got %d", len(nodes), len(graph.Nodes))
	}
	if len(graph.Edges) != len(edges) {
		t.Errorf("Expected %d edges, got %d", len(edges), len(graph.Edges))
	}
}
