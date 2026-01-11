package layout

import (
	"encoding/json"
	"testing"

	"github.com/clstb/wanda/pkg/graph"
)

// TestLayoutWithInvalidGraphs tests error handling with malformed graphs
func TestLayoutWithInvalidGraphs(t *testing.T) {
	tests := []struct {
		name        string
		graph       *graph.Graph
		expectError bool
	}{
		{
			name: "edges_with_invalid_source",
			graph: &graph.Graph{
				Nodes: []graph.Node{
					{ID: "n1", Value: "Node 1"},
					{ID: "n2", Value: "Node 2"},
				},
				Edges: []graph.Edge{
					{ID: "e1", Source: "nonexistent", Target: "n2"},
				},
			},
			expectError: true, // ELK returns error for invalid references
		},
		{
			name: "edges_with_invalid_target",
			graph: &graph.Graph{
				Nodes: []graph.Node{
					{ID: "n1", Value: "Node 1"},
					{ID: "n2", Value: "Node 2"},
				},
				Edges: []graph.Edge{
					{ID: "e1", Source: "n1", Target: "nonexistent"},
				},
			},
			expectError: true, // ELK returns error for invalid references
		},
		{
			name: "duplicate_node_ids",
			graph: &graph.Graph{
				Nodes: []graph.Node{
					{ID: "n1", Value: "Node 1"},
					{ID: "n1", Value: "Node 1 Duplicate"},
				},
				Edges: []graph.Edge{},
			},
			expectError: false, // Last one wins
		},
		{
			name: "self_loop",
			graph: &graph.Graph{
				Nodes: []graph.Node{
					{ID: "n1", Value: "Node 1"},
				},
				Edges: []graph.Edge{
					{ID: "e1", Source: "n1", Target: "n1"},
				},
			},
			expectError: false, // Self-loops are valid
		},
		{
			name: "multiple_edges_between_same_nodes",
			graph: &graph.Graph{
				Nodes: []graph.Node{
					{ID: "n1", Value: "Node 1"},
					{ID: "n2", Value: "Node 2"},
				},
				Edges: []graph.Edge{
					{ID: "e1", Source: "n1", Target: "n2"},
					{ID: "e2", Source: "n1", Target: "n2"},
					{ID: "e3", Source: "n1", Target: "n2"},
				},
			},
			expectError: false, // Multiple edges are valid
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Layout(tt.graph)
			if tt.expectError && err == nil {
				t.Error("Expected error but got none")
			}
			if !tt.expectError && err != nil {
				t.Errorf("Unexpected error: %v", err)
			}
		})
	}
}

// TestLayoutWithExtremeGraphSizes tests handling of edge cases
func TestLayoutWithExtremeGraphSizes(t *testing.T) {
	tests := []struct {
		name      string
		nodeCount int
		edgeCount int
	}{
		{name: "single_node", nodeCount: 1, edgeCount: 0},
		{name: "two_nodes", nodeCount: 2, edgeCount: 1},
		{name: "ten_nodes", nodeCount: 10, edgeCount: 9},
		{name: "fifty_nodes", nodeCount: 50, edgeCount: 49},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a chain of nodes
			nodes := make([]graph.Node, tt.nodeCount)
			for i := 0; i < tt.nodeCount; i++ {
				nodes[i] = graph.Node{
					ID:    string(rune('a' + i)),
					Value: "Node " + string(rune('a'+i)),
				}
			}

			edges := make([]graph.Edge, tt.edgeCount)
			for i := 0; i < tt.edgeCount; i++ {
				edges[i] = graph.Edge{
					ID:     "e" + string(rune('0'+i)),
					Source: string(rune('a' + i)),
					Target: string(rune('a' + i + 1)),
				}
			}

			g := &graph.Graph{Nodes: nodes, Edges: edges}
			err := Layout(g)
			if err != nil {
				t.Errorf("Layout failed for %d nodes: %v", tt.nodeCount, err)
			}

			// Verify all nodes have positions
			for _, node := range g.Nodes {
				if node.Position == nil {
					t.Errorf("Node %s missing position", node.ID)
				}
			}
		})
	}
}

