package tui

import (
	"testing"

	"github.com/clstb/wanda/pkg/graph"
	"github.com/clstb/wanda/pkg/layout"
)

// TestEdgeRenderingAllDirections tests edge rendering comprehensively
func TestEdgeRenderingAllDirections(t *testing.T) {
	directions := []layout.Direction{
		layout.DirectionDown,
		layout.DirectionUp,
		layout.DirectionLeft,
		layout.DirectionRight,
	}

	// Test various edge configurations
	edgeConfigs := []struct {
		name string
		n1   graph.Coordinate
		n2   graph.Coordinate
	}{
		{
			name: "horizontal",
			n1:   graph.Coordinate{X: 20, Y: 20},
			n2:   graph.Coordinate{X: 60, Y: 20},
		},
		{
			name: "vertical",
			n1:   graph.Coordinate{X: 20, Y: 20},
			n2:   graph.Coordinate{X: 20, Y: 60},
		},
		{
			name: "diagonal_down_right",
			n1:   graph.Coordinate{X: 20, Y: 20},
			n2:   graph.Coordinate{X: 60, Y: 60},
		},
		{
			name: "diagonal_up_right",
			n1:   graph.Coordinate{X: 20, Y: 60},
			n2:   graph.Coordinate{X: 60, Y: 20},
		},
		{
			name: "diagonal_down_left",
			n1:   graph.Coordinate{X: 60, Y: 20},
			n2:   graph.Coordinate{X: 20, Y: 60},
		},
		{
			name: "diagonal_up_left",
			n1:   graph.Coordinate{X: 60, Y: 60},
			n2:   graph.Coordinate{X: 20, Y: 20},
		},
		{
			name: "far_apart",
			n1:   graph.Coordinate{X: 10, Y: 10},
			n2:   graph.Coordinate{X: 100, Y: 100},
		},
		{
			name: "close_together",
			n1:   graph.Coordinate{X: 20, Y: 20},
			n2:   graph.Coordinate{X: 25, Y: 25},
		},
	}

	for _, dir := range directions {
		for _, cfg := range edgeConfigs {
			t.Run(string(dir)+"_"+cfg.name, func(t *testing.T) {
				g := graph.NewGraph([]graph.Node{
					{ID: "n1", Value: "Node 1", Position: &cfg.n1},
					{ID: "n2", Value: "Node 2", Position: &cfg.n2},
				}, []graph.Edge{
					{ID: "e1", Source: "n1", Target: "n2"},
				})

				m := NewModelSimple(g, "aura")
				m.termWidth = 150
				m.termHeight = 150
				m.layoutOptions = layout.LayoutOptions{
					Direction:   dir,
					NodeSpacing: 6,
				}

				// Render the graph, which will call edge rendering functions
				_ = m.renderGraph()
			})
		}
	}
}

// TestMultipleEdges tests graphs with multiple edges
func TestMultipleEdges(t *testing.T) {
	// Star pattern
	g := graph.NewGraph([]graph.Node{
		{ID: "center", Value: "Center", Position: &graph.Coordinate{X: 50, Y: 50}},
		{ID: "n1", Value: "N1", Position: &graph.Coordinate{X: 30, Y: 30}},
		{ID: "n2", Value: "N2", Position: &graph.Coordinate{X: 70, Y: 30}},
		{ID: "n3", Value: "N3", Position: &graph.Coordinate{X: 70, Y: 70}},
		{ID: "n4", Value: "N4", Position: &graph.Coordinate{X: 30, Y: 70}},
	}, []graph.Edge{
		{ID: "e1", Source: "center", Target: "n1"},
		{ID: "e2", Source: "center", Target: "n2"},
		{ID: "e3", Source: "center", Target: "n3"},
		{ID: "e4", Source: "center", Target: "n4"},
	})

	m := NewModelSimple(g, "aura")
	m.termWidth = 150
	m.termHeight = 150

	_ = m.renderGraph()
}

