package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/clstb/wanda/pkg/graph"
	"github.com/clstb/wanda/pkg/layout"
)

// TestUpdateMessages tests the Update function with various messages
func TestUpdateMessages(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "1", Value: "Node 1", Position: &graph.Coordinate{X: 20, Y: 20}},
		{ID: "2", Value: "Node 2", Position: &graph.Coordinate{X: 40, Y: 40}},
	}, []graph.Edge{
		{ID: "e1", Source: "1", Target: "2"},
	})

	m := NewModelSimple(g, "aura")
	m.termWidth = 100
	m.termHeight = 50

	tests := []struct {
		name string
		msg  tea.Msg
	}{
		{
			name: "window_size",
			msg:  tea.WindowSizeMsg{Width: 120, Height: 60},
		},
		{
			name: "pan_message",
			msg:  PanMsg{DX: 10, DY: 5},
		},
		{
			name: "zoom_message",
			msg:  ZoomMsg{Delta: 0.1},
		},
		{
			name: "fit_view_message",
			msg:  FitViewMsg{},
		},
		{
			name: "select_node_message",
			msg:  SelectNodeMsg{NodeID: "2"},
		},
		{
			name: "search_message",
			msg:  SearchMsg{Query: "Node"},
		},
		{
			name: "theme_change_message",
			msg:  ThemeChangeMsg{ThemeName: "dracula"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			updatedModel, _ := m.Update(tt.msg)
			_ = updatedModel.(Model)
			// Test passes if no panic
		})
	}
}

// TestMainScreenKeyHandling tests comprehensive key handling in main screen
func TestMainScreenKeyHandling(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "1", Value: "Node 1", Position: &graph.Coordinate{X: 20, Y: 20}},
		{ID: "2", Value: "Node 2", Position: &graph.Coordinate{X: 40, Y: 20}},
		{ID: "3", Value: "Node 3", Position: &graph.Coordinate{X: 20, Y: 40}},
	}, []graph.Edge{
		{ID: "e1", Source: "1", Target: "2"},
		{ID: "e2", Source: "1", Target: "3"},
	})

	m := NewModelSimple(g, "aura")
	m.currentScreen = ScreenMain
	m.termWidth = 100
	m.termHeight = 50
	m.selectedNodeID = "1"

	keys := []struct {
		name    string
		keyType tea.KeyType
		runes   []rune
	}{
		// Navigation
		{name: "arrow_up", keyType: tea.KeyUp},
		{name: "arrow_down", keyType: tea.KeyDown},
		{name: "arrow_left", keyType: tea.KeyLeft},
		{name: "arrow_right", keyType: tea.KeyRight},
		{name: "vim_h", keyType: tea.KeyRunes, runes: []rune("h")},
		{name: "vim_j", keyType: tea.KeyRunes, runes: []rune("j")},
		{name: "vim_k", keyType: tea.KeyRunes, runes: []rune("k")},
		{name: "vim_l", keyType: tea.KeyRunes, runes: []rune("l")},

		// Scrolling
		{name: "shift_up", keyType: tea.KeyShiftUp},
		{name: "shift_down", keyType: tea.KeyShiftDown},
		{name: "shift_left", keyType: tea.KeyShiftLeft},
		{name: "shift_right", keyType: tea.KeyShiftRight},
		{name: "shift_H", keyType: tea.KeyRunes, runes: []rune("H")},
		{name: "shift_J", keyType: tea.KeyRunes, runes: []rune("J")},
		{name: "shift_K", keyType: tea.KeyRunes, runes: []rune("K")},
		{name: "shift_L", keyType: tea.KeyRunes, runes: []rune("L")},

		// Zoom
		{name: "plus", keyType: tea.KeyRunes, runes: []rune("+")},
		{name: "equals", keyType: tea.KeyRunes, runes: []rune("=")},
		{name: "minus", keyType: tea.KeyRunes, runes: []rune("-")},

		// Selection
		{name: "tab", keyType: tea.KeyTab},
		{name: "shift_tab", keyType: tea.KeyShiftTab},

		// Actions
		{name: "center", keyType: tea.KeyRunes, runes: []rune("c")},
		{name: "search", keyType: tea.KeyRunes, runes: []rune("/")},
		{name: "help", keyType: tea.KeyRunes, runes: []rune("?")},
		{name: "menu_space", keyType: tea.KeySpace},
		{name: "menu_esc", keyType: tea.KeyEsc},
		{name: "quit_q", keyType: tea.KeyRunes, runes: []rune("q")},
		{name: "quit_ctrl_c", keyType: tea.KeyCtrlC},
	}

	for _, k := range keys {
		t.Run(k.name, func(t *testing.T) {
			m.currentScreen = ScreenMain
			m.selectedNodeID = "1"

			var keyMsg tea.KeyMsg
			if k.runes != nil {
				keyMsg = tea.KeyMsg{Type: k.keyType, Runes: k.runes}
			} else {
				keyMsg = tea.KeyMsg{Type: k.keyType}
			}

			updatedModel, _ := m.Update(keyMsg)
			_ = updatedModel.(Model)
			// Test passes if no panic
		})
	}
}

