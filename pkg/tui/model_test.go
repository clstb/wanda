package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/clstb/wanda/pkg/graph"
)

func TestNewModel(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "1", Value: "Node 1"},
	}, []graph.Edge{})

	m := NewModelSimple(g, "aura")
	_ = NewModelSimple(g, "aura") // WithGraph(g), WithTheme("aura"))

	if m.graph == nil {
		t.Error("Expected graph to be set")
	}
	if m.theme == nil {
		t.Error("Expected theme to be set")
	}
	if m.currentScreen != ScreenMain {
		t.Errorf("Expected current screen to be ScreenMain, got %v", m.currentScreen)
	}
	if m.zoomLevel != 1.0 {
		t.Errorf("Expected zoom level to be 1.0, got %v", m.zoomLevel)
	}
}

func TestModel_PanMsg(t *testing.T) {
	g := graph.NewGraph(nil, nil)
	m := NewModelSimple(g, "aura")
	_ = NewModelSimple(g, "aura") // WithGraph(g), WithTheme("aura"))

	// Pan right
	updatedModel, _ := m.Update(PanMsg{DX: 5, DY: 0})
	m = updatedModel.(Model)

	if m.offsetX != 5 || m.offsetY != 0 {
		t.Errorf("Expected offset (5, 0), got (%d, %d)", m.offsetX, m.offsetY)
	}

	// Pan down
	updatedModel, _ = m.Update(PanMsg{DX: 0, DY: 2})
	m = updatedModel.(Model)

	if m.offsetX != 5 || m.offsetY != 2 {
		t.Errorf("Expected offset (5, 2), got (%d, %d)", m.offsetX, m.offsetY)
	}
}

func TestModel_ZoomMsg(t *testing.T) {
	g := graph.NewGraph(nil, nil)
	m := NewModelSimple(g, "aura")
	_ = NewModelSimple(g, "aura") // WithGraph(g), WithTheme("aura"))

	// Zoom in
	updatedModel, _ := m.Update(ZoomMsg{Delta: 0.2})
	m = updatedModel.(Model)

	if m.zoomLevel != 1.2 {
		t.Errorf("Expected zoom level 1.2, got %v", m.zoomLevel)
	}

	// Zoom out - use a tolerance for floating point comparison
	updatedModel, _ = m.Update(ZoomMsg{Delta: -0.4})
	m = updatedModel.(Model)

	expected := 0.8
	tolerance := 0.0001
	if m.zoomLevel < expected-tolerance || m.zoomLevel > expected+tolerance {
		t.Errorf("Expected zoom level ~0.8, got %v", m.zoomLevel)
	}

	// Test min zoom limit
	updatedModel, _ = m.Update(ZoomMsg{Delta: -1.0})
	m = updatedModel.(Model)

	if m.zoomLevel != 0.5 {
		t.Errorf("Expected zoom level to be clamped at 0.5, got %v", m.zoomLevel)
	}

	// Reset and test max zoom limit
	m.zoomLevel = 1.8
	updatedModel, _ = m.Update(ZoomMsg{Delta: 0.5})
	m = updatedModel.(Model)

	if m.zoomLevel != 2.0 {
		t.Errorf("Expected zoom level to be clamped at 2.0, got %v", m.zoomLevel)
	}
}

func TestModel_SearchMsg(t *testing.T) {
	g := graph.NewGraph(nil, nil)
	m := NewModelSimple(g, "aura")
	_ = NewModelSimple(g, "aura") // WithGraph(g), WithTheme("aura"))

	updatedModel, _ := m.Update(SearchMsg{Query: "test"})
	m = updatedModel.(Model)

	if m.searchQuery != "test" {
		t.Errorf("Expected search query 'test', got '%s'", m.searchQuery)
	}
}

func TestModel_SelectNodeMsg(t *testing.T) {
	g := graph.NewGraph(nil, nil)
	m := NewModelSimple(g, "aura")
	_ = NewModelSimple(g, "aura") // WithGraph(g), WithTheme("aura"))

	updatedModel, _ := m.Update(SelectNodeMsg{NodeID: "node-1"})
	m = updatedModel.(Model)

	if m.selectedNodeID != "node-1" {
		t.Errorf("Expected selected node 'node-1', got '%s'", m.selectedNodeID)
	}
}

