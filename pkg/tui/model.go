// Package tui implements the terminal user interface for graph visualization.
// It uses the Bubbletea framework to create an interactive TUI with support for
// pan, zoom, search, and theme switching. The implementation follows The Elm Architecture
// pattern with a Model-Update-View cycle.
package tui

import (
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/clstb/wanda/pkg/graph"
	"github.com/clstb/wanda/pkg/layout"
	"github.com/clstb/wanda/pkg/tui/theme"
)

// Screen represents different UI screens/overlays
type Screen int

const (
	ScreenMain Screen = iota
	ScreenMenu
	ScreenSearch
	ScreenKeybindings
	ScreenThemeSelector
)

// Model represents the main bubbletea model
type Model struct {
	// Core data
	graph *graph.Graph
	theme *theme.Theme

	// Styling
	styles *theme.Styles

	// Keybindings
	keyMap KeyMap

	// UI state
	currentScreen Screen
	termWidth     int
	termHeight    int

	// Viewport for scrolling
	viewport viewport.Model

	// Search input
	searchInput textinput.Model
	searchQuery string

	// Selection state
	selectedNodeID  string
	autoSelectFirst bool // Automatically select first node when graph is loaded

	// Pan offset
	offsetX int
	offsetY int

	// Zoom level (1.0 = normal)
	zoomLevel float64

	// Layout options
	layoutOptions layout.LayoutOptions

	// Ready flag
	ready bool
}

// NewModel creates a new bubbletea model
// NewModel creates a new TUI model for the given graph and theme.
// The model is initialized in the main screen with default zoom level (1.0).
//
// Parameters:
//   - g: The graph to visualize
//   - themeName: Name of the theme to use (e.g., "aura", "dracula")
//
// Returns a Model ready to be used with Bubbletea's Program.

func NewModel(options ...ModelOption) (Model, error) {
	// Create search input
	ti := textinput.New()
	ti.Placeholder = "Search nodes..."
	ti.CharLimit = 100
	ti.Width = 40

	// Default theme
	defaultTheme := theme.GetAuto()

	m := Model{
		graph:           nil,
		theme:           defaultTheme,
		styles:          theme.NewStyles(defaultTheme),
		keyMap:          DefaultKeyMap(),
		currentScreen:   ScreenMain,
		searchInput:     ti,
		zoomLevel:       1.0,
		layoutOptions:   layout.DefaultLayoutOptions(),
		ready:           false,
		autoSelectFirst: true, // Auto-select first node by default
	}

	// Apply options
	for _, o := range options {
		if err := o(&m); err != nil {
			return Model{}, err
		}
	}

	// Regenerate styles if theme was changed via options
	if m.styles == nil {
		m.styles = theme.NewStyles(m.theme)
	}

	// Auto-select first node if enabled
	if m.autoSelectFirst && m.graph != nil && len(m.graph.Nodes) > 0 && m.selectedNodeID == "" {
		m.selectedNodeID = m.graph.Nodes[0].ID
	}

	return m, nil
}

// NewModel creates a new TUI model with graph and theme.
// Deprecated: Use NewModel with ModelOption for better configurability.
func NewModelSimple(g *graph.Graph, themeName string) Model {
	m, _ := NewModel(
		WithGraph(g),
		WithTheme(themeName),
		WithAutoSelectFirst(),
	)
	return m
}

// Run is a convenience function that creates a new Model and runs the bubbletea program.
// It returns any error encountered during model creation or program execution.
func Run(g *graph.Graph, options ...ModelOption) error {
	// Prepend the graph option
	opts := append([]ModelOption{WithGraph(g)}, options...)

	m, err := NewModel(opts...)
	if err != nil {
		return err
	}

	p := tea.NewProgram(m, tea.WithAltScreen())
	_, err = p.Run()
	return err
}

// Init initializes the model
func (m Model) Init() tea.Cmd {
	return nil
}

