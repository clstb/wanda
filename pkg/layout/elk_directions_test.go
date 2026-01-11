package layout

import (
	"testing"

	"github.com/clstb/wanda/pkg/graph"
)

// TestLayoutWithDirectionRight tests that left-to-right layout works
func TestLayoutWithDirectionRight(t *testing.T) {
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

	opts := LayoutOptions{
		Direction:   DirectionRight,
		NodeSpacing: 6,
	}

	err := LayoutWithOptions(g, opts)
	if err != nil {
		t.Fatalf("LayoutWithOptions failed: %v", err)
	}

	// Verify positions exist
	for _, node := range g.Nodes {
		if node.Position == nil {
			t.Errorf("Node %s has no position", node.ID)
		}
	}

	// In RIGHT layout, n1 (root) should have smaller X than children
	n1 := g.Nodes[0]
	n2 := g.Nodes[1]
	n3 := g.Nodes[2]

	if n1.Position.X >= n2.Position.X {
		t.Errorf("Expected n1.X < n2.X for RIGHT layout, got n1.X=%d, n2.X=%d",
			n1.Position.X, n2.Position.X)
	}
	if n1.Position.X >= n3.Position.X {
		t.Errorf("Expected n1.X < n3.X for RIGHT layout, got n1.X=%d, n3.X=%d",
			n1.Position.X, n3.Position.X)
	}

	t.Logf("RIGHT layout verified:")
	t.Logf("  Node n1: (%d, %d)", n1.Position.X, n1.Position.Y)
	t.Logf("  Node n2: (%d, %d)", n2.Position.X, n2.Position.Y)
	t.Logf("  Node n3: (%d, %d)", n3.Position.X, n3.Position.Y)
}

// TestLayoutWithDirectionLeft tests that right-to-left layout works
func TestLayoutWithDirectionLeft(t *testing.T) {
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

	opts := LayoutOptions{
		Direction:   DirectionLeft,
		NodeSpacing: 6,
	}

	err := LayoutWithOptions(g, opts)
	if err != nil {
		t.Fatalf("LayoutWithOptions failed: %v", err)
	}

	// Verify positions exist
	for _, node := range g.Nodes {
		if node.Position == nil {
			t.Errorf("Node %s has no position", node.ID)
		}
	}

	// In LEFT layout, n1 (root) should have larger X than children
	n1 := g.Nodes[0]
	n2 := g.Nodes[1]
	n3 := g.Nodes[2]

	if n1.Position.X <= n2.Position.X {
		t.Errorf("Expected n1.X > n2.X for LEFT layout, got n1.X=%d, n2.X=%d",
			n1.Position.X, n2.Position.X)
	}
	if n1.Position.X <= n3.Position.X {
		t.Errorf("Expected n1.X > n3.X for LEFT layout, got n1.X=%d, n3.X=%d",
			n1.Position.X, n3.Position.X)
	}

	t.Logf("LEFT layout verified:")
	t.Logf("  Node n1: (%d, %d)", n1.Position.X, n1.Position.Y)
	t.Logf("  Node n2: (%d, %d)", n2.Position.X, n2.Position.Y)
	t.Logf("  Node n3: (%d, %d)", n3.Position.X, n3.Position.Y)
}

// TestLayoutWithDirectionUp tests that bottom-to-top layout works
func TestLayoutWithDirectionUp(t *testing.T) {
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

	opts := LayoutOptions{
		Direction:   DirectionUp,
		NodeSpacing: 6,
	}

	err := LayoutWithOptions(g, opts)
	if err != nil {
		t.Fatalf("LayoutWithOptions failed: %v", err)
	}

	// Verify positions exist
	for _, node := range g.Nodes {
		if node.Position == nil {
			t.Errorf("Node %s has no position", node.ID)
		}
	}

	// In UP layout, n1 (root) should have larger Y than children
	n1 := g.Nodes[0]
	n2 := g.Nodes[1]
	n3 := g.Nodes[2]

	if n1.Position.Y <= n2.Position.Y {
		t.Errorf("Expected n1.Y > n2.Y for UP layout, got n1.Y=%d, n2.Y=%d",
			n1.Position.Y, n2.Position.Y)
	}
	if n1.Position.Y <= n3.Position.Y {
		t.Errorf("Expected n1.Y > n3.Y for UP layout, got n1.Y=%d, n3.Y=%d",
			n1.Position.Y, n3.Position.Y)
	}

	t.Logf("UP layout verified:")
	t.Logf("  Node n1: (%d, %d)", n1.Position.X, n1.Position.Y)
	t.Logf("  Node n2: (%d, %d)", n2.Position.X, n2.Position.Y)
	t.Logf("  Node n3: (%d, %d)", n3.Position.X, n3.Position.Y)
}
