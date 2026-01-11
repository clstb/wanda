package tui

import (
	"github.com/clstb/wanda/pkg/graph"
	"github.com/clstb/wanda/pkg/layout"
	"github.com/clstb/wanda/pkg/tui/theme"
)

// ModelOption sets an option on the TUI Model.
// This follows the functional options pattern used in glamour and other Bubbletea components.
type ModelOption func(*Model) error

// WithGraph sets the graph to visualize.
func WithGraph(g *graph.Graph) ModelOption {
	return func(m *Model) error {
		m.graph = g
		return nil
	}
}

// WithTheme sets the visual theme for the TUI.
// Theme names include: "aura", "dracula", "monokai", etc.
func WithTheme(themeName string) ModelOption {
	return func(m *Model) error {
		t := theme.GetByString(themeName)
		m.theme = t
		m.styles = theme.NewStyles(t)
		return nil
	}
}

// WithKeyMap sets custom keybindings for navigation and actions.
func WithKeyMap(keyMap KeyMap) ModelOption {
	return func(m *Model) error {
		m.keyMap = keyMap
		return nil
	}
}

// WithStyles sets custom lipgloss styles for rendering.
// This allows complete control over the visual appearance.
func WithStyles(styles *theme.Styles) ModelOption {
	return func(m *Model) error {
		m.styles = styles
		return nil
	}
}

// WithAutoTheme automatically selects light or dark theme based on terminal settings.
func WithAutoTheme() ModelOption {
	return func(m *Model) error {
		t := theme.GetAuto()
		m.theme = t
		m.styles = theme.NewStyles(t)
		return nil
	}
}

// WithSelectedNode sets the initially selected node.
func WithSelectedNode(nodeID string) ModelOption {
	return func(m *Model) error {
		m.selectedNodeID = nodeID
		return nil
	}
}

// WithAutoSelectFirst automatically selects the first node when a graph is loaded.
func WithAutoSelectFirst() ModelOption {
	return func(m *Model) error {
		m.autoSelectFirst = true
		return nil
	}
}

// WithInitialZoom sets the initial zoom level.
// Valid range: 0.5 (50%) to 2.0 (200%)
func WithInitialZoom(zoom float64) ModelOption {
	return func(m *Model) error {
		if zoom < 0.5 {
			zoom = 0.5
		}
		if zoom > 2.0 {
			zoom = 2.0
		}
		m.zoomLevel = zoom
		return nil
	}
}

// WithInitialPan sets the initial viewport offset.
func WithInitialPan(x, y int) ModelOption {
	return func(m *Model) error {
		m.offsetX = x
		m.offsetY = y
		return nil
	}
}

// WithOptions sets multiple Model options within a single ModelOption.
func WithOptions(options ...ModelOption) ModelOption {
	return func(m *Model) error {
		for _, o := range options {
			if err := o(m); err != nil {
				return err
			}
		}
		return nil
	}
}

// WithLayoutDirection sets the graph layout direction.
// Valid directions: layout.DirectionDown, layout.DirectionUp, layout.DirectionRight, layout.DirectionLeft
func WithLayoutDirection(direction layout.Direction) ModelOption {
	return func(m *Model) error {
		m.layoutOptions.Direction = direction
		return nil
	}
}

// WithLayoutOptions sets custom layout options for the graph.
func WithLayoutOptions(opts layout.LayoutOptions) ModelOption {
	return func(m *Model) error {
		m.layoutOptions = opts
		return nil
	}
}
