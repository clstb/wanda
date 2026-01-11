package tui

import (
	"testing"

	"github.com/clstb/wanda/pkg/graph"
	"github.com/clstb/wanda/pkg/layout"
	"github.com/clstb/wanda/pkg/tui/theme"
)

// TestDrawEdge_HorizontalLayout tests that edges connect at the sides of nodes for horizontal layouts
func TestDrawEdge_HorizontalLayout(t *testing.T) {
	canvas := make([][]Cell, 100)
	for i := range canvas {
		canvas[i] = make([]Cell, 200)
		for j := range canvas[i] {
			canvas[i][j] = Cell{Char: ' ', Style: StyleNormal}
		}
	}

	edge := graph.Edge{ID: "e1", Source: "n1", Target: "n2"}

	// Source node at (20, 20), Target node at (60, 20) - same Y, different X
	sourcePos := Position{X: 20, Y: 20}
	targetPos := Position{X: 60, Y: 20}

	styles := theme.NewStyles(theme.Get("aura"))

	// Test DirectionRight - edges should connect at sides
	drawEdge(canvas, edge, sourcePos, targetPos, styles, false, nil, nil, layout.DirectionRight)

	// For right direction:
	// - Source edge should start at X = sourcePos.X + TotalNodeWidth (right side of source)
	// - Target edge should end at X = targetPos.X - 1 (just before target's left edge)
	// Y should be sourcePos.Y + 1 (center of value frame)

	sourceEdgeX := sourcePos.X + TotalNodeWidth // = 20 + 18 = 38
	sourceEdgeY := sourcePos.Y + 1              // = 21
	targetEdgeX := targetPos.X - 1              // = 59
	_ = targetEdgeX                             // Used in loop below

	// Check if horizontal line is drawn between the two points at Y=21
	foundHorizontalLine := false
	for x := sourceEdgeX; x <= targetEdgeX; x++ {
		if canvas[sourceEdgeY][x].Char == '─' {
			foundHorizontalLine = true
			break
		}
	}

	if !foundHorizontalLine {
		t.Errorf("Expected horizontal edge line at Y=%d between X=%d and X=%d for DirectionRight",
			sourceEdgeY, sourceEdgeX, targetEdgeX)
		t.Logf("Canvas around source edge point (X=%d, Y=%d):", sourceEdgeX, sourceEdgeY)
		for y := sourceEdgeY - 2; y <= sourceEdgeY+2; y++ {
			if y >= 0 && y < len(canvas) {
				t.Logf("  Y=%d: ", y)
				for x := sourceEdgeX - 2; x <= sourceEdgeX+5; x++ {
					if x >= 0 && x < len(canvas[y]) {
						t.Logf("%c", canvas[y][x].Char)
					}
				}
				t.Logf("")
			}
		}
	}
}

// TestDrawEdge_VerticalLayout tests that edges connect at top/bottom for vertical layouts
func TestDrawEdge_VerticalLayout_Down(t *testing.T) {
	canvas := make([][]Cell, 100)
	for i := range canvas {
		canvas[i] = make([]Cell, 200)
		for j := range canvas[i] {
			canvas[i][j] = Cell{Char: ' ', Style: StyleNormal}
		}
	}

	edge := graph.Edge{ID: "e1", Source: "n1", Target: "n2"}

	// Source node at (40, 10), Target node at (40, 30) - same X, different Y
	sourcePos := Position{X: 40, Y: 10}
	targetPos := Position{X: 40, Y: 30}

	styles := theme.NewStyles(theme.Get("aura"))

	// Test DirectionDown - edges should connect at top/bottom
	drawEdge(canvas, edge, sourcePos, targetPos, styles, false, nil, nil, layout.DirectionDown)

	// For down direction:
	// - Source edge should start at Y = sourcePos.Y + FrameHeight (bottom of source)
	// - Target edge should end at Y = targetPos.Y - 1 (just above target's top edge)
	// X should be sourcePos.X + TotalNodeWidth/2 (center horizontally)

	sourceEdgeX := sourcePos.X + TotalNodeWidth/2 // = 40 + 9 = 49
	sourceEdgeY := sourcePos.Y + FrameHeight      // = 10 + 5 = 15
	targetEdgeY := targetPos.Y - 1                // = 29

	// Check if vertical line is drawn between the two points at X=49
	foundVerticalLine := false
	for y := sourceEdgeY; y <= targetEdgeY; y++ {
		if canvas[y][sourceEdgeX].Char == '│' {
			foundVerticalLine = true
			break
		}
	}

	if !foundVerticalLine {
		t.Errorf("Expected vertical edge line at X=%d between Y=%d and Y=%d for DirectionDown",
			sourceEdgeX, sourceEdgeY, targetEdgeY)
		t.Logf("Canvas around source edge point (X=%d, Y=%d):", sourceEdgeX, sourceEdgeY)
		for y := sourceEdgeY - 2; y <= sourceEdgeY+5; y++ {
			if y >= 0 && y < len(canvas) {
				t.Logf("  Y=%d: ", y)
				for x := sourceEdgeX - 2; x <= sourceEdgeX+2; x++ {
					if x >= 0 && x < len(canvas[y]) {
						t.Logf("%c", canvas[y][x].Char)
					}
				}
				t.Logf("")
			}
		}
	}
}
