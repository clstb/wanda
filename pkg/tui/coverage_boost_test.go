package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/clstb/wanda/pkg/graph"
)

// TestAllRenderScreens ensures all render functions are called
func TestAllRenderScreens(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "1", Value: "Node 1", Position: &graph.Coordinate{X: 20, Y: 20}},
		{ID: "2", Value: "Node 2", Position: &graph.Coordinate{X: 40, Y: 20}},
	}, []graph.Edge{
		{ID: "e1", Source: "1", Target: "2"},
	})

	m := NewModelSimple(g, "aura")
	m.termWidth = 100
	m.termHeight = 50
	m.ready = true

	screens := []Screen{
		ScreenMain,
		ScreenMenu,
		ScreenSearch,
		ScreenKeybindings,
		ScreenThemeSelector,
	}

	for _, screen := range screens {
		t.Run("screen_"+string(rune(screen)), func(t *testing.T) {
			m.currentScreen = screen

			// Call View() which will call the appropriate render function
			view := m.View()

			if len(view) == 0 {
				t.Log("View returned empty string, but no panic")
			}
		})
	}
}

// TestMainScreenRendering tests main screen rendering specifically
func TestMainScreenRendering(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "1", Value: "Node 1", Position: &graph.Coordinate{X: 20, Y: 20}},
	}, nil)

	m := NewModelSimple(g, "aura")
	m.currentScreen = ScreenMain
	m.termWidth = 100
	m.termHeight = 50
	m.ready = true

	// Force call to renderMainScreen through View
	_ = m.View()
}

// TestMenuScreenRendering tests menu screen rendering
func TestMenuScreenRendering(t *testing.T) {
	g := graph.NewGraph(nil, nil)
	m := NewModelSimple(g, "aura")
	m.currentScreen = ScreenMenu
	m.termWidth = 100
	m.termHeight = 50
	m.ready = true

	_ = m.View()
}

// TestSearchScreenRendering tests search screen rendering
func TestSearchScreenRendering(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "1", Value: "TestNode"},
	}, nil)

	m := NewModelSimple(g, "aura")
	m.currentScreen = ScreenSearch
	m.termWidth = 100
	m.termHeight = 50
	m.ready = true
	m.searchQuery = "Test"

	_ = m.View()
}

// TestKeybindingsScreenRendering tests keybindings screen rendering
func TestKeybindingsScreenRendering(t *testing.T) {
	g := graph.NewGraph(nil, nil)
	m := NewModelSimple(g, "aura")
	m.currentScreen = ScreenKeybindings
	m.termWidth = 100
	m.termHeight = 50
	m.ready = true

	_ = m.View()
}

// TestThemeSelectorScreenRendering tests theme selector rendering
func TestThemeSelectorScreenRendering(t *testing.T) {
	g := graph.NewGraph(nil, nil)
	m := NewModelSimple(g, "aura")
	m.currentScreen = ScreenThemeSelector
	m.termWidth = 100
	m.termHeight = 50
	m.ready = true

	_ = m.View()
}

// TestWithKeyMapOption tests WithKeyMap option
func TestWithKeyMapOption(t *testing.T) {
	g := graph.NewGraph([]graph.Node{{ID: "1", Value: "Node"}}, nil)

	customKeys := DefaultKeyMap()
	_, err := NewModel(
		WithGraph(g),
		WithTheme("aura"),
		WithKeyMap(customKeys),
	)
	if err != nil {
		t.Fatalf("NewModel with custom keymap failed: %v", err)
	}
}

// TestWithStylesOption tests WithStyles option
func TestWithStylesOption(t *testing.T) {
	g := graph.NewGraph([]graph.Node{{ID: "1", Value: "Node"}}, nil)

	_, err := NewModel(
		WithGraph(g),
		WithStyles(nil), // Will use default
	)
	if err != nil {
		t.Fatalf("NewModel with custom styles failed: %v", err)
	}
}

