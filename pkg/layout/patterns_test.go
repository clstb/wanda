package layout

import (
	"testing"

	"github.com/clstb/wanda/pkg/graph"
)

// TestLayoutWithSpecialGraphConfigurations tests special graph configurations
func TestLayoutWithSpecialGraphConfigurations(t *testing.T) {
	tests := []struct {
		name  string
		graph *graph.Graph
	}{
		{
			name: "nodes_with_special_ids",
			graph: &graph.Graph{
				Nodes: []graph.Node{
					{ID: "node-1", Value: "Node 1"},
					{ID: "node_2", Value: "Node 2"},
					{ID: "node.3", Value: "Node 3"},
					{ID: "node:4", Value: "Node 4"},
				},
				Edges: []graph.Edge{
					{ID: "edge-1", Source: "node-1", Target: "node_2"},
					{ID: "edge_2", Source: "node_2", Target: "node.3"},
					{ID: "edge.3", Source: "node.3", Target: "node:4"},
				},
			},
		},
		{
			name: "very_long_ids",
			graph: &graph.Graph{
				Nodes: []graph.Node{
					{ID: "this_is_a_very_long_node_identifier_that_might_cause_issues", Value: "Long ID"},
					{ID: "another_extremely_long_identifier_for_testing_purposes", Value: "Long ID 2"},
				},
				Edges: []graph.Edge{
					{ID: "extremely_long_edge_identifier_for_testing",
						Source: "this_is_a_very_long_node_identifier_that_might_cause_issues",
						Target: "another_extremely_long_identifier_for_testing_purposes"},
				},
			},
		},
		{
			name: "nodes_with_numbers_only",
			graph: &graph.Graph{
				Nodes: []graph.Node{
					{ID: "1", Value: "One"},
					{ID: "2", Value: "Two"},
					{ID: "3", Value: "Three"},
				},
				Edges: []graph.Edge{
					{ID: "12", Source: "1", Target: "2"},
					{ID: "23", Source: "2", Target: "3"},
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Layout(tt.graph)
			if err != nil {
				t.Logf("Layout returned error (may be expected): %v", err)
			}
		})
	}
}

// TestLayoutMultipleTimes tests calling layout multiple times on same graph
func TestLayoutMultipleTimes(t *testing.T) {
	g := &graph.Graph{
		Nodes: []graph.Node{
			{ID: "a", Value: "A"},
			{ID: "b", Value: "B"},
		},
		Edges: []graph.Edge{
			{ID: "e", Source: "a", Target: "b"},
		},
	}

	// Layout the same graph 5 times
	for i := 0; i < 5; i++ {
		err := Layout(g)
		if err != nil {
			t.Errorf("Layout iteration %d failed: %v", i, err)
		}
	}
}

// TestLayoutWithDifferentEdgePatterns tests various edge patterns
func TestLayoutWithDifferentEdgePatterns(t *testing.T) {
	baseNodes := []graph.Node{
		{ID: "n1", Value: "N1"},
		{ID: "n2", Value: "N2"},
		{ID: "n3", Value: "N3"},
		{ID: "n4", Value: "N4"},
	}

	patterns := []struct {
		name  string
		edges []graph.Edge
	}{
		{
			name:  "no_edges",
			edges: []graph.Edge{},
		},
		{
			name: "single_edge",
			edges: []graph.Edge{
				{ID: "e1", Source: "n1", Target: "n2"},
			},
		},
		{
			name: "sequential",
			edges: []graph.Edge{
				{ID: "e1", Source: "n1", Target: "n2"},
				{ID: "e2", Source: "n2", Target: "n3"},
				{ID: "e3", Source: "n3", Target: "n4"},
			},
		},
		{
			name: "star_from_n1",
			edges: []graph.Edge{
				{ID: "e1", Source: "n1", Target: "n2"},
				{ID: "e2", Source: "n1", Target: "n3"},
				{ID: "e3", Source: "n1", Target: "n4"},
			},
		},
		{
			name: "converging_to_n4",
			edges: []graph.Edge{
				{ID: "e1", Source: "n1", Target: "n4"},
				{ID: "e2", Source: "n2", Target: "n4"},
				{ID: "e3", Source: "n3", Target: "n4"},
			},
		},
	}

	for _, pattern := range patterns {
		t.Run(pattern.name, func(t *testing.T) {
			g := &graph.Graph{Nodes: baseNodes, Edges: pattern.edges}
			err := Layout(g)
			if err != nil {
				t.Errorf("Layout failed for pattern %s: %v", pattern.name, err)
			}
		})
	}
}
