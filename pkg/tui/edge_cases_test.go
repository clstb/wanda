package tui

import (
	"testing"

	"github.com/clstb/wanda/pkg/graph"
	"github.com/clstb/wanda/pkg/layout"
)

// TestPathGenerationEdgeCases tests edge cases in path generation
func TestPathGenerationEdgeCases(t *testing.T) {
	tests := []struct {
		name   string
		source graph.Coordinate
		target graph.Coordinate
	}{
		{
			name:   "same_position",
			source: graph.Coordinate{X: 20, Y: 20},
			target: graph.Coordinate{X: 20, Y: 20},
		},
		{
			name:   "adjacent_horizontal",
			source: graph.Coordinate{X: 20, Y: 20},
			target: graph.Coordinate{X: 21, Y: 20},
		},
		{
			name:   "adjacent_vertical",
			source: graph.Coordinate{X: 20, Y: 20},
			target: graph.Coordinate{X: 20, Y: 21},
		},
		{
			name:   "diagonal_one_step",
			source: graph.Coordinate{X: 20, Y: 20},
			target: graph.Coordinate{X: 21, Y: 21},
		},
		{
			name:   "far_distance",
			source: graph.Coordinate{X: 0, Y: 0},
			target: graph.Coordinate{X: 1000, Y: 1000},
		},
		{
			name:   "negative_to_positive",
			source: graph.Coordinate{X: -50, Y: -50},
			target: graph.Coordinate{X: 50, Y: 50},
		},
		{
			name:   "backwards_horizontal",
			source: graph.Coordinate{X: 100, Y: 50},
			target: graph.Coordinate{X: 20, Y: 50},
		},
		{
			name:   "backwards_vertical",
			source: graph.Coordinate{X: 50, Y: 100},
			target: graph.Coordinate{X: 50, Y: 20},
		},
		{
			name:   "backwards_diagonal",
			source: graph.Coordinate{X: 100, Y: 100},
			target: graph.Coordinate{X: 20, Y: 20},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Test simpleOrthogonalPath
			path := simpleOrthogonalPath(tt.source, tt.target)

			if len(path) == 0 {
				t.Error("Expected non-empty path")
			}

			// Verify path starts at source
			if path[0] != tt.source {
				t.Errorf("Path should start at source %v, got %v", tt.source, path[0])
			}

			// Verify path ends at target
			if path[len(path)-1] != tt.target {
				t.Errorf("Path should end at target %v, got %v", tt.target, path[len(path)-1])
			}

			// Verify path is orthogonal (no diagonal segments)
			for i := 1; i < len(path); i++ {
				prev := path[i-1]
				curr := path[i]
				if prev.X != curr.X && prev.Y != curr.Y {
					t.Errorf("Non-orthogonal segment from %v to %v", prev, curr)
				}
			}
		})
	}
}

// TestRenderGraphWithExtremeValues tests rendering with extreme values
func TestRenderGraphWithExtremeValues(t *testing.T) {
	tests := []struct {
		name       string
		termWidth  int
		termHeight int
		offsetX    int
		offsetY    int
		zoom       float64
	}{
		{name: "tiny_terminal", termWidth: 1, termHeight: 1, offsetX: 0, offsetY: 0, zoom: 1.0},
		{name: "huge_terminal", termWidth: 1000, termHeight: 1000, offsetX: 0, offsetY: 0, zoom: 1.0},
		{name: "huge_offset", termWidth: 100, termHeight: 50, offsetX: 10000, offsetY: 10000, zoom: 1.0},
		{name: "negative_offset", termWidth: 100, termHeight: 50, offsetX: -10000, offsetY: -10000, zoom: 1.0},
		{name: "min_zoom", termWidth: 100, termHeight: 50, offsetX: 0, offsetY: 0, zoom: 0.5},
		{name: "max_zoom", termWidth: 100, termHeight: 50, offsetX: 0, offsetY: 0, zoom: 2.0},
	}

	g := graph.NewGraph([]graph.Node{
		{ID: "n1", Value: "Node 1", Position: &graph.Coordinate{X: 50, Y: 50}},
		{ID: "n2", Value: "Node 2", Position: &graph.Coordinate{X: 100, Y: 100}},
	}, []graph.Edge{
		{ID: "e1", Source: "n1", Target: "n2"},
	})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewModelSimple(g, "aura")
			m.termWidth = tt.termWidth
			m.termHeight = tt.termHeight
			m.offsetX = tt.offsetX
			m.offsetY = tt.offsetY
			m.zoomLevel = tt.zoom

			// Should not panic
			_ = m.renderGraph()
		})
	}
}

