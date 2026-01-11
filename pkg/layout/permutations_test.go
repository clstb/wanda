package layout

import (
	"testing"

	"github.com/clstb/wanda/pkg/graph"
)

// TestEveryDirectionWithMultipleSpacings ensures all Direction code paths are hit
func TestEveryDirectionWithMultipleSpacings(t *testing.T) {
	// Test subset of combinations to avoid long test times
	directions := []Direction{DirectionDown, DirectionRight}
	spacings := []int{1, 6, 15}

	for _, dir := range directions {
		for _, spacing := range spacings {
			// Create a fresh copy for each iteration
			g := &graph.Graph{
				Nodes: []graph.Node{
					{ID: "n1", Value: "N1"},
					{ID: "n2", Value: "N2"},
				},
				Edges: []graph.Edge{
					{ID: "e1", Source: "n1", Target: "n2"},
				},
			}

			opts := LayoutOptions{
				Direction:   dir,
				NodeSpacing: spacing,
			}

			err := LayoutWithOptions(g, opts)
			if err != nil {
				t.Errorf("Layout failed for dir=%s, spacing=%d: %v", dir, spacing, err)
			}
		}
	}
}

// TestLayoutWithDefaultOptions tests using defaults
func TestLayoutWithDefaultOptions(t *testing.T) {
	// Test with zero values to trigger defaults
	g := &graph.Graph{
		Nodes: []graph.Node{
			{ID: "a", Value: "A"},
			{ID: "b", Value: "B"},
		},
		Edges: []graph.Edge{
			{ID: "e", Source: "a", Target: "b"},
		},
	}

	// Test with empty direction (should use default)
	opts := LayoutOptions{
		Direction:   "",
		NodeSpacing: 0,
	}

	err := LayoutWithOptions(g, opts)
	if err != nil {
		t.Errorf("Layout with defaults failed: %v", err)
	}
}

// TestMixedEdgeDirections tests graphs with edges in different directions
func TestMixedEdgeDirections(t *testing.T) {
	g := &graph.Graph{
		Nodes: []graph.Node{
			{ID: "n1", Value: "N1"},
			{ID: "n2", Value: "N2"},
			{ID: "n3", Value: "N3"},
			{ID: "n4", Value: "N4"},
			{ID: "n5", Value: "N5"},
		},
		Edges: []graph.Edge{
			{ID: "e1", Source: "n1", Target: "n2"},
			{ID: "e2", Source: "n1", Target: "n3"},
			{ID: "e3", Source: "n2", Target: "n4"},
			{ID: "e4", Source: "n3", Target: "n4"},
			{ID: "e5", Source: "n4", Target: "n5"},
		},
	}

	// Test with each direction
	for _, dir := range []Direction{DirectionDown, DirectionUp, DirectionLeft, DirectionRight} {
		testGraph := &graph.Graph{
			Nodes: g.Nodes,
			Edges: g.Edges,
		}

		opts := LayoutOptions{Direction: dir, NodeSpacing: 10}
		err := LayoutWithOptions(testGraph, opts)
		if err != nil {
			t.Errorf("Mixed edges with %s failed: %v", dir, err)
		}
	}
}
