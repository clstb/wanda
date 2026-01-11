package tui

import tea "github.com/charmbracelet/bubbletea"

// PanMsg represents a pan operation
type PanMsg struct {
	DX int
	DY int
}

// ZoomMsg represents a zoom operation
type ZoomMsg struct {
	Delta float64
}

// SearchMsg represents a search operation
type SearchMsg struct {
	Query string
}

// SelectNodeMsg represents node selection
type SelectNodeMsg struct {
	NodeID string
}

// ShowMenuMsg toggles the main menu
type ShowMenuMsg struct{}

// HideMenuMsg hides the current overlay
type HideMenuMsg struct{}

// ShowSearchMsg shows the search input
type ShowSearchMsg struct{}

// ShowKeybindingsMsg shows the keybindings help
type ShowKeybindingsMsg struct{}

// ThemeChangeMsg changes the theme
type ThemeChangeMsg struct {
	ThemeName string
}

// FitViewMsg centers and fits the graph in view
type FitViewMsg struct{}

// QuitMsg quits the application
type QuitMsg struct{}

// WindowSizeMsg handles terminal resize
type WindowSizeMsg tea.WindowSizeMsg