// TestSearchScreenKeyHandling tests search screen key handling comprehensively
func TestSearchScreenKeyHandling(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "1", Value: "TestNode"},
		{ID: "2", Value: "OtherNode"},
	}, nil)

	m := NewModelSimple(g, "aura")
	m.currentScreen = ScreenSearch
	m.termWidth = 100
	m.termHeight = 50

	keys := []tea.KeyType{
		tea.KeyEsc,
		tea.KeyEnter,
		tea.KeyUp,
		tea.KeyDown,
	}

	for _, key := range keys {
		m.currentScreen = ScreenSearch
		keyMsg := tea.KeyMsg{Type: key}
		updatedModel, _ := m.Update(keyMsg)
		_ = updatedModel.(Model)
	}
}

// TestKeybindingsScreenKeyHandling tests keybindings screen keys
func TestKeybindingsScreenKeyHandling(t *testing.T) {
	g := graph.NewGraph(nil, nil)
	m := NewModelSimple(g, "aura")
	m.currentScreen = ScreenKeybindings
	m.termWidth = 100
	m.termHeight = 50

	keys := []tea.KeyType{
		tea.KeyEsc,
		tea.KeyEnter,
		tea.KeySpace,
	}

	for _, key := range keys {
		m.currentScreen = ScreenKeybindings
		keyMsg := tea.KeyMsg{Type: key}
		updatedModel, _ := m.Update(keyMsg)
		_ = updatedModel.(Model)
	}
}

// TestUpdateWithAllMessageTypes tests Update with all message types
func TestUpdateWithAllMessageTypes(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "1", Value: "Node 1", Position: &graph.Coordinate{X: 20, Y: 20}},
	}, nil)

	m := NewModelSimple(g, "aura")
	m.termWidth = 100
	m.termHeight = 50

	messages := []tea.Msg{
		tea.WindowSizeMsg{Width: 120, Height: 60},
		PanMsg{DX: 10, DY: 5},
		ZoomMsg{Delta: 0.1},
		FitViewMsg{},
		SelectNodeMsg{NodeID: "1"},
		SearchMsg{Query: "test"},
		ThemeChangeMsg{ThemeName: "dracula"},
		tea.KeyMsg{Type: tea.KeyEnter},
		tea.KeyMsg{Type: tea.KeyEsc},
		tea.KeyMsg{Type: tea.KeyUp},
		tea.KeyMsg{Type: tea.KeyDown},
		tea.KeyMsg{Type: tea.KeyLeft},
		tea.KeyMsg{Type: tea.KeyRight},
		tea.KeyMsg{Type: tea.KeySpace},
		tea.KeyMsg{Type: tea.KeyTab},
		tea.KeyMsg{Type: tea.KeyShiftTab},
		tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")},
		tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")},
		tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")},
		tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")},
		tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("+")},
		tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("-")},
	}

	for i, msg := range messages {
		t.Run("message_"+string(rune(i)), func(t *testing.T) {
			m.currentScreen = ScreenMain
			updatedModel, _ := m.Update(msg)
			_ = updatedModel.(Model)
		})
	}
}

// TestViewInAllStates tests View() in different model states
func TestViewInAllStates(t *testing.T) {
	tests := []struct {
		name   string
		ready  bool
		screen Screen
	}{
		{name: "not_ready_main", ready: false, screen: ScreenMain},
		{name: "ready_main", ready: true, screen: ScreenMain},
		{name: "ready_menu", ready: true, screen: ScreenMenu},
		{name: "ready_search", ready: true, screen: ScreenSearch},
		{name: "ready_keybindings", ready: true, screen: ScreenKeybindings},
		{name: "ready_theme_selector", ready: true, screen: ScreenThemeSelector},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := graph.NewGraph([]graph.Node{
				{ID: "1", Value: "Node", Position: &graph.Coordinate{X: 20, Y: 20}},
			}, nil)

			m := NewModelSimple(g, "aura")
			m.termWidth = 100
			m.termHeight = 50
			m.ready = tt.ready
			m.currentScreen = tt.screen

			view := m.View()
			_ = view // Use the variable
		})
	}
}
