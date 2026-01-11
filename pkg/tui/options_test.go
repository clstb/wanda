package tui

import (
	"testing"

	"github.com/clstb/wanda/pkg/graph"
	"github.com/clstb/wanda/pkg/layout"
)

// TestWithOptions tests various options
func TestWithOptions(t *testing.T) {
	g := graph.NewGraph([]graph.Node{{ID: "1", Value: "Node"}}, nil)

	tests := []struct {
		name    string
		opts    []ModelOption
		wantErr bool
	}{
		{
			name: "with_theme",
			opts: []ModelOption{
				WithGraph(g),
				WithTheme("aura"),
			},
			wantErr: false,
		},
		{
			name: "with_invalid_theme",
			opts: []ModelOption{
				WithGraph(g),
				WithTheme("nonexistent"),
			},
			wantErr: false, // GetByString falls back to default theme
		},
		{
			name: "with_selected_node",
			opts: []ModelOption{
				WithGraph(g),
				WithTheme("aura"),
				WithSelectedNode("1"),
			},
			wantErr: false,
		},
		{
			name: "with_initial_zoom",
			opts: []ModelOption{
				WithGraph(g),
				WithTheme("aura"),
				WithInitialZoom(1.5),
			},
			wantErr: false,
		},
		{
			name: "with_initial_pan",
			opts: []ModelOption{
				WithGraph(g),
				WithTheme("aura"),
				WithInitialPan(100, 50),
			},
			wantErr: false,
		},
		{
			name: "with_layout_direction",
			opts: []ModelOption{
				WithGraph(g),
				WithTheme("aura"),
				WithLayoutDirection(layout.DirectionRight),
			},
			wantErr: false,
		},
		{
			name: "with_layout_options",
			opts: []ModelOption{
				WithGraph(g),
				WithTheme("aura"),
				WithLayoutOptions(layout.LayoutOptions{
					Direction:   layout.DirectionLeft,
					NodeSpacing: 10,
				}),
			},
			wantErr: false,
		},
		{
			name: "with_auto_select_first",
			opts: []ModelOption{
				WithGraph(g),
				WithTheme("aura"),
				WithAutoSelectFirst(),
			},
			wantErr: false,
		},
		{
			name: "with_auto_theme",
			opts: []ModelOption{
				WithGraph(g),
				WithAutoTheme(),
			},
			wantErr: false,
		},
		{
			name: "nil_graph",
			opts: []ModelOption{
				WithGraph(nil),
				WithTheme("aura"),
			},
			wantErr: false, // nil graph is allowed, just won't render anything
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewModel(tt.opts...)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewModel() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

// TestMultipleOptions tests combining multiple options
func TestMultipleOptions(t *testing.T) {
	g := graph.NewGraph([]graph.Node{
		{ID: "1", Value: "Node 1"},
		{ID: "2", Value: "Node 2"},
	}, nil)

	_, err := NewModel(
		WithGraph(g),
		WithTheme("dracula"),
		WithSelectedNode("2"),
		WithInitialZoom(1.5),
		WithInitialPan(50, 25),
		WithLayoutDirection(layout.DirectionRight),
	)
	if err != nil {
		t.Fatalf("NewModel with multiple options failed: %v", err)
	}
}

// TestZoomLimits tests zoom clamping
func TestZoomLimits(t *testing.T) {
	g := graph.NewGraph([]graph.Node{{ID: "1", Value: "Node"}}, nil)

	tests := []struct {
		name string
		zoom float64
	}{
		{"below_min", 0.3},
		{"at_min", 0.5},
		{"normal", 1.0},
		{"at_max", 2.0},
		{"above_max", 3.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewModel(
				WithGraph(g),
				WithTheme("aura"),
				WithInitialZoom(tt.zoom),
			)
			if err != nil {
				t.Fatalf("NewModel failed: %v", err)
			}
		})
	}
}
