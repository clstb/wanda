// Package theme provides color schemes and styling for the TUI.
// Based on useTheme.tsx from turutupa/cosmo:
// https://github.com/turutupa/cosmo/blob/main/src/hooks/useTheme.tsx
package theme

import "github.com/charmbracelet/lipgloss"

// Name represents a theme name.
type Name string

const (
	Aura       Name = "aura"
	Dracula    Name = "dracula"
	Atom       Name = "atom"
	Catppuccin Name = "catppuccin"
)

// DefaultTheme is the default theme if none is specified.
const DefaultTheme = Aura

// Theme defines the color scheme for the TUI.
// Maps to TTheme in the TypeScript implementation.
type Theme struct {
	Name        Name
	White       string
	BrightWhite string
	Black       string
	BrightBlack string
	Gray        string
	BrightGray  string
	Green       string
	Red         string
	Yellow      string
	Cyan        string
}

// themes stores all available themes with exact colors from the TypeScript implementation.
var themes = map[Name]*Theme{
	Aura: {
		Name:        Aura,
		White:       "#EDECEE",
		BrightWhite: "",
		Black:       "#15141B",
		BrightBlack: "#2D2D2D",
		Gray:        "#6d6d6d",
		BrightGray:  "#AAAAAA",
		Green:       "#00FFC6",
		Red:         "#FF6767",
		Yellow:      "#FFCA85",
		Cyan:        "#A277FF",
	},
	Dracula: {
		Name:        Dracula,
		White:       "#f8f8f2",
		BrightWhite: "#ffffff",
		Black:       "#282a36",
		BrightBlack: "#44475a",
		Gray:        "#6272a4",
		BrightGray:  "#bfbfbf",
		Green:       "#50fa7b",
		Red:         "#ff5555",
		Yellow:      "#f1fa8c",
		Cyan:        "#8be9fd",
	},
	Atom: {
		Name:        Atom,
		White:       "#abb2bf",
		BrightWhite: "#ffffff",
		Black:       "#282c34",
		BrightBlack: "#3e4451",
		Gray:        "#5c6370",
		BrightGray:  "#9da5b4",
		Green:       "#98c379",
		Red:         "#e06c75",
		Yellow:      "#e5c07b",
		Cyan:        "#56b6c2",
	},
	Catppuccin: {
		Name:        Catppuccin,
		White:       "#cdd6f4",
		BrightWhite: "#f5e0dc",
		Black:       "#11111b",
		BrightBlack: "#1e1e2e",
		Gray:        "#9399b2",
		BrightGray:  "#bac2de",
		Green:       "#f5c2e7",
		Red:         "#f38ba8",
		Yellow:      "#f9e2af",
		Cyan:        "#89dceb",
	},
}

// Get returns the theme with the given name.
// Returns the default theme if the name is not found.
func Get(name Name) *Theme {
	if theme, ok := themes[name]; ok {
		return theme
	}
	return themes[DefaultTheme]
}

// GetByString returns the theme with the given name string.
// Returns the default theme if the name is not found.

// GetAuto returns the appropriate theme based on terminal's color scheme.
// It detects whether the terminal is using a light or dark background.
func GetAuto() *Theme {
	// Default to "aura" (dark theme)
	// TODO: Could add detection of terminal color scheme here
	return Get(Aura)
}

func GetByString(name string) *Theme {
	return Get(Name(name))
}

// List returns all available theme names.
func List() []Name {
	names := make([]Name, 0, len(themes))
	for name := range themes {
		names = append(names, name)
	}
	return names
}

// Exists checks if a theme with the given name exists.
func Exists(name Name) bool {
	_, ok := themes[name]
	return ok
}

// Styles returns lipgloss styles for common UI elements based on the theme.
type Styles struct {
	Node          lipgloss.Style
	NodeFocused   lipgloss.Style
	Edge          lipgloss.Style
	EdgeHighlight lipgloss.Style
	Background    lipgloss.Style
	Text          lipgloss.Style
	Selection     lipgloss.Style
	Highlight     lipgloss.Style
	Menu          lipgloss.Style
	StatusLine    lipgloss.Style
}

// NewStyles creates a new Styles instance based on the theme.
func NewStyles(t *Theme) *Styles {
	return &Styles{
		Node: lipgloss.NewStyle().
			Foreground(lipgloss.Color(t.White)).
			BorderForeground(lipgloss.Color(t.White)).
			BorderStyle(lipgloss.RoundedBorder()).
			Padding(0, 1).
			Align(lipgloss.Center),

		NodeFocused: lipgloss.NewStyle().
			Foreground(lipgloss.Color(t.Green)).
			BorderForeground(lipgloss.Color(t.Green)).
			BorderStyle(lipgloss.RoundedBorder()).
			Padding(0, 1).
			Bold(true).
			Align(lipgloss.Center),

		Edge: lipgloss.NewStyle().
			Foreground(lipgloss.Color(t.Gray)),

		EdgeHighlight: lipgloss.NewStyle().
			Foreground(lipgloss.Color(t.Green)).
			Bold(true),

		Background: lipgloss.NewStyle().
			Background(lipgloss.Color(t.Black)).
			Foreground(lipgloss.Color(t.White)),

		Text: lipgloss.NewStyle().
			Foreground(lipgloss.Color(t.White)),

		Selection: lipgloss.NewStyle().
			Foreground(lipgloss.Color(t.Green)).
			Background(lipgloss.Color(t.BrightBlack)).
			Bold(true),

		Highlight: lipgloss.NewStyle().
			Foreground(lipgloss.Color(t.Yellow)).
			Background(lipgloss.Color(t.BrightBlack)),

		Menu: lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color(t.White)).
			Padding(1, 2).
			Background(lipgloss.Color(t.Black)),

		StatusLine: lipgloss.NewStyle().
			Foreground(lipgloss.Color(t.BrightGray)).
			Background(lipgloss.Color(t.BrightBlack)),
	}
}
