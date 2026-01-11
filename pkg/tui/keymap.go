package tui

import "github.com/charmbracelet/bubbles/key"

// KeyMap defines the keybindings for the graph visualizer.
// All bindings are configurable to allow users to customize navigation and actions.
type KeyMap struct {
	// Navigation
	Up    key.Binding
	Down  key.Binding
	Left  key.Binding
	Right key.Binding

	// Fast navigation (with Shift modifier)
	FastUp    key.Binding
	FastDown  key.Binding
	FastLeft  key.Binding
	FastRight key.Binding

	// View controls
	Center key.Binding

	// Node selection
	NextNode key.Binding
	PrevNode key.Binding

	// Actions
	Search key.Binding
	Menu   key.Binding
	Help   key.Binding
	Quit   key.Binding

	// Internal keys (for menus, search, etc.)
	Enter  key.Binding
	Escape key.Binding
}

// DefaultKeyMap returns the default keybindings.
// These match the original vim-style navigation.
func DefaultKeyMap() KeyMap {
	return KeyMap{
		// Navigation - vim keys and arrows
		Up: key.NewBinding(
			key.WithKeys("up", "k"),
			key.WithHelp("↑/k", "move up"),
		),
		Down: key.NewBinding(
			key.WithKeys("down", "j"),
			key.WithHelp("↓/j", "move down"),
		),
		Left: key.NewBinding(
			key.WithKeys("left", "h"),
			key.WithHelp("←/h", "move left"),
		),
		Right: key.NewBinding(
			key.WithKeys("right", "l"),
			key.WithHelp("→/l", "move right"),
		),

		// Fast navigation (whole view scrolling)
		FastUp: key.NewBinding(
			key.WithKeys("shift+up", "K"),
			key.WithHelp("shift+↑/K", "scroll view up"),
		),
		FastDown: key.NewBinding(
			key.WithKeys("shift+down", "J"),
			key.WithHelp("shift+↓/J", "scroll view down"),
		),
		FastLeft: key.NewBinding(
			key.WithKeys("shift+left", "H"),
			key.WithHelp("shift+←/H", "scroll view left"),
		),
		FastRight: key.NewBinding(
			key.WithKeys("shift+right", "L"),
			key.WithHelp("shift+→/L", "scroll view right"),
		),

		// View controls
		Center: key.NewBinding(
			key.WithKeys("c"),
			key.WithHelp("c", "center view"),
		),

		// Node selection
		NextNode: key.NewBinding(
			key.WithKeys("tab"),
			key.WithHelp("tab", "next node"),
		),
		PrevNode: key.NewBinding(
			key.WithKeys("shift+tab"),
			key.WithHelp("shift+tab", "previous node"),
		),

		// Actions
		Search: key.NewBinding(
			key.WithKeys("/"),
			key.WithHelp("/", "search"),
		),
		Menu: key.NewBinding(
			key.WithKeys(" "),
			key.WithHelp("space", "menu"),
		),
		Help: key.NewBinding(
			key.WithKeys("?"),
			key.WithHelp("?", "help"),
		),
		Quit: key.NewBinding(
			key.WithKeys("q", "ctrl+c"),
			key.WithHelp("q", "quit"),
		),

		// Internal
		Enter: key.NewBinding(
			key.WithKeys("enter"),
			key.WithHelp("enter", "select"),
		),
		Escape: key.NewBinding(
			key.WithKeys("esc"),
			key.WithHelp("esc", "back"),
		),
	}
}

// ShortHelp returns a slice of key bindings to be displayed in the short help view.
func (k KeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Help, k.Menu, k.Search, k.Quit}
}

// FullHelp returns an extended group of help key bindings to be displayed in the full help view.
func (k KeyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Left, k.Right},
		{k.FastUp, k.FastDown, k.FastLeft, k.FastRight},
		{k.NextNode, k.PrevNode, k.Center},
		{k.Search, k.Menu, k.Help, k.Quit},
	}
}