// Update handles messages and updates model state
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		// Handle keyboard input based on current screen
		cmd = m.handleKeyPress(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}

	case tea.WindowSizeMsg:
		m.termWidth = msg.Width
		m.termHeight = msg.Height

		if !m.ready {
			// Initialize viewport on first resize
			m.viewport = viewport.New(msg.Width, msg.Height-1) // -1 for status line
			m.viewport.YPosition = 0
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = msg.Height - 1
		}

	case PanMsg:
		m.offsetX += msg.DX
		m.offsetY += msg.DY

	case ZoomMsg:
		m.zoomLevel += msg.Delta
		if m.zoomLevel < 0.5 {
			m.zoomLevel = 0.5
		}
		if m.zoomLevel > 2.0 {
			m.zoomLevel = 2.0
		}

	case SearchMsg:
		m.searchQuery = msg.Query
		// TODO: Highlight matching nodes

	case SelectNodeMsg:
		m.selectedNodeID = msg.NodeID

	case ShowMenuMsg:
		m.currentScreen = ScreenMenu

	case HideMenuMsg:
		m.currentScreen = ScreenMain

	case ShowSearchMsg:
		m.currentScreen = ScreenSearch
		m.searchInput.Focus()
		cmds = append(cmds, textinput.Blink)

	case ShowKeybindingsMsg:
		m.currentScreen = ScreenKeybindings

	case ThemeChangeMsg:
		m.theme = theme.GetByString(msg.ThemeName)
		m.styles = theme.NewStyles(m.theme)

	case FitViewMsg:
		// Center the view on the graph
		m.offsetX = 0
		m.offsetY = 0
		m.zoomLevel = 1.0

	case QuitMsg:
		return m, tea.Quit
	}

	// Update search input if on search screen
	if m.currentScreen == ScreenSearch {
		m.searchInput, cmd = m.searchInput.Update(msg)
		cmds = append(cmds, cmd)
	}

	// Update viewport
	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

// handleKeyPress handles keyboard input based on current screen
func (m Model) handleKeyPress(msg tea.KeyMsg) tea.Cmd {
	switch m.currentScreen {
	case ScreenMain:
		return m.handleMainScreenKeys(msg)
	case ScreenMenu:
		return m.handleMenuScreenKeys(msg)
	case ScreenSearch:
		return m.handleSearchScreenKeys(msg)
	case ScreenKeybindings:
		return m.handleKeybindingsScreenKeys(msg)
	case ScreenThemeSelector:
		return m.handleThemeSelectorKeys(msg)
	default:
		return nil
	}
}

// handleMainScreenKeys handles keys on main screen (graph view)
func (m Model) handleMainScreenKeys(msg tea.KeyMsg) tea.Cmd {
	switch {
	case key.Matches(msg, m.keyMap.Quit):
		return func() tea.Msg { return QuitMsg{} }

	case key.Matches(msg, m.keyMap.Menu):
		return func() tea.Msg { return ShowMenuMsg{} }

	case key.Matches(msg, m.keyMap.Search):
		return func() tea.Msg { return ShowSearchMsg{} }

	case key.Matches(msg, m.keyMap.Help):
		return func() tea.Msg { return ShowKeybindingsMsg{} }

	case key.Matches(msg, m.keyMap.Center):
		return func() tea.Msg { return FitViewMsg{} }

	// Navigation - spatial node selection
	case key.Matches(msg, m.keyMap.Up):
		return m.selectNodeInDirection("up")
	case key.Matches(msg, m.keyMap.Down):
		return m.selectNodeInDirection("down")
	case key.Matches(msg, m.keyMap.Left):
		return m.selectNodeInDirection("left")
	case key.Matches(msg, m.keyMap.Right):
		return m.selectNodeInDirection("right")

	// Fast panning
	case key.Matches(msg, m.keyMap.FastUp):
		return func() tea.Msg { return PanMsg{DX: 0, DY: -8} }
	case key.Matches(msg, m.keyMap.FastDown):
		return func() tea.Msg { return PanMsg{DX: 0, DY: 8} }
	case key.Matches(msg, m.keyMap.FastLeft):
		return func() tea.Msg { return PanMsg{DX: -25, DY: 0} }
	case key.Matches(msg, m.keyMap.FastRight):
		return func() tea.Msg { return PanMsg{DX: 25, DY: 0} }

	// Node cycling
	case key.Matches(msg, m.keyMap.NextNode):
		return m.selectNextNode(false)
	case key.Matches(msg, m.keyMap.PrevNode):
		return m.selectNextNode(true)
	}

	return nil
}