// TestCyclicEdges tests graphs with cycles
func TestCyclicEdges(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "n1", Value: "Node 1", Position: &graph.Coordinate{X: 30, Y: 30}},
		{ID: "n2", Value: "Node 2", Position: &graph.Coordinate{X: 60, Y: 30}},
		{ID: "n3", Value: "Node 3", Position: &graph.Coordinate{X: 45, Y: 60}},
	}, []graph.Edge{
		{ID: "e1", Source: "n1", Target: "n2"},
		{ID: "e2", Source: "n2", Target: "n3"},
		{ID: "e3", Source: "n3", Target: "n1"}, // Cycle
	})

	m := NewModelSimple(g, "aura")
	m.termWidth = 150
	m.termHeight = 150

	_ = m.renderGraph()
}

// TestComplexGraphStructures tests various graph structures
func TestComplexGraphStructures(t *testing.T) {
	tests := []struct {
		name  string
		nodes []graph.Node
		edges []graph.Edge
	}{
		{
			name: "tree",
			nodes: []graph.Node{
				{ID: "root", Value: "Root", Position: &graph.Coordinate{X: 50, Y: 20}},
				{ID: "c1", Value: "Child1", Position: &graph.Coordinate{X: 30, Y: 50}},
				{ID: "c2", Value: "Child2", Position: &graph.Coordinate{X: 70, Y: 50}},
				{ID: "gc1", Value: "GC1", Position: &graph.Coordinate{X: 20, Y: 80}},
				{ID: "gc2", Value: "GC2", Position: &graph.Coordinate{X: 40, Y: 80}},
			},
			edges: []graph.Edge{
				{ID: "e1", Source: "root", Target: "c1"},
				{ID: "e2", Source: "root", Target: "c2"},
				{ID: "e3", Source: "c1", Target: "gc1"},
				{ID: "e4", Source: "c1", Target: "gc2"},
			},
		},
		{
			name: "dag",
			nodes: []graph.Node{
				{ID: "n1", Value: "N1", Position: &graph.Coordinate{X: 30, Y: 20}},
				{ID: "n2", Value: "N2", Position: &graph.Coordinate{X: 60, Y: 20}},
				{ID: "n3", Value: "N3", Position: &graph.Coordinate{X: 45, Y: 50}},
			},
			edges: []graph.Edge{
				{ID: "e1", Source: "n1", Target: "n3"},
				{ID: "e2", Source: "n2", Target: "n3"},
			},
		},
		{
			name: "chain",
			nodes: []graph.Node{
				{ID: "n1", Value: "N1", Position: &graph.Coordinate{X: 20, Y: 30}},
				{ID: "n2", Value: "N2", Position: &graph.Coordinate{X: 40, Y: 30}},
				{ID: "n3", Value: "N3", Position: &graph.Coordinate{X: 60, Y: 30}},
				{ID: "n4", Value: "N4", Position: &graph.Coordinate{X: 80, Y: 30}},
			},
			edges: []graph.Edge{
				{ID: "e1", Source: "n1", Target: "n2"},
				{ID: "e2", Source: "n2", Target: "n3"},
				{ID: "e3", Source: "n3", Target: "n4"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g := graph.NewGraph(tt.nodes, tt.edges)

			m := NewModelSimple(g, "aura")
			m.termWidth = 150
			m.termHeight = 150

			_ = m.renderGraph()
		})
	}
}

// TestSelectedAndHighlightedEdges tests edge rendering with selection
func TestSelectedAndHighlightedEdges(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "n1", Value: "Node 1", Position: &graph.Coordinate{X: 30, Y: 30}},
		{ID: "n2", Value: "Node 2", Position: &graph.Coordinate{X: 60, Y: 30}},
		{ID: "n3", Value: "Node 3", Position: &graph.Coordinate{X: 45, Y: 60}},
	}, []graph.Edge{
		{ID: "e1", Source: "n1", Target: "n2"},
		{ID: "e2", Source: "n1", Target: "n3"},
		{ID: "e3", Source: "n2", Target: "n3"},
	})

	// Test with different selected nodes
	nodes := []string{"n1", "n2", "n3"}

	for _, node := range nodes {
		t.Run("selected_"+node, func(t *testing.T) {
			m := NewModelSimple(g, "aura")
			m.termWidth = 150
			m.termHeight = 150
			m.selectedNodeID = node

			_ = m.renderGraph()
		})
	}
}

