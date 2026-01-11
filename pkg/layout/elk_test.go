package layout

import (
	"testing"

	"github.com/clstb/wanda/pkg/graph"
)

func TestELKLayout(t *testing.T) {
	g := &graph.Graph{
		Nodes: []graph.Node{
			{ID: "n1", Value: "Node 1"},
			{ID: "n2", Value: "Node 2"},
			{ID: "n3", Value: "Node 3"},
		},
		Edges: []graph.Edge{
			{ID: "e1", Source: "n1", Target: "n2"},
			{ID: "e2", Source: "n1", Target: "n3"},
		},
	}

	err := Layout(g)
	if err != nil {
		t.Fatalf("Layout failed: %v", err)
	}

	// Verify positions are set
	for _, node := range g.Nodes {
		if node.Position == nil {
			t.Errorf("Node %s has no position", node.ID)
		} else {
			t.Logf("Node %s: (%d, %d)", node.ID, node.Position.X, node.Position.Y)
		}
	}

	// Note: We don't use ELK edge paths anymore - edges are computed client-side
	// This matches Cosmo's approach
}

func TestELKLayoutWithCycle(t *testing.T) {
	g := &graph.Graph{
		Nodes: []graph.Node{
			{ID: "n1", Value: "Node 1"},
			{ID: "n2", Value: "Node 2"},
			{ID: "n3", Value: "Node 3"},
		},
		Edges: []graph.Edge{
			{ID: "e1", Source: "n1", Target: "n2"},
			{ID: "e2", Source: "n2", Target: "n3"},
			{ID: "e3", Source: "n3", Target: "n1"}, // Cycle!
		},
	}

	err := Layout(g)
	if err != nil {
		t.Fatalf("Layout failed with cycle: %v", err)
	}

	// Verify all nodes positioned despite cycle
	for _, node := range g.Nodes {
		if node.Position == nil {
			t.Errorf("Node %s has no position", node.ID)
		}
	}
}