// handleMenuScreenKeys handles keys on menu screen
func (m Model) handleMenuScreenKeys(msg tea.KeyMsg) tea.Cmd {
	switch {
	case key.Matches(msg, m.keyMap.Escape), key.Matches(msg, m.keyMap.Quit):
		return func() tea.Msg { return HideMenuMsg{} }
	}
	return nil
}

// handleSearchScreenKeys handles keys on search screen
func (m Model) handleSearchScreenKeys(msg tea.KeyMsg) tea.Cmd {
	switch {
	case key.Matches(msg, m.keyMap.Escape):
		m.searchInput.Blur()
		return func() tea.Msg { return HideMenuMsg{} }
	case key.Matches(msg, m.keyMap.Enter):
		query := m.searchInput.Value()
		m.searchInput.Blur()
		return tea.Batch(
			func() tea.Msg { return SearchMsg{Query: query} },
			func() tea.Msg { return HideMenuMsg{} },
		)
	}
	return nil
}

// handleKeybindingsScreenKeys handles keys on keybindings screen
func (m Model) handleKeybindingsScreenKeys(msg tea.KeyMsg) tea.Cmd {
	switch {
	case key.Matches(msg, m.keyMap.Escape), key.Matches(msg, m.keyMap.Quit):
		return func() tea.Msg { return HideMenuMsg{} }
	}
	return nil
}

// handleThemeSelectorKeys handles keys on theme selector screen
func (m Model) handleThemeSelectorKeys(msg tea.KeyMsg) tea.Cmd {
	switch {
	case key.Matches(msg, m.keyMap.Escape), key.Matches(msg, m.keyMap.Quit):
		return func() tea.Msg { return HideMenuMsg{} }
	}
	return nil
}

// selectNextNode cycles through nodes in the graph
func (m Model) selectNextNode(reverse bool) tea.Cmd {
	if m.graph == nil || len(m.graph.Nodes) == 0 {
		return nil
	}

	nodes := m.graph.Nodes
	currentIndex := -1

	// Find current node index
	for i, node := range nodes {
		if node.ID == m.selectedNodeID {
			currentIndex = i
			break
		}
	}

	// Calculate next index
	var nextIndex int
	if currentIndex == -1 {
		// No node selected, select first or last
		if reverse {
			nextIndex = len(nodes) - 1
		} else {
			nextIndex = 0
		}
	} else {
		// Move to next/previous
		if reverse {
			nextIndex = currentIndex - 1
			if nextIndex < 0 {
				nextIndex = len(nodes) - 1
			}
		} else {
			nextIndex = currentIndex + 1
			if nextIndex >= len(nodes) {
				nextIndex = 0
			}
		}
	}

	nextNodeID := nodes[nextIndex].ID
	return func() tea.Msg {
		return SelectNodeMsg{NodeID: nextNodeID}
	}
}

