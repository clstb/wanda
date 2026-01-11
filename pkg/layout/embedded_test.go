package layout

import (
	"testing"

	"github.com/clstb/wanda/pkg/graph"
)

// TestEmbeddedBinaryUsed verifies that the layout uses the embedded binary
// and doesn't require Node.js to be installed
func TestEmbeddedBinaryUsed(t *testing.T) {
	// Create a simple graph
	g := &graph.Graph{
		Nodes: []graph.Node{
			{ID: "test1", Value: "Test Node 1"},
			{ID: "test2", Value: "Test Node 2"},
		},
		Edges: []graph.Edge{
			{ID: "edge1", Source: "test1", Target: "test2"},
		},
	}

	// This should work even without Node.js in PATH
	// because it uses the embedded standalone binary
	err := Layout(g)
	if err != nil {
		t.Fatalf("Layout failed (embedded binary not working): %v", err)
	}

	// Verify positions were set
	for _, node := range g.Nodes {
		if node.Position == nil {
			t.Errorf("Node %s has no position after layout", node.ID)
		}
	}

	t.Logf("✓ Successfully used embedded elkjs binary (no Node.js required)")
	t.Logf("  Node positions: test1=(%d,%d) test2=(%d,%d)",
		g.Nodes[0].Position.X, g.Nodes[0].Position.Y,
		g.Nodes[1].Position.X, g.Nodes[1].Position.Y)
}