// TestLayoutWithComplexGraphStructures tests complex graph topologies
func TestLayoutWithComplexGraphStructures(t *testing.T) {
	tests := []struct {
		name  string
		setup func() *graph.Graph
	}{
		{
			name: "fully_connected",
			setup: func() *graph.Graph {
				nodes := []graph.Node{
					{ID: "n1", Value: "Node 1"},
					{ID: "n2", Value: "Node 2"},
					{ID: "n3", Value: "Node 3"},
					{ID: "n4", Value: "Node 4"},
				}
				edges := []graph.Edge{}
				for i := 0; i < len(nodes); i++ {
					for j := i + 1; j < len(nodes); j++ {
						edges = append(edges, graph.Edge{
							ID:     nodes[i].ID + "-" + nodes[j].ID,
							Source: nodes[i].ID,
							Target: nodes[j].ID,
						})
					}
				}
				return &graph.Graph{Nodes: nodes, Edges: edges}
			},
		},
		{
			name: "binary_tree",
			setup: func() *graph.Graph {
				nodes := []graph.Node{
					{ID: "root", Value: "Root"},
					{ID: "l1", Value: "L1"},
					{ID: "r1", Value: "R1"},
					{ID: "l2", Value: "L2"},
					{ID: "l3", Value: "L3"},
					{ID: "r2", Value: "R2"},
					{ID: "r3", Value: "R3"},
				}
				edges := []graph.Edge{
					{ID: "e1", Source: "root", Target: "l1"},
					{ID: "e2", Source: "root", Target: "r1"},
					{ID: "e3", Source: "l1", Target: "l2"},
					{ID: "e4", Source: "l1", Target: "l3"},
					{ID: "e5", Source: "r1", Target: "r2"},
					{ID: "e6", Source: "r1", Target: "r3"},
				}
				return &graph.Graph{Nodes: nodes, Edges: edges}
			},
		},
		{
			name: "diamond",
			setup: func() *graph.Graph {
				return &graph.Graph{
					Nodes: []graph.Node{
						{ID: "top", Value: "Top"},
						{ID: "left", Value: "Left"},
						{ID: "right", Value: "Right"},
						{ID: "bottom", Value: "Bottom"},
					},
					Edges: []graph.Edge{
						{ID: "e1", Source: "top", Target: "left"},
						{ID: "e2", Source: "top", Target: "right"},
						{ID: "e3", Source: "left", Target: "bottom"},
						{ID: "e4", Source: "right", Target: "bottom"},
					},
				}
			},
		},
		{
			name: "star",
			setup: func() *graph.Graph {
				nodes := []graph.Node{{ID: "center", Value: "Center"}}
				edges := []graph.Edge{}
				for i := 0; i < 8; i++ {
					id := string(rune('a' + i))
					nodes = append(nodes, graph.Node{ID: id, Value: "Node " + id})
					edges = append(edges, graph.Edge{
						ID:     "e" + id,
						Source: "center",
						Target: id,
					})
				}
				return &graph.Graph{Nodes: nodes, Edges: edges}
			},
		},
		{
			name: "bidirectional_edges",
			setup: func() *graph.Graph {
				return &graph.Graph{
					Nodes: []graph.Node{
						{ID: "n1", Value: "Node 1"},
						{ID: "n2", Value: "Node 2"},
					},
					Edges: []graph.Edge{
						{ID: "e1", Source: "n1", Target: "n2"},
						{ID: "e2", Source: "n2", Target: "n1"},
					},
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := tt.setup()
			err := Layout(g)
			if err != nil {
				t.Fatalf("Layout failed: %v", err)
			}

			// Verify all nodes have valid positions
			for _, node := range g.Nodes {
				if node.Position == nil {
					t.Errorf("Node %s has no position", node.ID)
				} else if node.Position.X < 0 || node.Position.Y < 0 {
					t.Errorf("Node %s has invalid position: (%d, %d)",
						node.ID, node.Position.X, node.Position.Y)
				}
			}
		})
	}
}

// TestELKGraphMarshaling tests JSON marshaling edge cases
func TestELKGraphMarshaling(t *testing.T) {
	tests := []struct {
		name  string
		graph *graph.Graph
	}{
		{
			name: "special_characters_in_ids",
			graph: &graph.Graph{
				Nodes: []graph.Node{
					{ID: "node-1", Value: "Node 1"},
					{ID: "node_2", Value: "Node 2"},
					{ID: "node.3", Value: "Node 3"},
				},
				Edges: []graph.Edge{
					{ID: "edge-1", Source: "node-1", Target: "node_2"},
					{ID: "edge_2", Source: "node_2", Target: "node.3"},
				},
			},
		},
		{
			name: "unicode_in_values",
			graph: &graph.Graph{
				Nodes: []graph.Node{
					{ID: "n1", Value: "Node 世界"},
					{ID: "n2", Value: "Node 🌍"},
					{ID: "n3", Value: "Node Ñoño"},
				},
				Edges: []graph.Edge{
					{ID: "e1", Source: "n1", Target: "n2"},
				},
			},
		},
		{
			name: "empty_string_ids",
			graph: &graph.Graph{
				Nodes: []graph.Node{
					{ID: "", Value: "Empty ID"},
				},
				Edges: []graph.Edge{},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Try to layout - should handle gracefully
			err := Layout(tt.graph)
			// We don't require success, just no panic
			_ = err
		})
	}
}

// TestLayoutOptionsEdgeCases tests edge cases in layout options
func TestLayoutOptionsEdgeCases(t *testing.T) {
	_ = &graph.Graph{
		Nodes: []graph.Node{
			{ID: "n1", Value: "Node 1"},
			{ID: "n2", Value: "Node 2"},
		},
		Edges: []graph.Edge{
			{ID: "e1", Source: "n1", Target: "n2"},
		},
	}

	tests := []struct {
		name string
		opts LayoutOptions
	}{
		{
			name: "zero_spacing",
			opts: LayoutOptions{Direction: DirectionDown, NodeSpacing: 0},
		},
		{
			name: "negative_spacing",
			opts: LayoutOptions{Direction: DirectionDown, NodeSpacing: -10},
		},
		{
			name: "huge_spacing",
			opts: LayoutOptions{Direction: DirectionDown, NodeSpacing: 1000},
		},
		{
			name: "empty_direction",
			opts: LayoutOptions{Direction: "", NodeSpacing: 6},
		},
		{
			name: "invalid_direction",
			opts: LayoutOptions{Direction: "INVALID", NodeSpacing: 6},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a fresh graph for each test
			testGraph := &graph.Graph{
				Nodes: []graph.Node{
					{ID: "n1", Value: "Node 1"},
					{ID: "n2", Value: "Node 2"},
				},
				Edges: []graph.Edge{
					{ID: "e1", Source: "n1", Target: "n2"},
				},
			}

			err := LayoutWithOptions(testGraph, tt.opts)
			// Should handle gracefully, using defaults if needed
			if err != nil {
				t.Logf("Layout with %s returned error (expected): %v", tt.name, err)
			}
		})
	}
}