// TestRenderFunctions tests all render functions
func TestRenderFunctions(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "1", Value: "Node 1", Position: &graph.Coordinate{X: 20, Y: 20}},
		{ID: "2", Value: "Node 2", Position: &graph.Coordinate{X: 40, Y: 20}},
	}, []graph.Edge{
		{ID: "e1", Source: "1", Target: "2"},
	})

	m := NewModelSimple(g, "aura")
	m.termWidth = 100
	m.termHeight = 50

	tests := []struct {
		name   string
		screen Screen
	}{
		{name: "main_screen", screen: ScreenMain},
		{name: "menu_screen", screen: ScreenMenu},
		{name: "search_screen", screen: ScreenSearch},
		{name: "keybindings_screen", screen: ScreenKeybindings},
		{name: "theme_selector_screen", screen: ScreenThemeSelector},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m.currentScreen = tt.screen
			view := m.View()

			// View should render without panic
			_ = view
		})
	}
}

// TestSearchInput tests search input handling
func TestSearchInput(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "1", Value: "TestNode"},
		{ID: "2", Value: "AnotherNode"},
		{ID: "3", Value: "TestAgain"},
	}, nil)

	m := NewModelSimple(g, "aura")
	m.currentScreen = ScreenSearch
	m.termWidth = 100
	m.termHeight = 50

	// Type some characters
	for _, c := range "Test" {
		keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{c}}
		updatedModel, _ := m.Update(keyMsg)
		m = updatedModel.(Model)
	}

	// Press enter
	keyMsg := tea.KeyMsg{Type: tea.KeyEnter}
	updatedModel, _ := m.Update(keyMsg)
	_ = updatedModel.(Model)
}

// TestNodeSelection tests node selection logic
func TestNodeSelection(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "1", Value: "Node 1", Position: &graph.Coordinate{X: 20, Y: 20}},
		{ID: "2", Value: "Node 2", Position: &graph.Coordinate{X: 40, Y: 20}},
		{ID: "3", Value: "Node 3", Position: &graph.Coordinate{X: 20, Y: 40}},
		{ID: "4", Value: "Node 4", Position: &graph.Coordinate{X: 40, Y: 40}},
	}, []graph.Edge{
		{ID: "e1", Source: "1", Target: "2"},
		{ID: "e2", Source: "1", Target: "3"},
		{ID: "e3", Source: "2", Target: "4"},
		{ID: "e4", Source: "3", Target: "4"},
	})

	m := NewModelSimple(g, "aura")
	m.termWidth = 100
	m.termHeight = 50
	m.selectedNodeID = "1"

	// Test selecting in all directions
	directions := []tea.KeyType{
		tea.KeyUp,
		tea.KeyDown,
		tea.KeyLeft,
		tea.KeyRight,
	}

	for _, dir := range directions {
		m.selectedNodeID = "1" // Reset
		keyMsg := tea.KeyMsg{Type: dir}
		updatedModel, _ := m.Update(keyMsg)
		_ = updatedModel.(Model)
	}
}

// TestZoomConstraints tests zoom constraints
func TestZoomConstraints(t *testing.T) {
	g := graph.NewGraph([]graph.Node{{ID: "1", Value: "Node"}}, nil)
	m := NewModelSimple(g, "aura")

	// Try zooming way in
	for i := 0; i < 20; i++ {
		updatedModel, _ := m.Update(ZoomMsg{Delta: 0.2})
		m = updatedModel.(Model)
	}

	// Try zooming way out
	for i := 0; i < 20; i++ {
		updatedModel, _ := m.Update(ZoomMsg{Delta: -0.2})
		m = updatedModel.(Model)
	}

	// Should not panic with extreme zoom values
}

// TestPanAndFit tests panning and fit view
func TestPanAndFit(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "1", Value: "Node 1", Position: &graph.Coordinate{X: 20, Y: 20}},
		{ID: "2", Value: "Node 2", Position: &graph.Coordinate{X: 200, Y: 200}},
	}, nil)

	m := NewModelSimple(g, "aura")
	m.termWidth = 100
	m.termHeight = 50

	// Pan around
	updatedModel, _ := m.Update(PanMsg{DX: 50, DY: 30})
	m = updatedModel.(Model)

	updatedModel, _ = m.Update(PanMsg{DX: -100, DY: -60})
	m = updatedModel.(Model)

	// Fit view
	updatedModel, _ = m.Update(FitViewMsg{})
	_ = updatedModel.(Model)
}

// TestAllDirections tests layout in all directions
func TestAllDirections(t *testing.T) {
	directions := []layout.Direction{
		layout.DirectionDown,
		layout.DirectionUp,
		layout.DirectionLeft,
		layout.DirectionRight,
	}

	for _, dir := range directions {
		t.Run(string(dir), func(t *testing.T) {
			g := graph.NewGraph([]graph.Node{
				{ID: "1", Value: "Node 1"},
				{ID: "2", Value: "Node 2"},
			}, []graph.Edge{
				{ID: "e1", Source: "1", Target: "2"},
			})

			m, err := NewModel(
				WithGraph(g),
				WithTheme("aura"),
				WithLayoutDirection(dir),
			)
			if err != nil {
				t.Fatalf("NewModel failed: %v", err)
			}

			m.termWidth = 100
			m.termHeight = 50

			// Render to ensure no panic
			_ = m.View()
		})
	}
}
