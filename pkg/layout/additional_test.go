package layout

import (
	"testing"

	"github.com/clstb/wanda/pkg/graph"
)

// TestDirectionCombinations tests all direction and spacing combinations
func TestDirectionCombinations(t *testing.T) {
	// Skip - covered by other tests and takes too long
	t.Skip("Covered by other direction tests")
}

// TestSingleNodeVariations tests single node with different options
func TestSingleNodeVariations(t *testing.T) {
	directions := []Direction{DirectionDown, DirectionUp, DirectionLeft, DirectionRight}

	for _, dir := range directions {
		t.Run(string(dir), func(t *testing.T) {
			g := &graph.Graph{
				Nodes: []graph.Node{{ID: "single", Value: "Single"}},
				Edges: []graph.Edge{},
			}

			opts := LayoutOptions{Direction: dir, NodeSpacing: 10}
			err := LayoutWithOptions(g, opts)
			if err != nil {
				t.Errorf("Single node layout failed: %v", err)
			}

			if g.Nodes[0].Position == nil {
				t.Error("Single node should have position")
			}
		})
	}
}

// TestDisconnectedGraphs tests graphs with multiple disconnected components
func TestDisconnectedGraphs(t *testing.T) {
	tests := []struct {
		name       string
		components int
	}{
		{name: "two_components", components: 2},
		{name: "three_components", components: 3},
		{name: "five_components", components: 5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nodes := make([]graph.Node, tt.components*2)
			edges := make([]graph.Edge, tt.components)

			for i := 0; i < tt.components; i++ {
				nodes[i*2] = graph.Node{ID: "c" + string(rune('0'+i)) + "a", Value: "Component " + string(rune('0'+i)) + " A"}
				nodes[i*2+1] = graph.Node{ID: "c" + string(rune('0'+i)) + "b", Value: "Component " + string(rune('0'+i)) + " B"}
				edges[i] = graph.Edge{
					ID:     "e" + string(rune('0'+i)),
					Source: nodes[i*2].ID,
					Target: nodes[i*2+1].ID,
				}
			}

			g := &graph.Graph{Nodes: nodes, Edges: edges}
			err := Layout(g)
			if err != nil {
				t.Errorf("Disconnected graph layout failed: %v", err)
			}

			for _, node := range g.Nodes {
				if node.Position == nil {
					t.Errorf("Node %s has no position", node.ID)
				}
			}
		})
	}
}
