package layout

import (
	"fmt"
	"testing"

	"github.com/clstb/wanda/pkg/graph"
)

// TestLayoutWithOptions_ErrorCases tests error handling in LayoutWithOptions
func TestLayoutWithOptions_ErrorCases(t *testing.T) {
	t.Run("empty graph", func(t *testing.T) {
		g := &graph.Graph{Nodes: []graph.Node{}, Edges: []graph.Edge{}}
		err := LayoutWithOptions(g, DefaultLayoutOptions())
		// Empty graph should not error, just return early
		if err != nil {
			t.Errorf("Expected no error for empty graph, got: %v", err)
		}
	})

	t.Run("graph with no edges", func(t *testing.T) {
		g := &graph.Graph{
			Nodes: []graph.Node{
				{ID: "n1", Value: "Node 1"},
				{ID: "n2", Value: "Node 2"},
			},
			Edges: []graph.Edge{},
		}
		err := LayoutWithOptions(g, DefaultLayoutOptions())
		if err != nil {
			t.Errorf("Expected no error for graph with no edges, got: %v", err)
		}
		// Verify nodes have positions
		for _, node := range g.Nodes {
			if node.Position == nil {
				t.Errorf("Node %s should have a position", node.ID)
			}
		}
	})
}

// TestLayoutWithOptions_DifferentDirections tests all layout directions
func TestLayoutWithOptions_DifferentDirections(t *testing.T) {
	directions := []struct {
		name string
		dir  Direction
	}{
		{"down", DirectionDown},
		{"up", DirectionUp},
		{"left", DirectionLeft},
		{"right", DirectionRight},
	}

	for _, tc := range directions {
		t.Run(tc.name, func(t *testing.T) {
			g := &graph.Graph{
				Nodes: []graph.Node{
					{ID: "n1", Value: "Node 1"},
					{ID: "n2", Value: "Node 2"},
				},
				Edges: []graph.Edge{
					{ID: "e1", Source: "n1", Target: "n2"},
				},
			}

			opts := DefaultLayoutOptions()
			opts.Direction = tc.dir
			err := LayoutWithOptions(g, opts)
			if err != nil {
				t.Errorf("Layout failed for direction %s: %v", tc.name, err)
			}

			// Verify positions are set
			if g.Nodes[0].Position == nil || g.Nodes[1].Position == nil {
				t.Errorf("Nodes should have positions for direction %s", tc.name)
			}
		})
	}
}

// TestLayoutWithOptions_CustomNodeSpacing tests custom node spacing
func TestLayoutWithOptions_CustomNodeSpacing(t *testing.T) {
	spacings := []int{5, 10, 20, 50}

	for _, spacing := range spacings {
		t.Run(fmt.Sprintf("spacing_%d", spacing), func(t *testing.T) {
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

			opts := DefaultLayoutOptions()
			opts.NodeSpacing = spacing
			err := LayoutWithOptions(g, opts)
			if err != nil {
				t.Errorf("Layout failed with spacing %d: %v", spacing, err)
			}

			// Verify all nodes have positions
			for _, node := range g.Nodes {
				if node.Position == nil {
					t.Errorf("Node %s should have a position", node.ID)
				}
			}
		})
	}
}

// TestLayoutViaEmbedded_ComplexGraph tests embedded binary with complex graphs
func TestLayoutViaEmbedded_ComplexGraph(t *testing.T) {
	t.Run("large graph", func(t *testing.T) {
		// Create a larger graph to test performance
		nodes := make([]graph.Node, 20)
		for i := 0; i < 20; i++ {
			nodes[i] = graph.Node{
				ID:    string(rune('A' + i)),
				Value: "Node " + string(rune('A'+i)),
			}
		}

		// Create a tree structure
		edges := make([]graph.Edge, 0)
		for i := 0; i < 19; i++ {
			edges = append(edges, graph.Edge{
				ID:     "e" + string(rune('0'+i)),
				Source: string(rune('A' + i/2)),
				Target: string(rune('A' + i)),
			})
		}

		g := &graph.Graph{Nodes: nodes, Edges: edges}
		err := Layout(g)
		if err != nil {
			t.Fatalf("Layout failed for large graph: %v", err)
		}

		// Verify all nodes positioned
		for _, node := range g.Nodes {
			if node.Position == nil {
				t.Errorf("Node %s should have a position", node.ID)
			}
		}
	})

	t.Run("disconnected components", func(t *testing.T) {
		g := &graph.Graph{
			Nodes: []graph.Node{
				{ID: "a1", Value: "A1"},
				{ID: "a2", Value: "A2"},
				{ID: "b1", Value: "B1"},
				{ID: "b2", Value: "B2"},
			},
			Edges: []graph.Edge{
				{ID: "e1", Source: "a1", Target: "a2"},
				{ID: "e2", Source: "b1", Target: "b2"},
				// No edges between components
			},
		}

		err := Layout(g)
		if err != nil {
			t.Fatalf("Layout failed for disconnected graph: %v", err)
		}

		// Verify all nodes positioned
		for _, node := range g.Nodes {
			if node.Position == nil {
				t.Errorf("Node %s should have a position", node.ID)
			}
		}
	})

	t.Run("single node", func(t *testing.T) {
		g := &graph.Graph{
			Nodes: []graph.Node{
				{ID: "single", Value: "Single Node"},
			},
			Edges: []graph.Edge{},
		}

		err := Layout(g)
		if err != nil {
			t.Fatalf("Layout failed for single node: %v", err)
		}

		if g.Nodes[0].Position == nil {
			t.Error("Single node should have a position")
		}
	})
}

// TestDefaultLayoutOptions verifies default values
func TestDefaultLayoutOptions(t *testing.T) {
	opts := DefaultLayoutOptions()

	if opts.Direction != DirectionDown {
		t.Errorf("Expected default direction to be DirectionDown, got %v", opts.Direction)
	}

	if opts.NodeSpacing != 6 {
		t.Errorf("Expected default node spacing to be 6, got %d", opts.NodeSpacing)
	}
}

// TestLayout_UsesDefaultOptions verifies Layout uses default options
func TestLayout_UsesDefaultOptions(t *testing.T) {
	g := &graph.Graph{
		Nodes: []graph.Node{
			{ID: "n1", Value: "Node 1"},
			{ID: "n2", Value: "Node 2"},
		},
		Edges: []graph.Edge{
			{ID: "e1", Source: "n1", Target: "n2"},
		},
	}

	err := Layout(g)
	if err != nil {
		t.Fatalf("Layout failed: %v", err)
	}

	// Verify nodes have positions
	for _, node := range g.Nodes {
		if node.Position == nil {
			t.Errorf("Node %s should have a position", node.ID)
		}
	}
}