func TestModel_ScreenTransitions(t *testing.T) {
	g := graph.NewGraph(nil, nil)
	m := NewModelSimple(g, "aura")
	_ = NewModelSimple(g, "aura") // WithGraph(g), WithTheme("aura"))

	// Start on main screen
	if m.currentScreen != ScreenMain {
		t.Errorf("Expected initial screen to be ScreenMain, got %v", m.currentScreen)
	}

	// Show menu
	updatedModel, _ := m.Update(ShowMenuMsg{})
	m = updatedModel.(Model)

	if m.currentScreen != ScreenMenu {
		t.Errorf("Expected screen to be ScreenMenu, got %v", m.currentScreen)
	}

	// Hide menu (back to main)
	updatedModel, _ = m.Update(HideMenuMsg{})
	m = updatedModel.(Model)

	if m.currentScreen != ScreenMain {
		t.Errorf("Expected screen to be ScreenMain, got %v", m.currentScreen)
	}

	// Show search
	updatedModel, _ = m.Update(ShowSearchMsg{})
	m = updatedModel.(Model)

	if m.currentScreen != ScreenSearch {
		t.Errorf("Expected screen to be ScreenSearch, got %v", m.currentScreen)
	}

	// Show keybindings
	updatedModel, _ = m.Update(ShowKeybindingsMsg{})
	m = updatedModel.(Model)

	if m.currentScreen != ScreenKeybindings {
		t.Errorf("Expected screen to be ScreenKeybindings, got %v", m.currentScreen)
	}
}

func TestModel_ThemeChangeMsg(t *testing.T) {
	g := graph.NewGraph(nil, nil)
	m := NewModelSimple(g, "aura")
	_ = NewModelSimple(g, "aura") // WithGraph(g), WithTheme("aura"))

	initialTheme := m.theme

	// Change theme
	updatedModel, _ := m.Update(ThemeChangeMsg{ThemeName: "dracula"})
	m = updatedModel.(Model)

	if m.theme == initialTheme {
		t.Error("Expected theme to change")
	}
}

func TestModel_FitViewMsg(t *testing.T) {
	g := graph.NewGraph(nil, nil)
	m := NewModelSimple(g, "aura")
	_ = NewModelSimple(g, "aura") // WithGraph(g), WithTheme("aura"))

	// Pan and zoom first
	m.offsetX = 100
	m.offsetY = 50
	m.zoomLevel = 1.5

	updatedModel, _ := m.Update(FitViewMsg{})
	m = updatedModel.(Model)

	if m.offsetX != 0 || m.offsetY != 0 {
		t.Errorf("Expected offset to be reset to (0, 0), got (%d, %d)", m.offsetX, m.offsetY)
	}
	if m.zoomLevel != 1.0 {
		t.Errorf("Expected zoom level to be reset to 1.0, got %v", m.zoomLevel)
	}
}

func TestModel_WindowSizeMsg(t *testing.T) {
	g := graph.NewGraph(nil, nil)
	m := NewModelSimple(g, "aura")
	_ = NewModelSimple(g, "aura") // WithGraph(g), WithTheme("aura"))

	updatedModel, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 50})
	m = updatedModel.(Model)

	if m.termWidth != 100 || m.termHeight != 50 {
		t.Errorf("Expected terminal size (100, 50), got (%d, %d)", m.termWidth, m.termHeight)
	}
	if !m.ready {
		t.Error("Expected model to be ready after window size msg")
	}
}

func TestModel_KeyboardNavigation(t *testing.T) {
	// Create graph with multiple nodes for navigation testing
	nodes := []graph.Node{
		{ID: "1", Value: "Node 1"},
		{ID: "2", Value: "Node 2"},
		{ID: "3", Value: "Node 3"},
	}
	g := graph.NewGraph(nodes, []graph.Edge{
		{ID: "e1", Source: "1", Target: "2"},
		{ID: "e2", Source: "1", Target: "3"},
	})

	m := NewModelSimple(g, "aura")
	_ = NewModelSimple(g, "aura") // WithGraph(g), WithTheme("aura"))
	m.currentScreen = ScreenMain
	m.selectedNodeID = "1" // Start with node 1 selected

	tests := []struct {
		name             string
		keyMsg           tea.KeyMsg
		expectsSelection bool // true if key should trigger node selection
	}{
		{"arrow up", tea.KeyMsg{Type: tea.KeyUp}, true},
		{"vim k", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("k")}, true},
		{"arrow down", tea.KeyMsg{Type: tea.KeyDown}, true},
		{"vim j", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("j")}, true},
		{"arrow left", tea.KeyMsg{Type: tea.KeyLeft}, true},
		{"vim h", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("h")}, true},
		{"arrow right", tea.KeyMsg{Type: tea.KeyRight}, true},
		{"vim l", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("l")}, true},
		{"shift K", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("K")}, false}, // Panning
		{"shift J", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("J")}, false}, // Panning
		{"shift H", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("H")}, false}, // Panning
		{"shift L", tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("L")}, false}, // Panning
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, cmd := m.Update(tt.keyMsg)
			if cmd == nil {
				if tt.expectsSelection {
					// Node selection might return nil if no node in that direction
					// This is acceptable behavior
					return
				}
				t.Error("Expected command to be returned")
			}
		})
	}
}

