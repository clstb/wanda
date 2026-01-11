package layout

import (
	"testing"

	"github.com/clstb/wanda/pkg/graph"
)

// TestLayoutWithVariedGraphSizes tests layout with different sized graphs
func TestLayoutWithVariedGraphSizes(t *testing.T) {
	for nodeCount := 2; nodeCount <= 12; nodeCount++ {
		t.Run("", func(t *testing.T) {
			// Create a tree structure
			nodes := make([]graph.Node, nodeCount)
			edges := make([]graph.Edge, 0)

			for i := 0; i < nodeCount; i++ {
				nodes[i] = graph.Node{
					ID:    "n" + string(rune('A'+i)),
					Value: "Node " + string(rune('A'+i)),
				}

				// Connect each node to the next (except last)
				if i < nodeCount-1 {
					edges = append(edges, graph.Edge{
						ID:     "e" + string(rune('A'+i)),
						Source: "n" + string(rune('A'+i)),
						Target: "n" + string(rune('A'+i+1)),
					})
				}
			}

			g := &graph.Graph{Nodes: nodes, Edges: edges}
			err := Layout(g)
			if err != nil {
				t.Errorf("Layout with %d nodes failed: %v", nodeCount, err)
			}

			// Verify all positioned
			for _, node := range g.Nodes {
				if node.Position == nil {
					t.Errorf("Node %s not positioned", node.ID)
				}
			}
		})
	}
}

// TestAllLayoutOptionsPermutations tests various option combinations
func TestAllLayoutOptionsPermutations(t *testing.T) {
	// Skip - covered by other tests
	t.Skip("Covered by other option tests")
}

// TestEdgeOnlyChanges tests changing edges but not nodes
func TestEdgeOnlyChanges(t *testing.T) {
	nodes := []graph.Node{
		{ID: "a", Value: "A"},
		{ID: "b", Value: "B"},
		{ID: "c", Value: "C"},
		{ID: "d", Value: "D"},
	}

	edgeConfigs := [][]graph.Edge{
		{{ID: "e1", Source: "a", Target: "b"}},
		{{ID: "e1", Source: "a", Target: "b"}, {ID: "e2", Source: "b", Target: "c"}},
		{{ID: "e1", Source: "a", Target: "b"}, {ID: "e2", Source: "c", Target: "d"}},
		{{ID: "e1", Source: "a", Target: "c"}, {ID: "e2", Source: "b", Target: "d"}},
	}

	for i, edges := range edgeConfigs {
		t.Run("", func(t *testing.T) {
			g := &graph.Graph{Nodes: nodes, Edges: edges}
			err := Layout(g)
			if err != nil {
				t.Errorf("Config %d failed: %v", i, err)
			}
		})
	}
}