// TestEdgeRenderingWithZoom tests edge rendering at different zoom levels
func TestEdgeRenderingWithZoom(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "n1", Value: "Node 1", Position: &graph.Coordinate{X: 30, Y: 30}},
		{ID: "n2", Value: "Node 2", Position: &graph.Coordinate{X: 60, Y: 60}},
	}, []graph.Edge{
		{ID: "e1", Source: "n1", Target: "n2"},
	})

	zoomLevels := []float64{0.5, 0.7, 1.0, 1.3, 1.5, 2.0}

	for _, zoom := range zoomLevels {
		t.Run("zoom_"+string(rune(int(zoom*10))), func(t *testing.T) {
			m := NewModelSimple(g, "aura")
			m.termWidth = 150
			m.termHeight = 150
			m.zoomLevel = zoom

			_ = m.renderGraph()
		})
	}
}

// TestEdgeRenderingWithPanning tests edge rendering with different pan offsets
func TestEdgeRenderingWithPanning(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "n1", Value: "Node 1", Position: &graph.Coordinate{X: 50, Y: 50}},
		{ID: "n2", Value: "Node 2", Position: &graph.Coordinate{X: 100, Y: 100}},
	}, []graph.Edge{
		{ID: "e1", Source: "n1", Target: "n2"},
	})

	panConfigs := []struct {
		name string
		x    int
		y    int
	}{
		{name: "origin", x: 0, y: 0},
		{name: "right", x: 50, y: 0},
		{name: "down", x: 0, y: 50},
		{name: "diagonal", x: 30, y: 30},
		{name: "negative", x: -20, y: -20},
	}

	for _, cfg := range panConfigs {
		t.Run("pan_"+cfg.name, func(t *testing.T) {
			m := NewModelSimple(g, "aura")
			m.termWidth = 150
			m.termHeight = 150
			m.offsetX = cfg.x
			m.offsetY = cfg.y

			_ = m.renderGraph()
		})
	}
}

// TestLargeGraphRendering tests rendering of larger graphs
func TestLargeGraphRendering(t *testing.T) {
	// Create a grid of nodes
	nodes := make([]graph.Node, 0, 25)
	edges := make([]graph.Edge, 0, 40)

	for i := 0; i < 5; i++ {
		for j := 0; j < 5; j++ {
			id := string(rune('a' + i*5 + j))
			nodes = append(nodes, graph.Node{
				ID:       id,
				Value:    "Node " + id,
				Position: &graph.Coordinate{X: 20 + i*20, Y: 20 + j*20},
			})

			// Connect to right neighbor
			if i < 4 {
				edges = append(edges, graph.Edge{
					ID:     id + "_right",
					Source: id,
					Target: string(rune('a' + (i+1)*5 + j)),
				})
			}

			// Connect to bottom neighbor
			if j < 4 {
				edges = append(edges, graph.Edge{
					ID:     id + "_down",
					Source: id,
					Target: string(rune('a' + i*5 + j + 1)),
				})
			}
		}
	}

	g := graph.NewGraph(nodes, edges)

	m := NewModelSimple(g, "aura")
	m.termWidth = 200
	m.termHeight = 200

	_ = m.renderGraph()
}

// TestWithObstacleNodes tests edge routing with intermediate nodes
func TestWithObstacleNodes(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "start", Value: "Start", Position: &graph.Coordinate{X: 20, Y: 20}},
		{ID: "end", Value: "End", Position: &graph.Coordinate{X: 20, Y: 80}},
		{ID: "obs1", Value: "Obs1", Position: &graph.Coordinate{X: 20, Y: 40}},
		{ID: "obs2", Value: "Obs2", Position: &graph.Coordinate{X: 20, Y: 60}},
	}, []graph.Edge{
		{ID: "e1", Source: "start", Target: "end"},
	})

	m := NewModelSimple(g, "aura")
	m.termWidth = 150
	m.termHeight = 150

	_ = m.renderGraph()
}
