package tui

import (
	"testing"

	"github.com/clstb/wanda/pkg/graph"
)

func TestComputeEdgePathWithAvoidance(t *testing.T) {
	// Create scenario: nodes vertically aligned
	// n1 at (40, 10), n2 at (40, 30), n3 at (40, 50)
	// Edge from n1 to n3 should avoid n2

	nodes := []graph.Node{
		{ID: "n1", Value: "Node 1"},
		{ID: "n2", Value: "Node 2"},
		{ID: "n3", Value: "Node 3"},
	}

	positions := NodePositions{
		"n1": {X: 40, Y: 10},
		"n2": {X: 40, Y: 30},
		"n3": {X: 40, Y: 50},
	}

	// Edge connection points (center of nodes, Y+1)
	source := graph.Coordinate{X: 40 + TotalNodeWidth/2, Y: 11}
	target := graph.Coordinate{X: 40 + TotalNodeWidth/2, Y: 51}

	// Compute path
	path := computeEdgePathWithAvoidance(source, target, nodes, positions)

	// Check that path doesn't pass through n2
	// n2 bounds: X:[40, 58), Y:[28, 35)
	n2MinX, n2MinY, n2MaxX, n2MaxY := getNodeBoundingBox(positions["n2"])

	t.Logf("n2 bounding box: [%d,%d) x [%d,%d)", n2MinX, n2MaxX, n2MinY, n2MaxY)
	t.Logf("Path has %d points", len(path))

	for i, p := range path {
		// Skip start and end
		if (p.X == source.X && p.Y == source.Y) || (p.X == target.X && p.Y == target.Y) {
			continue
		}

		if p.X >= n2MinX && p.X < n2MaxX && p.Y >= n2MinY && p.Y < n2MaxY {
			t.Errorf("Path point %d (%d,%d) intersects with n2 bounding box", i, p.X, p.Y)
		}
	}

	// Verify path goes around (should have horizontal offset)
	hasHorizontalDetour := false
	for _, p := range path {
		if p.X != source.X && p.X != target.X {
			hasHorizontalDetour = true
			break
		}
	}

	if !hasHorizontalDetour {
		t.Error("Path should have horizontal detour to avoid n2, but appears to go straight down")
	}
}
