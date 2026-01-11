package tui

import (
	"testing"

	"github.com/clstb/wanda/pkg/graph"
)

// TestAllMessageTypes tests all custom message types
func TestAllMessageTypes(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "n1", Value: "Node 1", Position: &graph.Coordinate{X: 20, Y: 20}},
	}, nil)

	m := NewModelSimple(g, "aura")
	m.termWidth = 100
	m.termHeight = 50

	tests := []struct {
		name string
		msg  interface{}
	}{
		{name: "ShowMenuMsg", msg: ShowMenuMsg{}},
		{name: "HideMenuMsg", msg: HideMenuMsg{}},
		{name: "ShowSearchMsg", msg: ShowSearchMsg{}},
		{name: "ShowKeybindingsMsg", msg: ShowKeybindingsMsg{}},
		{name: "ThemeChangeMsg", msg: ThemeChangeMsg{ThemeName: "dracula"}},
		{name: "PanMsg", msg: PanMsg{DX: 10, DY: 5}},
		{name: "ZoomMsg", msg: ZoomMsg{Delta: 0.1}},
		{name: "SearchMsg", msg: SearchMsg{Query: "test"}},
		{name: "SelectNodeMsg", msg: SelectNodeMsg{NodeID: "n1"}},
		{name: "FitViewMsg", msg: FitViewMsg{}},
		{name: "QuitMsg", msg: QuitMsg{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			updatedModel, _ := m.Update(tt.msg)
			_ = updatedModel.(Model)
		})
	}
}

// TestMessageSequences tests sequences of messages
func TestMessageSequences(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "n1", Value: "Node 1", Position: &graph.Coordinate{X: 20, Y: 20}},
		{ID: "n2", Value: "Node 2", Position: &graph.Coordinate{X: 40, Y: 40}},
	}, []graph.Edge{
		{ID: "e1", Source: "n1", Target: "n2"},
	})

	sequences := []struct {
		name     string
		messages []interface{}
	}{
		{
			name: "menu_flow",
			messages: []interface{}{
				ShowMenuMsg{},
				HideMenuMsg{},
			},
		},
		{
			name: "search_flow",
			messages: []interface{}{
				ShowSearchMsg{},
				SearchMsg{Query: "Node"},
				SelectNodeMsg{NodeID: "n1"},
			},
		},
		{
			name: "zoom_and_pan",
			messages: []interface{}{
				ZoomMsg{Delta: 0.2},
				PanMsg{DX: 20, DY: 10},
				FitViewMsg{},
			},
		},
		{
			name: "theme_changes",
			messages: []interface{}{
				ThemeChangeMsg{ThemeName: "dracula"},
				ThemeChangeMsg{ThemeName: "atom"},
				ThemeChangeMsg{ThemeName: "catppuccin"},
				ThemeChangeMsg{ThemeName: "aura"},
			},
		},
	}

	for _, seq := range sequences {
		t.Run(seq.name, func(t *testing.T) {
			m := NewModelSimple(g, "aura")
			m.termWidth = 100
			m.termHeight = 50

			for _, msg := range seq.messages {
				updatedModel, _ := m.Update(msg)
				m = updatedModel.(Model)
			}
		})
	}
}

// TestExtremeValues tests handling of extreme input values
func TestExtremeValues(t *testing.T) {
	g := graph.NewGraph([]graph.Node{{ID: "n1", Value: "Node"}}, nil)

	tests := []struct {
		name string
		msg  interface{}
	}{
		{name: "huge_zoom_in", msg: ZoomMsg{Delta: 10.0}},
		{name: "huge_zoom_out", msg: ZoomMsg{Delta: -10.0}},
		{name: "large_pan_positive", msg: PanMsg{DX: 10000, DY: 10000}},
		{name: "large_pan_negative", msg: PanMsg{DX: -10000, DY: -10000}},
		{name: "select_nonexistent_node", msg: SelectNodeMsg{NodeID: "nonexistent"}},
		{name: "search_empty", msg: SearchMsg{Query: ""}},
		{name: "search_long", msg: SearchMsg{Query: string(make([]rune, 1000))}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewModelSimple(g, "aura")
			m.termWidth = 100
			m.termHeight = 50

			updatedModel, _ := m.Update(tt.msg)
			_ = updatedModel.(Model)
		})
	}
}

// TestEmptyGraphOperations tests operations on empty graphs
func TestEmptyGraphOperations(t *testing.T) {
	emptyGraph := graph.NewGraph(nil, nil)
	m := NewModelSimple(emptyGraph, "aura")
	m.termWidth = 100
	m.termHeight = 50

	operations := []interface{}{
		SelectNodeMsg{NodeID: "any"},
		SearchMsg{Query: "anything"},
		PanMsg{DX: 10, DY: 10},
		ZoomMsg{Delta: 0.1},
		FitViewMsg{},
		ShowMenuMsg{},
		ShowSearchMsg{},
		ShowKeybindingsMsg{},
		ThemeChangeMsg{ThemeName: "dracula"},
	}

	for i, op := range operations {
		t.Run("op_"+string(rune(i)), func(t *testing.T) {
			updatedModel, _ := m.Update(op)
			_ = updatedModel.(Model)
		})
	}
}
