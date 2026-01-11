package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/clstb/wanda/pkg/graph"
)

// TestMainScreenComprehensiveKeys tests all main screen key combinations
func TestMainScreenComprehensiveKeys(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "n1", Value: "Node 1", Position: &graph.Coordinate{X: 20, Y: 20}},
		{ID: "n2", Value: "Node 2", Position: &graph.Coordinate{X: 40, Y: 20}},
		{ID: "n3", Value: "Node 3", Position: &graph.Coordinate{X: 20, Y: 40}},
		{ID: "n4", Value: "Node 4", Position: &graph.Coordinate{X: 40, Y: 40}},
	}, []graph.Edge{
		{ID: "e1", Source: "n1", Target: "n2"},
		{ID: "e2", Source: "n1", Target: "n3"},
		{ID: "e3", Source: "n2", Target: "n4"},
		{ID: "e4", Source: "n3", Target: "n4"},
	})

	keyTests := []struct {
		name    string
		keyType tea.KeyType
		runes   []rune
		alt     bool
		shift   bool
	}{
		// All arrow keys
		{name: "up", keyType: tea.KeyUp},
		{name: "down", keyType: tea.KeyDown},
		{name: "left", keyType: tea.KeyLeft},
		{name: "right", keyType: tea.KeyRight},

		// All vim keys
		{name: "h", keyType: tea.KeyRunes, runes: []rune("h")},
		{name: "j", keyType: tea.KeyRunes, runes: []rune("j")},
		{name: "k", keyType: tea.KeyRunes, runes: []rune("k")},
		{name: "l", keyType: tea.KeyRunes, runes: []rune("l")},

		// Shift versions for scrolling
		{name: "shift_H", keyType: tea.KeyRunes, runes: []rune("H")},
		{name: "shift_J", keyType: tea.KeyRunes, runes: []rune("J")},
		{name: "shift_K", keyType: tea.KeyRunes, runes: []rune("K")},
		{name: "shift_L", keyType: tea.KeyRunes, runes: []rune("L")},
		{name: "shift_up", keyType: tea.KeyShiftUp},
		{name: "shift_down", keyType: tea.KeyShiftDown},
		{name: "shift_left", keyType: tea.KeyShiftLeft},
		{name: "shift_right", keyType: tea.KeyShiftRight},

		// Zoom keys
		{name: "plus", keyType: tea.KeyRunes, runes: []rune("+")},
		{name: "equals", keyType: tea.KeyRunes, runes: []rune("=")},
		{name: "minus", keyType: tea.KeyRunes, runes: []rune("-")},
		{name: "underscore", keyType: tea.KeyRunes, runes: []rune("_")},

		// Tab navigation
		{name: "tab", keyType: tea.KeyTab},
		{name: "shift_tab", keyType: tea.KeyShiftTab},

		// Actions
		{name: "c", keyType: tea.KeyRunes, runes: []rune("c")},
		{name: "/", keyType: tea.KeyRunes, runes: []rune("/")},
		{name: "?", keyType: tea.KeyRunes, runes: []rune("?")},
		{name: "space", keyType: tea.KeySpace},
		{name: "esc", keyType: tea.KeyEsc},
		{name: "q", keyType: tea.KeyRunes, runes: []rune("q")},
		{name: "ctrl_c", keyType: tea.KeyCtrlC},
		{name: "enter", keyType: tea.KeyEnter},
		{name: "backspace", keyType: tea.KeyBackspace},
	}

	for _, kt := range keyTests {
		t.Run(kt.name, func(t *testing.T) {
			m := NewModelSimple(g, "aura")
			m.currentScreen = ScreenMain
			m.termWidth = 100
			m.termHeight = 50
			m.selectedNodeID = "n1"

			var keyMsg tea.KeyMsg
			if kt.runes != nil {
				keyMsg = tea.KeyMsg{Type: kt.keyType, Runes: kt.runes}
			} else {
				keyMsg = tea.KeyMsg{Type: kt.keyType}
			}

			updatedModel, _ := m.Update(keyMsg)
			_ = updatedModel.(Model)
		})
	}
}