// TestNodePositionEdgeCases tests node positioning edge cases
func TestNodePositionEdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		nodes []graph.Node
	}{
		{
			name: "nodes_at_origin",
			nodes: []graph.Node{
				{ID: "n1", Value: "Node 1", Position: &graph.Coordinate{X: 0, Y: 0}},
				{ID: "n2", Value: "Node 2", Position: &graph.Coordinate{X: 0, Y: 0}},
			},
		},
		{
			name: "nodes_with_nil_positions",
			nodes: []graph.Node{
				{ID: "n1", Value: "Node 1", Position: nil},
				{ID: "n2", Value: "Node 2", Position: &graph.Coordinate{X: 50, Y: 50}},
			},
		},
		{
			name: "nodes_far_apart",
			nodes: []graph.Node{
				{ID: "n1", Value: "Node 1", Position: &graph.Coordinate{X: -1000, Y: -1000}},
				{ID: "n2", Value: "Node 2", Position: &graph.Coordinate{X: 1000, Y: 1000}},
			},
		},
		{
			name: "nodes_in_line_horizontal",
			nodes: []graph.Node{
				{ID: "n1", Value: "N1", Position: &graph.Coordinate{X: 10, Y: 50}},
				{ID: "n2", Value: "N2", Position: &graph.Coordinate{X: 20, Y: 50}},
				{ID: "n3", Value: "N3", Position: &graph.Coordinate{X: 30, Y: 50}},
				{ID: "n4", Value: "N4", Position: &graph.Coordinate{X: 40, Y: 50}},
			},
		},
		{
			name: "nodes_in_line_vertical",
			nodes: []graph.Node{
				{ID: "n1", Value: "N1", Position: &graph.Coordinate{X: 50, Y: 10}},
				{ID: "n2", Value: "N2", Position: &graph.Coordinate{X: 50, Y: 20}},
				{ID: "n3", Value: "N3", Position: &graph.Coordinate{X: 50, Y: 30}},
				{ID: "n4", Value: "N4", Position: &graph.Coordinate{X: 50, Y: 40}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := graph.NewGraph(tt.nodes, nil)
			m := NewModelSimple(g, "aura")
			m.termWidth = 200
			m.termHeight = 200

			// Should not panic
			_ = m.renderGraph()
		})
	}
}

// TestEdgeRenderingEdgeCases tests edge rendering edge cases
func TestEdgeRenderingEdgeCases(t *testing.T) {
	tests := []struct {
		name  string
		nodes []graph.Node
		edges []graph.Edge
	}{
		{
			name: "edge_to_self",
			nodes: []graph.Node{
				{ID: "n1", Value: "Node 1", Position: &graph.Coordinate{X: 50, Y: 50}},
			},
			edges: []graph.Edge{
				{ID: "e1", Source: "n1", Target: "n1"},
			},
		},
		{
			name: "multiple_edges_same_direction",
			nodes: []graph.Node{
				{ID: "n1", Value: "Node 1", Position: &graph.Coordinate{X: 20, Y: 20}},
				{ID: "n2", Value: "Node 2", Position: &graph.Coordinate{X: 60, Y: 20}},
			},
			edges: []graph.Edge{
				{ID: "e1", Source: "n1", Target: "n2"},
				{ID: "e2", Source: "n1", Target: "n2"},
				{ID: "e3", Source: "n1", Target: "n2"},
			},
		},
		{
			name: "bidirectional_edges",
			nodes: []graph.Node{
				{ID: "n1", Value: "Node 1", Position: &graph.Coordinate{X: 20, Y: 20}},
				{ID: "n2", Value: "Node 2", Position: &graph.Coordinate{X: 60, Y: 20}},
			},
			edges: []graph.Edge{
				{ID: "e1", Source: "n1", Target: "n2"},
				{ID: "e2", Source: "n2", Target: "n1"},
			},
		},
		{
			name: "edge_with_missing_source",
			nodes: []graph.Node{
				{ID: "n1", Value: "Node 1", Position: &graph.Coordinate{X: 20, Y: 20}},
			},
			edges: []graph.Edge{
				{ID: "e1", Source: "missing", Target: "n1"},
			},
		},
		{
			name: "edge_with_missing_target",
			nodes: []graph.Node{
				{ID: "n1", Value: "Node 1", Position: &graph.Coordinate{X: 20, Y: 20}},
			},
			edges: []graph.Edge{
				{ID: "e1", Source: "n1", Target: "missing"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := graph.NewGraph(tt.nodes, tt.edges)
			m := NewModelSimple(g, "aura")
			m.termWidth = 150
			m.termHeight = 150

			// Should not panic even with invalid edges
			_ = m.renderGraph()
		})
	}
}

// TestSearchEdgeCases tests search functionality edge cases
func TestSearchEdgeCases(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "test1", Value: "Test Node"},
		{ID: "test2", Value: "Another Test"},
		{ID: "special", Value: "Special!@#$%"},
		{ID: "unicode", Value: "Unicode 世界 🌍"},
	}, nil)

	queries := []string{
		"",
		" ",
		"test",
		"TEST",
		"nonexistent",
		"!@#$%",
		"世界",
		"🌍",
		string(make([]rune, 1000)), // Very long query
	}

	for _, query := range queries {
		t.Run("query_"+query[:min(len(query), 20)], func(t *testing.T) {
			m := NewModelSimple(g, "aura")
			m.currentScreen = ScreenSearch
			m.termWidth = 100
			m.termHeight = 50

			// Set search query
			updatedModel, _ := m.Update(SearchMsg{Query: query})
			_ = updatedModel.(Model)

			// Try to render
			_ = m.View()
		})
	}
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// TestNodeSelectionEdgeCases tests node selection edge cases
func TestNodeSelectionEdgeCases(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "n1", Value: "Node 1", Position: &graph.Coordinate{X: 50, Y: 50}},
	}, nil)

	selections := []string{
		"",
		"n1",
		"nonexistent",
		string(make([]rune, 1000)),
	}

	for _, sel := range selections {
		t.Run("select_"+sel[:min(len(sel), 20)], func(t *testing.T) {
			m := NewModelSimple(g, "aura")
			m.termWidth = 100
			m.termHeight = 50

			updatedModel, _ := m.Update(SelectNodeMsg{NodeID: sel})
			_ = updatedModel.(Model)
		})
	}
}