// selectNodeInDirection finds and selects the nearest node in the given direction
// direction: "up", "down", "left", "right"
func (m Model) selectNodeInDirection(direction string) tea.Cmd {
	if m.graph == nil || len(m.graph.Nodes) == 0 {
		return nil
	}

	// Get node positions
	positions := calculateNodePositions(m, m.graph, m.termWidth, m.termHeight)

	// If no node is selected, select the first one
	if m.selectedNodeID == "" {
		if len(m.graph.Nodes) > 0 {
			return func() tea.Msg {
				return SelectNodeMsg{NodeID: m.graph.Nodes[0].ID}
			}
		}
		return nil
	}

	// Get current node position
	currentPos, ok := positions[m.selectedNodeID]
	if !ok {
		return nil
	}

	// Find the nearest node in the specified direction
	var bestNode *graph.Node
	var bestDistance float64 = -1

	// For up/down, track the closest Y level first
	var closestYDist float64 = -1
	if direction == "up" || direction == "down" {
		// First pass: find the closest Y level
		for i := range m.graph.Nodes {
			node := &m.graph.Nodes[i]
			if node.ID == m.selectedNodeID {
				continue
			}
			pos, ok := positions[node.ID]
			if !ok {
				continue
			}

			dy := float64(pos.Y - currentPos.Y)

			// Check direction
			if (direction == "up" && pos.Y >= currentPos.Y) || (direction == "down" && pos.Y <= currentPos.Y) {
				continue
			}

			yDist := absFloat(dy)
			if closestYDist < 0 || yDist < closestYDist {
				closestYDist = yDist
			}
		}
	}

	for i := range m.graph.Nodes {
		node := &m.graph.Nodes[i]
		if node.ID == m.selectedNodeID {
			continue
		}

		pos, ok := positions[node.ID]
		if !ok {
			continue
		}

		dx := float64(pos.X - currentPos.X)
		dy := float64(pos.Y - currentPos.Y)

		// Check if node is in the right direction with stricter criteria
		var inDirection bool
		var distance float64

		switch direction {
		case "up":
			// Must be above (smaller Y) and on the closest Y level
			inDirection = pos.Y < currentPos.Y
			if inDirection {
				yDist := absFloat(dy)
				// Only consider nodes on the closest Y level (with small tolerance)
				if closestYDist >= 0 && yDist > closestYDist+0.1 {
					continue
				}
				// Within the closest layer, minimize X distance
				distance = absFloat(dx)
			}

		case "down":
			// Must be below (larger Y) and on the closest Y level
			inDirection = pos.Y > currentPos.Y
			if inDirection {
				yDist := absFloat(dy)
				// Only consider nodes on the closest Y level (with small tolerance)
				if closestYDist >= 0 && yDist > closestYDist+0.1 {
					continue
				}
				// Within the closest layer, minimize X distance
				distance = absFloat(dx)
			}

		case "left":
			// Must be to the left (smaller X)
			inDirection = pos.X < currentPos.X
			if inDirection {
				// For horizontal movement, strongly prefer same level (same Y)
				// But don't make the penalty so high that we skip nearby levels
				distance = absFloat(dx) + absFloat(dy)*10.0
			}

		case "right":
			// Must be to the right (larger X)
			inDirection = pos.X > currentPos.X
			if inDirection {
				// For horizontal movement, strongly prefer same level (same Y)
				// But don't make the penalty so high that we skip nearby levels
				distance = absFloat(dx) + absFloat(dy)*10.0
			}
		}

		if !inDirection {
			continue
		}

		if bestDistance < 0 || distance < bestDistance {
			bestDistance = distance
			bestNode = node
		}
	}

	if bestNode == nil {
		return nil // No node found in that direction
	}

	return tea.Batch(
		func() tea.Msg { return SelectNodeMsg{NodeID: bestNode.ID} },
		m.ensureNodeVisible(bestNode.ID, positions),
	)
}

// ensureNodeVisible pans the viewport to ensure the selected node is visible
func (m Model) ensureNodeVisible(nodeID string, positions NodePositions) tea.Cmd {
	pos, ok := positions[nodeID]
	if !ok {
		return nil
	}

	// Apply current offset to get screen position
	// Screen = Graph - ViewportOffset (same as rendering)
	screenX := pos.X - m.offsetX
	screenY := pos.Y - m.offsetY

	// Calculate if node is outside viewport
	// Node rendering spans from (Y - IDOffset) to (Y + FrameHeight)
	nodeTop := screenY - IDOffset
	nodeBottom := screenY + FrameHeight
	nodeLeft := screenX
	nodeRight := screenX + TotalNodeWidth

	// Margins to keep node away from edges
	margin := 5

	var panDX, panDY int

	// Check horizontal bounds
	// Offset logic: screenX = graphX - offsetX
	// Increasing offset shifts viewport RIGHT (items move LEFT on screen)
	// Decreasing offset shifts viewport LEFT (items move RIGHT on screen)

	if nodeLeft < margin {
		// Node is too far LEFT on screen - shift viewport LEFT to bring it in
		// Need to DECREASE offset
		panDX = nodeLeft - margin // This will be negative
	} else if nodeRight > m.termWidth-margin {
		// Node is too far RIGHT on screen - shift viewport RIGHT to bring it in
		// Need to INCREASE offset
		panDX = nodeRight - (m.termWidth - margin) // This will be positive
	}

	// Check vertical bounds
	if nodeTop < margin {
		// Node is too far UP on screen - shift viewport UP to bring it in
		// Need to DECREASE offset
		panDY = nodeTop - margin // This will be negative
	} else if nodeBottom > m.termHeight-margin {
		// Node is too far DOWN on screen - shift viewport DOWN to bring it in
		// Need to INCREASE offset
		panDY = nodeBottom - (m.termHeight - margin) // This will be positive
	}

	if panDX != 0 || panDY != 0 {
		return func() tea.Msg { return PanMsg{DX: panDX, DY: panDY} }
	}

	return nil
}

