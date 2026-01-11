package tui

import (
	"testing"

	"github.com/clstb/wanda/pkg/graph"
	"github.com/clstb/wanda/pkg/layout"
	"github.com/clstb/wanda/pkg/tui/theme"
)

// TestHorizontalLayout_EdgeRouting tests that edges route horizontally between nodes
// in horizontal layouts, not vertically through them
func TestHorizontalLayout_EdgeRouting(t *testing.T) {
	canvas := make([][]Cell, 100)
	for i := range canvas {
		canvas[i] = make([]Cell, 200)
		for j := range canvas[i] {
			canvas[i][j] = Cell{Char: ' ', Style: StyleNormal}
		}
	}

	edge := graph.Edge{ID: "e1", Source: "n1", Target: "n2"}

	// Two nodes side-by-side (horizontal layout scenario)
	// n1 at (20, 30), n2 at (60, 30) - same Y, different X
	sourcePos := Position{X: 20, Y: 30}
	targetPos := Position{X: 60, Y: 30}

	styles := theme.NewStyles(theme.Get("aura"))

	// Test DirectionRight - edges should route horizontally
	drawEdge(canvas, edge, sourcePos, targetPos, styles, false, nil, nil, layout.DirectionRight)

	// For horizontal routing, the path should be mostly horizontal
	// Source exits from right side: X = 20 + 18 = 38
	// Target enters from left: X = 60 - 1 = 59
	// Y = 30 + 1 = 31 (center of value frame)

	sourceExitX := sourcePos.X + TotalNodeWidth // 38
	targetEntryX := targetPos.X - 1             // 59
	edgeY := sourcePos.Y + 1                    // 31

	// Check that there's a horizontal line between the two nodes at Y=31
	horizontalCharsFound := 0
	for x := sourceExitX; x <= targetEntryX; x++ {
		char := canvas[edgeY][x].Char
		if char == '─' || char == '━' {
			horizontalCharsFound++
		}
	}

	if horizontalCharsFound < 10 {
		t.Errorf("Expected horizontal edge routing for DirectionRight layout, but found only %d horizontal chars at Y=%d",
			horizontalCharsFound, edgeY)
		t.Logf("Canvas around edge area (Y=%d, X=%d to %d):", edgeY, sourceExitX, targetEntryX)
		for y := edgeY - 2; y <= edgeY+2; y++ {
			if y >= 0 && y < len(canvas) {
				line := ""
				for x := sourceExitX - 2; x <= targetEntryX+2 && x < len(canvas[y]); x++ {
					if x >= 0 {
						line += string(canvas[y][x].Char)
					}
				}
				t.Logf("  Y=%d: %s", y, line)
			}
		}
	}

	// Ensure edge does NOT route vertically through the middle of source/target nodes
	midX := (sourcePos.X + targetPos.X) / 2
	verticalCharsAtMid := 0
	for y := sourcePos.Y; y <= sourcePos.Y+FrameHeight; y++ {
		char := canvas[y][midX].Char
		if char == '│' || char == '┃' {
			verticalCharsAtMid++
		}
	}

	if verticalCharsAtMid > 0 {
		t.Errorf("Found unexpected vertical routing through nodes: %d vertical chars at X=%d",
			verticalCharsAtMid, midX)
	}
}
