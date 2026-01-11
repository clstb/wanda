package tui

import (
	"testing"

	"github.com/clstb/wanda/pkg/graph"
)

// TestViewportScrolling verifies that viewport scrolls correctly when selecting nodes
func TestViewportScrolling(t *testing.T) {
	// Create a graph with nodes at different positions
	g := &graph.Graph{
		Nodes: []graph.Node{
			{ID: "node1", Value: "Node 1", Position: &graph.Coordinate{X: 10, Y: 10}},
			{ID: "node2", Value: "Node 2", Position: &graph.Coordinate{X: 100, Y: 100}},
			{ID: "node3", Value: "Node 3", Position: &graph.Coordinate{X: 200, Y: 200}},
		},
		Edges: []graph.Edge{},
	}

	m := NewModelSimple(g, "aura")
	m.ready = true
	m.termWidth = 80
	m.termHeight = 24
	m.offsetX = 0
	m.offsetY = 0

	// Simulate selecting node2 which is at (100, 100)
	// This should trigger viewport scrolling
	positions := NodePositions{
		"node1": {X: 10, Y: 10},
		"node2": {X: 100, Y: 100},
		"node3": {X: 200, Y: 200},
	}

	// Test ensureNodeVisible for node2
	cmd := m.ensureNodeVisible("node2", positions)
	if cmd == nil {
		t.Error("Expected ensureNodeVisible to return a PanMsg, got nil")
		return
	}

	// Execute the command to get the PanMsg
	msg := cmd()
	panMsg, ok := msg.(PanMsg)
	if !ok {
		t.Errorf("Expected PanMsg, got %T", msg)
		return
	}

	t.Logf("PanMsg for node2 at (100,100): DX=%d, DY=%d", panMsg.DX, panMsg.DY)

	// Apply the pan
	m.offsetX += panMsg.DX
	m.offsetY += panMsg.DY

	// Now check that node2 is within viewport
	screenX := 100 - m.offsetX
	screenY := 100 - m.offsetY

	margin := 5
	nodeTop := screenY - IDOffset
	nodeBottom := screenY + FrameHeight
	nodeLeft := screenX
	nodeRight := screenX + TotalNodeWidth

	// Verify node is now visible within viewport
	if nodeLeft < margin {
		t.Errorf("Node left (%d) is still outside viewport (< %d)", nodeLeft, margin)
	}
	if nodeRight > m.termWidth-margin {
		t.Errorf("Node right (%d) is still outside viewport (> %d)", nodeRight, m.termWidth-margin)
	}
	if nodeTop < margin {
		t.Errorf("Node top (%d) is still outside viewport (< %d)", nodeTop, margin)
	}
	if nodeBottom > m.termHeight-margin {
		t.Errorf("Node bottom (%d) is still outside viewport (> %d)", nodeBottom, m.termHeight-margin)
	}

	t.Logf("✓ Viewport scrolled correctly to make node2 visible")
	t.Logf("  Offset after pan: (%d, %d)", m.offsetX, m.offsetY)
	t.Logf("  Node2 screen position: (%d, %d)", screenX, screenY)
}

// TestViewportScrollingDirection verifies scrolling direction is correct
func TestViewportScrollingDirection(t *testing.T) {
	g := &graph.Graph{
		Nodes: []graph.Node{
			{ID: "center", Value: "Center", Position: &graph.Coordinate{X: 50, Y: 50}},
			{ID: "farRight", Value: "Far Right", Position: &graph.Coordinate{X: 500, Y: 50}},
		},
		Edges: []graph.Edge{},
	}

	m := NewModelSimple(g, "aura")
	m.ready = true
	m.termWidth = 80
	m.termHeight = 24
	m.offsetX = 0
	m.offsetY = 0

	positions := NodePositions{
		"center":   {X: 50, Y: 50},
		"farRight": {X: 500, Y: 50},
	}

	// Select node far to the right
	cmd := m.ensureNodeVisible("farRight", positions)
	if cmd == nil {
		t.Error("Expected ensureNodeVisible to return a PanMsg for farRight node")
		return
	}

	msg := cmd()
	panMsg, ok := msg.(PanMsg)
	if !ok {
		t.Errorf("Expected PanMsg, got %T", msg)
		return
	}

	// When a node is to the right and off-screen, we need to increase the offset
	// (pan right) to bring it into view
	// offsetX should increase (become more positive) to shift the view right
	if panMsg.DX <= 0 {
		t.Errorf("Expected positive DX to pan right for far-right node, got %d", panMsg.DX)
	}

	t.Logf("✓ Pan direction correct: DX=%d (positive = pan right)", panMsg.DX)
}