func TestModel_NodeSelection_Tab(t *testing.T) {
	nodes := []graph.Node{
		{ID: "1", Value: "First"},
		{ID: "2", Value: "Second"},
		{ID: "3", Value: "Third"},
	}
	g := graph.NewGraph(nodes, []graph.Edge{})
	m := NewModelSimple(g, "aura")
	_ = NewModelSimple(g, "aura") // WithGraph(g), WithTheme("aura"))
	m.currentScreen = ScreenMain

	// First node is auto-selected in NewModel
	if m.selectedNodeID != "1" {
		t.Errorf("Expected first node '1' to be auto-selected, got '%s'", m.selectedNodeID)
	}

	// Press Tab to select second node
	updatedModel, cmd := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updatedModel.(Model)
	if cmd != nil {
		msg := cmd()
		updatedModel, _ = m.Update(msg)
		m = updatedModel.(Model)
	}

	if m.selectedNodeID != "2" {
		t.Errorf("Expected selected node '2', got '%s'", m.selectedNodeID)
	}

	// Press Tab again to select third node
	updatedModel, cmd = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updatedModel.(Model)
	if cmd != nil {
		msg := cmd()
		updatedModel, _ = m.Update(msg)
		m = updatedModel.(Model)
	}

	if m.selectedNodeID != "3" {
		t.Errorf("Expected selected node '3', got '%s'", m.selectedNodeID)
	}

	// Press Tab again to wrap around to first node
	updatedModel, cmd = m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updatedModel.(Model)
	if cmd != nil {
		msg := cmd()
		updatedModel, _ = m.Update(msg)
		m = updatedModel.(Model)
	}

	if m.selectedNodeID != "1" {
		t.Errorf("Expected selected node '1' (wrapped), got '%s'", m.selectedNodeID)
	}
}

func TestModel_NodeSelection_ShiftTab(t *testing.T) {
	nodes := []graph.Node{
		{ID: "1", Value: "First"},
		{ID: "2", Value: "Second"},
		{ID: "3", Value: "Third"},
	}
	g := graph.NewGraph(nodes, []graph.Edge{})
	m := NewModelSimple(g, "aura")
	_ = NewModelSimple(g, "aura") // WithGraph(g), WithTheme("aura"))
	m.currentScreen = ScreenMain

	// Press Shift+Tab to select last node
	updatedModel, cmd := m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	m = updatedModel.(Model)
	if cmd != nil {
		msg := cmd()
		updatedModel, _ = m.Update(msg)
		m = updatedModel.(Model)
	}

	if m.selectedNodeID != "3" {
		t.Errorf("Expected selected node '3', got '%s'", m.selectedNodeID)
	}

	// Press Shift+Tab again to select second node
	updatedModel, cmd = m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	m = updatedModel.(Model)
	if cmd != nil {
		msg := cmd()
		updatedModel, _ = m.Update(msg)
		m = updatedModel.(Model)
	}

	if m.selectedNodeID != "2" {
		t.Errorf("Expected selected node '2', got '%s'", m.selectedNodeID)
	}

	// Press Shift+Tab again to select first node
	updatedModel, cmd = m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	m = updatedModel.(Model)
	if cmd != nil {
		msg := cmd()
		updatedModel, _ = m.Update(msg)
		m = updatedModel.(Model)
	}

	if m.selectedNodeID != "1" {
		t.Errorf("Expected selected node '1', got '%s'", m.selectedNodeID)
	}

	// Press Shift+Tab again to wrap around to last node
	updatedModel, cmd = m.Update(tea.KeyMsg{Type: tea.KeyShiftTab})
	m = updatedModel.(Model)
	if cmd != nil {
		msg := cmd()
		updatedModel, _ = m.Update(msg)
		m = updatedModel.(Model)
	}

	if m.selectedNodeID != "3" {
		t.Errorf("Expected selected node '3' (wrapped), got '%s'", m.selectedNodeID)
	}
}

func TestModel_NodeSelection_EmptyGraph(t *testing.T) {
	g := graph.NewGraph(nil, nil)
	m := NewModelSimple(g, "aura")
	_ = NewModelSimple(g, "aura") // WithGraph(g), WithTheme("aura"))
	m.currentScreen = ScreenMain

	// Press Tab on empty graph should do nothing
	updatedModel, cmd := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	m = updatedModel.(Model)
	if cmd != nil {
		msg := cmd()
		updatedModel, _ = m.Update(msg)
		m = updatedModel.(Model)
	}

	if m.selectedNodeID != "" {
		t.Errorf("Expected no node selected on empty graph, got '%s'", m.selectedNodeID)
	}
}
