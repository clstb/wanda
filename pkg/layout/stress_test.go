package layout

import (
	"testing"

	"github.com/clstb/wanda/pkg/graph"
)

// TestLayoutStressTests pushes the layout engine with extreme scenarios
func TestLayoutStressTests(t *testing.T) {
	tests := []struct {
		name  string
		graph *graph.Graph
	}{
		{
			name: "100_nodes_chain",
			graph: func() *graph.Graph {
				const n = 100
				nodes := make([]graph.Node, n)
				edges := make([]graph.Edge, n-1)
				for i := 0; i < n; i++ {
					nodes[i] = graph.Node{
						ID:    "node" + string(rune('A'+i/26)) + string(rune('A'+i%26)),
						Value: "Node",
					}
					if i > 0 {
						edges[i-1] = graph.Edge{
							ID:     "edge" + string(rune('A'+i/26)) + string(rune('A'+i%26)),
							Source: nodes[i-1].ID,
							Target: nodes[i].ID,
						}
					}
				}
				return &graph.Graph{Nodes: nodes, Edges: edges}
			}(),
		},
		{
			name: "dense_graph_10_nodes",
			graph: func() *graph.Graph {
				const n = 10
				nodes := make([]graph.Node, n)
				edges := make([]graph.Edge, 0)
				for i := 0; i < n; i++ {
					nodes[i] = graph.Node{
						ID:    "n" + string(rune('A'+i)),
						Value: "Node",
					}
					// Connect to all subsequent nodes
					for j := i + 1; j < n; j++ {
						edges = append(edges, graph.Edge{
							ID:     "e" + string(rune('A'+i)) + string(rune('A'+j)),
							Source: nodes[i].ID,
							Target: nodes[j].ID,
						})
					}
				}
				return &graph.Graph{Nodes: nodes, Edges: edges}
			}(),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := Layout(tt.graph)
			if err != nil {
				t.Logf("Layout returned error: %v", err)
			} else {
				// Verify all nodes positioned
				positioned := 0
				for _, node := range tt.graph.Nodes {
					if node.Position != nil {
						positioned++
					}
				}
				if positioned != len(tt.graph.Nodes) {
					t.Errorf("Only %d/%d nodes positioned", positioned, len(tt.graph.Nodes))
				}
			}
		})
	}
}

// TestLayoutWithZeroLengthStrings tests empty strings in graph
func TestLayoutWithZeroLengthStrings(t *testing.T) {
	g := &graph.Graph{
		Nodes: []graph.Node{
			{ID: " ", Value: " "},
			{ID: "  ", Value: "  "},
		},
		Edges: []graph.Edge{
			{ID: " ", Source: " ", Target: "  "},
		},
	}

	// May fail or succeed, but shouldn't panic
	_ = Layout(g)
}

// TestLayoutDefault tests the default Layout function
func TestLayoutDefault(t *testing.T) {
	// Call Layout() which uses defaults
	for i := 0; i < 10; i++ {
		g := &graph.Graph{
			Nodes: []graph.Node{
				{ID: "node1", Value: "N1"},
				{ID: "node2", Value: "N2"},
			},
			Edges: []graph.Edge{
				{ID: "edge1", Source: "node1", Target: "node2"},
			},
		}

		err := Layout(g)
		if err != nil {
			t.Errorf("Layout() call %d failed: %v", i, err)
		}
	}
}