// TestRenderWithAllLayoutDirections tests rendering in all directions with edge cases
func TestRenderWithAllLayoutDirections(t *testing.T) {
	// Create a complex graph
	nodes := []graph.Node{}
	edges := []graph.Edge{}

	// Create a 3x3 grid
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			id := string(rune('a' + i*3 + j))
			nodes = append(nodes, graph.Node{
				ID:       id,
				Value:    "Node " + id,
				Position: &graph.Coordinate{X: 20 + i*40, Y: 20 + j*40},
			})

			// Connect to right neighbor
			if i < 2 {
				edges = append(edges, graph.Edge{
					ID:     id + "_r",
					Source: id,
					Target: string(rune('a' + (i+1)*3 + j)),
				})
			}

			// Connect to bottom neighbor
			if j < 2 {
				edges = append(edges, graph.Edge{
					ID:     id + "_d",
					Source: id,
					Target: string(rune('a' + i*3 + j + 1)),
				})
			}
		}
	}

	g := graph.NewGraph(nodes, edges)

	directions := []layout.Direction{
		layout.DirectionDown,
		layout.DirectionUp,
		layout.DirectionLeft,
		layout.DirectionRight,
	}

	for _, dir := range directions {
		t.Run(string(dir), func(t *testing.T) {
			m := NewModelSimple(g, "aura")
			m.termWidth = 200
			m.termHeight = 200
			m.layoutOptions = layout.LayoutOptions{
				Direction:   dir,
				NodeSpacing: 6,
			}

			// Test with different zoom and pan values
			zooms := []float64{0.5, 1.0, 2.0}
			offsets := []struct{ x, y int }{
				{0, 0},
				{50, 50},
				{-50, -50},
			}

			for _, zoom := range zooms {
				for _, offset := range offsets {
					m.zoomLevel = zoom
					m.offsetX = offset.x
					m.offsetY = offset.y
					_ = m.renderGraph()
				}
			}
		})
	}
}

// TestUpdateWithRapidMessages tests handling of rapid message sequences
func TestUpdateWithRapidMessages(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "n1", Value: "Node 1", Position: &graph.Coordinate{X: 50, Y: 50}},
	}, nil)

	m := NewModelSimple(g, "aura")
	m.termWidth = 100
	m.termHeight = 50

	// Rapid zoom in/out
	for i := 0; i < 100; i++ {
		updatedModel, _ := m.Update(ZoomMsg{Delta: 0.01})
		m = updatedModel.(Model)
	}

	for i := 0; i < 100; i++ {
		updatedModel, _ := m.Update(ZoomMsg{Delta: -0.01})
		m = updatedModel.(Model)
	}

	// Rapid panning
	for i := 0; i < 100; i++ {
		updatedModel, _ := m.Update(PanMsg{DX: 1, DY: 1})
		m = updatedModel.(Model)
	}

	// Should not panic or produce invalid state
	if m.zoomLevel < 0 {
		t.Error("Zoom level became negative")
	}
}

// TestSpecialNodeValues tests rendering with special characters
func TestSpecialNodeValues(t *testing.T) {
	specialValues := []string{
		"",
		" ",
		string(make([]rune, 100)), // Very long
		"\n\t\r",                  // Whitespace characters
		"<>&\"'",                  // HTML special chars
		"世界",                      // Unicode
		"🌍🌎🌏",                     // Emojis
		"Line1\nLine2",            // Newline
	}

	for i, val := range specialValues {
		t.Run("value_"+string(rune('a'+i)), func(t *testing.T) {
			g := graph.NewGraph([]graph.Node{
				{ID: "n1", Value: val, Position: &graph.Coordinate{X: 50, Y: 50}},
			}, nil)

			m := NewModelSimple(g, "aura")
			m.termWidth = 150
			m.termHeight = 150

			// Should not panic
			_ = m.renderGraph()
			_ = m.View()
		})
	}
}
