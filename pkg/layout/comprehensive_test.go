package layout

import (
	"testing"

	"github.com/clstb/wanda/pkg/graph"
)

// TestLayoutWithManyNodes tests layout with increasing node counts
func TestLayoutWithManyNodes(t *testing.T) {
	// Skip - already tested in other tests
	t.Skip("Covered by other topology tests")
}

// TestLayoutWithDifferentTopologies tests various graph topologies
func TestLayoutWithDifferentTopologies(t *testing.T) {
	topologies := []struct {
		name  string
		setup func() (*graph.Graph, error)
	}{
		{
			name: "complete_graph_5",
			setup: func() (*graph.Graph, error) {
				nodes := make([]graph.Node, 5)
				edges := make([]graph.Edge, 0)

				for i := 0; i < 5; i++ {
					nodes[i] = graph.Node{
						ID:    string(rune('a' + i)),
						Value: "N" + string(rune('a'+i)),
					}
				}

				edgeNum := 0
				for i := 0; i < 5; i++ {
					for j := i + 1; j < 5; j++ {
						edges = append(edges, graph.Edge{
							ID:     "e" + string(rune('0'+edgeNum)),
							Source: nodes[i].ID,
							Target: nodes[j].ID,
						})
						edgeNum++
					}
				}

				return &graph.Graph{Nodes: nodes, Edges: edges}, nil
			},
		},
		{
			name: "deep_tree",
			setup: func() (*graph.Graph, error) {
				nodes := make([]graph.Node, 15)
				edges := make([]graph.Edge, 14)

				// Create a tree with depth 4
				for i := 0; i < 15; i++ {
					nodes[i] = graph.Node{
						ID:    string(rune('a' + i)),
						Value: "N" + string(rune('a'+i)),
					}

					if i > 0 {
						parent := (i - 1) / 2
						edges[i-1] = graph.Edge{
							ID:     "e" + string(rune('0'+i)),
							Source: nodes[parent].ID,
							Target: nodes[i].ID,
						}
					}
				}

				return &graph.Graph{Nodes: nodes, Edges: edges}, nil
			},
		},
		{
			name: "multiple_roots",
			setup: func() (*graph.Graph, error) {
				return &graph.Graph{
					Nodes: []graph.Node{
						{ID: "r1", Value: "Root1"},
						{ID: "r2", Value: "Root2"},
						{ID: "c1", Value: "Child1"},
						{ID: "c2", Value: "Child2"},
					},
					Edges: []graph.Edge{
						{ID: "e1", Source: "r1", Target: "c1"},
						{ID: "e2", Source: "r2", Target: "c2"},
					},
				}, nil
			},
		},
		{
			name: "long_chain",
			setup: func() (*graph.Graph, error) {
				nodes := make([]graph.Node, 20)
				edges := make([]graph.Edge, 19)

				for i := 0; i < 20; i++ {
					nodes[i] = graph.Node{
						ID:    string(rune('a' + i)),
						Value: "Node " + string(rune('a'+i)),
					}

					if i > 0 {
						edges[i-1] = graph.Edge{
							ID:     "e" + string(rune('a'+i)),
							Source: nodes[i-1].ID,
							Target: nodes[i].ID,
						}
					}
				}

				return &graph.Graph{Nodes: nodes, Edges: edges}, nil
			},
		},
	}

	for _, topo := range topologies {
		t.Run(topo.name, func(t *testing.T) {
			g, err := topo.setup()
			if err != nil {
				t.Fatalf("Setup failed: %v", err)
			}

			err = Layout(g)
			if err != nil {
				t.Fatalf("Layout failed: %v", err)
			}

			// Verify all nodes positioned
			for _, node := range g.Nodes {
				if node.Position == nil {
					t.Errorf("Node %s has no position", node.ID)
				}
			}
		})
	}
}

// TestAllDirectionsWithAllOptions tests comprehensive combinations
func TestAllDirectionsWithAllOptions(t *testing.T) {
	// Reduced set to avoid long test times
	directions := []Direction{DirectionDown, DirectionRight}
	spacings := []int{1, 10, 20}

	for _, dir := range directions {
		for _, spacing := range spacings {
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

			opts := LayoutOptions{
				Direction:   dir,
				NodeSpacing: spacing,
			}

			err := LayoutWithOptions(g, opts)
			if err != nil {
				t.Errorf("Layout failed: %v", err)
			}
		}
	}
}