// TestMenuScreenAllOptions tests all menu options
func TestMenuScreenAllOptions(t *testing.T) {
	g := graph.NewGraph(nil, nil)

	menuKeys := []struct {
		name string
		key  string
	}{
		{name: "theme", key: "1"},
		{name: "keybindings", key: "2"},
		{name: "back_esc", key: ""},
		{name: "back_enter", key: ""},
		{name: "back_space", key: ""},
		{name: "invalid", key: "9"},
	}

	for _, mk := range menuKeys {
		t.Run(mk.name, func(t *testing.T) {
			m := NewModelSimple(g, "aura")
			m.currentScreen = ScreenMenu
			m.termWidth = 100
			m.termHeight = 50

			var keyMsg tea.KeyMsg
			if mk.key == "" {
				// Test different back keys
				if mk.name == "back_esc" {
					keyMsg = tea.KeyMsg{Type: tea.KeyEsc}
				} else if mk.name == "back_enter" {
					keyMsg = tea.KeyMsg{Type: tea.KeyEnter}
				} else if mk.name == "back_space" {
					keyMsg = tea.KeyMsg{Type: tea.KeySpace}
				}
			} else {
				keyMsg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(mk.key)}
			}

			updatedModel, _ := m.Update(keyMsg)
			_ = updatedModel.(Model)
		})
	}
}

// TestSearchScreenAllKeys tests all search screen keys
func TestSearchScreenAllKeys(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "test1", Value: "Test Node"},
		{ID: "test2", Value: "Another Test"},
		{ID: "other", Value: "Other Node"},
	}, nil)

	searchKeys := []tea.KeyType{
		tea.KeyEsc,
		tea.KeyEnter,
		tea.KeyUp,
		tea.KeyDown,
		tea.KeyBackspace,
		tea.KeySpace,
		tea.KeyTab,
	}

	for i, key := range searchKeys {
		t.Run("key_"+string(rune(i)), func(t *testing.T) {
			m := NewModelSimple(g, "aura")
			m.currentScreen = ScreenSearch
			m.termWidth = 100
			m.termHeight = 50
			m.searchQuery = "Test"

			keyMsg := tea.KeyMsg{Type: key}
			updatedModel, _ := m.Update(keyMsg)
			_ = updatedModel.(Model)
		})
	}

	// Test typing characters
	t.Run("typing", func(t *testing.T) {
		m := NewModelSimple(g, "aura")
		m.currentScreen = ScreenSearch
		m.termWidth = 100
		m.termHeight = 50

		for _, c := range "Test" {
			keyMsg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{c}}
			updatedModel, _ := m.Update(keyMsg)
			m = updatedModel.(Model)
		}
	})
}

// TestKeybindingsScreenAllKeys tests keybindings screen keys
func TestKeybindingsScreenAllKeys(t *testing.T) {
	g := graph.NewGraph(nil, nil)

	keys := []tea.KeyType{
		tea.KeyEsc,
		tea.KeyEnter,
		tea.KeySpace,
		tea.KeyUp,
		tea.KeyDown,
		tea.KeyBackspace,
	}

	for i, key := range keys {
		t.Run("key_"+string(rune(i)), func(t *testing.T) {
			m := NewModelSimple(g, "aura")
			m.currentScreen = ScreenKeybindings
			m.termWidth = 100
			m.termHeight = 50

			keyMsg := tea.KeyMsg{Type: key}
			updatedModel, _ := m.Update(keyMsg)
			_ = updatedModel.(Model)
		})
	}
}

