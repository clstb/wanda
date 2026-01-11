package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/clstb/wanda/pkg/graph"
)

// TestAllVimKeyVariations tests all vim key variations
func TestAllVimKeyVariations(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "n1", Value: "N1", Position: &graph.Coordinate{X: 50, Y: 50}},
		{ID: "n2", Value: "N2", Position: &graph.Coordinate{X: 70, Y: 50}},
		{ID: "n3", Value: "N3", Position: &graph.Coordinate{X: 50, Y: 70}},
	}, []graph.Edge{
		{ID: "e1", Source: "n1", Target: "n2"},
		{ID: "e2", Source: "n1", Target: "n3"},
	})

	m := NewModelSimple(g, "aura")
	m.termWidth = 150
	m.termHeight = 150
	m.selectedNodeID = "n1"

	vimKeys := []string{"h", "j", "k", "l", "H", "J", "K", "L"}

	for _, key := range vimKeys {
		t.Run("vim_"+key, func(t *testing.T) {
			m.currentScreen = ScreenMain
			m.selectedNodeID = "n1"
			keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
			updatedModel, _ := m.Update(keyMsg)
			_ = updatedModel.(Model)
		})
	}
}

// TestAllZoomKeys tests all zoom key variations
func TestAllZoomKeys(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "n1", Value: "Node", Position: &graph.Coordinate{X: 50, Y: 50}},
	}, nil)

	m := NewModelSimple(g, "aura")
	m.termWidth = 100
	m.termHeight = 50

	zoomKeys := []string{"+", "=", "-", "_"}

	for _, key := range zoomKeys {
		t.Run("zoom_"+key, func(t *testing.T) {
			m.zoomLevel = 1.0 // Reset
			keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
			updatedModel, _ := m.Update(keyMsg)
			_ = updatedModel.(Model)
		})
	}
}

// TestMultipleWindowSizeUpdates tests repeated window resizing
func TestMultipleWindowSizeUpdates(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "n1", Value: "Node", Position: &graph.Coordinate{X: 50, Y: 50}},
	}, nil)

	m := NewModelSimple(g, "aura")

	sizes := []struct{ w, h int }{
		{80, 24},
		{120, 40},
		{100, 30},
		{200, 60},
		{50, 20},
		{300, 100},
	}

	for i, size := range sizes {
		t.Run("size_"+string(rune('a'+i)), func(t *testing.T) {
			msg := tea.WindowSizeMsg{Width: size.w, Height: size.h}
			updatedModel, _ := m.Update(msg)
			m = updatedModel.(Model)

			if m.termWidth != size.w {
				t.Errorf("Expected width %d, got %d", size.w, m.termWidth)
			}
			if m.termHeight != size.h {
				t.Errorf("Expected height %d, got %d", size.h, m.termHeight)
			}
		})
	}
}

// TestGraphWithManyOverlappingEdges tests complex edge overlaps
func TestGraphWithManyOverlappingEdges(t *testing.T) {
	// Create nodes in a grid
	nodes := []graph.Node{
		{ID: "tl", Value: "Top Left", Position: &graph.Coordinate{X: 20, Y: 20}},
		{ID: "tr", Value: "Top Right", Position: &graph.Coordinate{X: 80, Y: 20}},
		{ID: "bl", Value: "Bottom Left", Position: &graph.Coordinate{X: 20, Y: 80}},
		{ID: "br", Value: "Bottom Right", Position: &graph.Coordinate{X: 80, Y: 80}},
		{ID: "c", Value: "Center", Position: &graph.Coordinate{X: 50, Y: 50}},
	}

	// Create edges that all cross the center
	edges := []graph.Edge{
		{ID: "e1", Source: "tl", Target: "br"},
		{ID: "e2", Source: "tr", Target: "bl"},
		{ID: "e3", Source: "tl", Target: "tr"},
		{ID: "e4", Source: "bl", Target: "br"},
		{ID: "e5", Source: "tl", Target: "bl"},
		{ID: "e6", Source: "tr", Target: "br"},
		{ID: "e7", Source: "c", Target: "tl"},
		{ID: "e8", Source: "c", Target: "tr"},
		{ID: "e9", Source: "c", Target: "bl"},
		{ID: "e10", Source: "c", Target: "br"},
	}

	g := graph.NewGraph(nodes, edges)

	m := NewModelSimple(g, "aura")
	m.termWidth = 150
	m.termHeight = 150

	// Should handle many overlapping edges
	_ = m.renderGraph()
}

// TestTextInputUpdates tests search input updates
func TestTextInputUpdates(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "test1", Value: "Test Node 1"},
		{ID: "test2", Value: "Test Node 2"},
	}, nil)

	m := NewModelSimple(g, "aura")
	m.currentScreen = ScreenSearch
	m.termWidth = 100
	m.termHeight = 50

	// Type various characters
	chars := "abcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*()"
	for _, c := range chars {
		keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{c}}
		updatedModel, _ := m.Update(keyMsg)
		m = updatedModel.(Model)
	}

	// Backspace many times
	for i := 0; i < 50; i++ {
		keyMsg := tea.KeyMsg{Type: tea.KeyBackspace}
		updatedModel, _ := m.Update(keyMsg)
		m = updatedModel.(Model)
	}
}