func absFloat(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}

// View renders the UI
func (m Model) View() string {
	if !m.ready {
		return "Initializing..."
	}

	// Render based on current screen
	switch m.currentScreen {
	case ScreenMain:
		return m.renderMainScreen()
	case ScreenMenu:
		return m.renderMenuScreen()
	case ScreenSearch:
		return m.renderSearchScreen()
	case ScreenKeybindings:
		return m.renderKeybindingsScreen()
	case ScreenThemeSelector:
		return m.renderThemeSelectorScreen()
	default:
		return "Unknown screen"
	}
}

// renderMainScreen renders the main graph view
func (m Model) renderMainScreen() string {
	graphView := m.renderGraph()
	statusLine := m.renderStatusLine()

	return graphView + statusLine
}

func (m Model) renderMenuScreen() string {
	menu := m.styles.Menu.Render(
		"MENU\n\n" +
			"1. Open File\n" +
			"2. Change Theme\n" +
			"3. Export\n" +
			"4. Keybindings\n" +
			"5. Quit\n\n" +
			"Press ESC to return",
	)

	// Center the menu
	return lipgloss.Place(m.termWidth, m.termHeight, lipgloss.Center, lipgloss.Center, menu)
}

func (m Model) renderSearchScreen() string {
	// Show graph in background with search overlay
	graphView := m.renderGraph()

	searchBox := m.styles.Menu.Render(
		"Search:\n\n" +
			m.searchInput.View() + "\n\n" +
			"Press ENTER to search, ESC to cancel",
	)

	// Place search box at top center
	overlay := lipgloss.Place(m.termWidth, 7, lipgloss.Center, lipgloss.Top, searchBox)

	return graphView[:len(graphView)-m.termWidth] + overlay + graphView[len(graphView)-m.termWidth:]
}

func (m Model) renderKeybindingsScreen() string {
	keybindings := m.styles.Menu.Render(
		"KEYBINDINGS\n\n" +
			"Navigation:\n" +
			"  ←↓↑→ / hjkl      Move to node in direction\n" +
			"  Shift+↑↓←→/HJKL  Scroll view\n" +
			"  Tab / Shift+Tab  Next / Previous node\n" +
			"  c                Center view\n\n" +
			"Actions:\n" +
			"  /                Search\n" +
			"  Space / ESC      Menu\n" +
			"  ?                This help\n" +
			"  q / Ctrl+C       Quit\n\n" +
			"Press ESC to return",
	)

	return lipgloss.Place(m.termWidth, m.termHeight, lipgloss.Center, lipgloss.Center, keybindings)
}

func (m Model) renderThemeSelectorScreen() string {
	themeList := "THEMES\n\n"
	for _, name := range theme.List() {
		if name == m.theme.Name {
			themeList += "► " + string(name) + "\n"
		} else {
			themeList += "  " + string(name) + "\n"
		}
	}
	themeList += "\nPress ESC to return"

	themeBox := m.styles.Menu.Render(themeList)

	return lipgloss.Place(m.termWidth, m.termHeight, lipgloss.Center, lipgloss.Center, themeBox)
}