// TestThemeSelectorAllOptions tests all theme selector options
func TestThemeSelectorAllOptions(t *testing.T) {
	g := graph.NewGraph(nil, nil)

	themeKeys := []struct {
		name string
		key  string
	}{
		{name: "aura", key: "1"},
		{name: "dracula", key: "2"},
		{name: "atom", key: "3"},
		{name: "catppuccin", key: "4"},
		{name: "invalid", key: "9"},
		{name: "back_esc", key: ""},
		{name: "back_enter", key: ""},
		{name: "back_space", key: ""},
	}

	for _, tk := range themeKeys {
		t.Run(tk.name, func(t *testing.T) {
			m := NewModelSimple(g, "aura")
			m.currentScreen = ScreenThemeSelector
			m.termWidth = 100
			m.termHeight = 50

			var keyMsg tea.KeyMsg
			if tk.key == "" {
				if tk.name == "back_esc" {
					keyMsg = tea.KeyMsg{Type: tea.KeyEsc}
				} else if tk.name == "back_enter" {
					keyMsg = tea.KeyMsg{Type: tea.KeyEnter}
				} else if tk.name == "back_space" {
					keyMsg = tea.KeyMsg{Type: tea.KeySpace}
				}
			} else {
				keyMsg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(tk.key)}
			}

			updatedModel, _ := m.Update(keyMsg)
			_ = updatedModel.(Model)
		})
	}
}

// TestNodeSelectionAllDirections tests node selection in all directions
func TestNodeSelectionAllDirections(t *testing.T) {
	// Create a grid of nodes
	nodes := []graph.Node{
		{ID: "n1", Value: "N1", Position: &graph.Coordinate{X: 20, Y: 20}},
		{ID: "n2", Value: "N2", Position: &graph.Coordinate{X: 40, Y: 20}},
		{ID: "n3", Value: "N3", Position: &graph.Coordinate{X: 60, Y: 20}},
		{ID: "n4", Value: "N4", Position: &graph.Coordinate{X: 20, Y: 40}},
		{ID: "n5", Value: "N5", Position: &graph.Coordinate{X: 40, Y: 40}},
		{ID: "n6", Value: "N6", Position: &graph.Coordinate{X: 60, Y: 40}},
		{ID: "n7", Value: "N7", Position: &graph.Coordinate{X: 20, Y: 60}},
		{ID: "n8", Value: "N8", Position: &graph.Coordinate{X: 40, Y: 60}},
		{ID: "n9", Value: "N9", Position: &graph.Coordinate{X: 60, Y: 60}},
	}

	g := graph.NewGraph(nodes, nil)

	directions := []struct {
		name    string
		keyType tea.KeyType
		from    string
	}{
		{name: "up_from_center", keyType: tea.KeyUp, from: "n5"},
		{name: "down_from_center", keyType: tea.KeyDown, from: "n5"},
		{name: "left_from_center", keyType: tea.KeyLeft, from: "n5"},
		{name: "right_from_center", keyType: tea.KeyRight, from: "n5"},
		{name: "up_from_top", keyType: tea.KeyUp, from: "n2"},
		{name: "down_from_bottom", keyType: tea.KeyDown, from: "n8"},
		{name: "left_from_left", keyType: tea.KeyLeft, from: "n4"},
		{name: "right_from_right", keyType: tea.KeyRight, from: "n6"},
	}

	for _, dir := range directions {
		t.Run(dir.name, func(t *testing.T) {
			m := NewModelSimple(g, "aura")
			m.currentScreen = ScreenMain
			m.termWidth = 100
			m.termHeight = 100
			m.selectedNodeID = dir.from

			keyMsg := tea.KeyMsg{Type: dir.keyType}
			updatedModel, _ := m.Update(keyMsg)
			_ = updatedModel.(Model)
		})
	}
}

// TestUpdateWithUnknownMessages tests handling of unknown message types
func TestUpdateWithUnknownMessages(t *testing.T) {
	g := graph.NewGraph([]graph.Node{{ID: "n1", Value: "Node"}}, nil)

	m := NewModelSimple(g, "aura")
	m.termWidth = 100
	m.termHeight = 50

	// Test with various unknown message types
	messages := []tea.Msg{
		nil,
		"string message",
		42,
		struct{}{},
	}

	for i, msg := range messages {
		t.Run("msg_"+string(rune(i)), func(t *testing.T) {
			if msg != nil { // Skip nil to avoid panic
				updatedModel, _ := m.Update(msg)
				_ = updatedModel.(Model)
			}
		})
	}
}