// TestLayoutConsistency tests that repeated layouts produce consistent results
func TestLayoutConsistency(t *testing.T) {
	g := &graph.Graph{
		Nodes: []graph.Node{
			{ID: "n1", Value: "Node 1"},
			{ID: "n2", Value: "Node 2"},
			{ID: "n3", Value: "Node 3"},
		},
		Edges: []graph.Edge{
			{ID: "e1", Source: "n1", Target: "n2"},
			{ID: "e2", Source: "n2", Target: "n3"},
		},
	}

	// First layout
	err1 := Layout(g)
	if err1 != nil {
		t.Fatalf("First layout failed: %v", err1)
	}

	positions1 := make(map[string]graph.Coordinate)
	for _, node := range g.Nodes {
		if node.Position != nil {
			positions1[node.ID] = *node.Position
		}
	}

	// Second layout
	err2 := Layout(g)
	if err2 != nil {
		t.Fatalf("Second layout failed: %v", err2)
	}

	// Verify positions are consistent
	for _, node := range g.Nodes {
		if node.Position == nil {
			t.Errorf("Node %s has no position after second layout", node.ID)
			continue
		}

		pos1, ok := positions1[node.ID]
		if !ok {
			t.Errorf("Node %s was not in first layout", node.ID)
			continue
		}

		// Positions should be the same (ELK is deterministic)
		if pos1.X != node.Position.X || pos1.Y != node.Position.Y {
			t.Errorf("Node %s position changed: (%d,%d) -> (%d,%d)",
				node.ID, pos1.X, pos1.Y, node.Position.X, node.Position.Y)
		}
	}
}

// TestELKGraphStructures tests ELK graph structure edge cases
func TestELKGraphStructures(t *testing.T) {
	t.Run("elk_graph_json_marshal", func(t *testing.T) {
		elkGraph := ELKGraph{
			ID: "test",
			LayoutOptions: map[string]interface{}{
				"elk.algorithm":        "mrtree",
				"elk.direction":        "DOWN",
				"elk.spacing.nodeNode": 20,
			},
			Children: []ELKNode{
				{ID: "n1", Width: 16, Height: 6, X: 0, Y: 0},
				{ID: "n2", Width: 16, Height: 6, X: 0, Y: 0},
			},
			Edges: []ELKEdge{
				{ID: "e1", Sources: []string{"n1"}, Targets: []string{"n2"}},
			},
		}

		data, err := json.Marshal(elkGraph)
		if err != nil {
			t.Fatalf("Failed to marshal ELK graph: %v", err)
		}

		var decoded ELKGraph
		err = json.Unmarshal(data, &decoded)
		if err != nil {
			t.Fatalf("Failed to unmarshal ELK graph: %v", err)
		}

		if decoded.ID != elkGraph.ID {
			t.Errorf("ID mismatch: %s != %s", decoded.ID, elkGraph.ID)
		}
	})
}
