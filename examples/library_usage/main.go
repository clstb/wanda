// Package main demonstrates how to use wanda as a library in your own application.
package main

import (
	"fmt"
	"os"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/lipgloss"
	"github.com/clstb/wanda/pkg/graph"
	"github.com/clstb/wanda/pkg/layout"
	"github.com/clstb/wanda/pkg/parser"
	"github.com/clstb/wanda/pkg/tui"
	"github.com/clstb/wanda/pkg/tui/theme"
)

func main() {
	// Example 1: Simple usage with default settings
	fmt.Println("Example 1: Simple usage (loading from file)")
	exampleSimple()

	// Example 2: Programmatic graph creation
	fmt.Println("\nExample 2: Programmatic graph creation")
	exampleProgrammatic()

	// Example 3: Custom keybindings
	fmt.Println("\nExample 3: Custom keybindings")
	exampleCustomKeybindings()

	// Example 4: Custom styles
	fmt.Println("\nExample 4: Custom styles")
	exampleCustomStyles()
}

// exampleSimple demonstrates the simplest way to use wanda as a library.
func exampleSimple() {
	// Load a graph from file
	g, err := parser.LoadFromFile("../small_tree.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading graph: %v\n", err)
		return
	}

	// Compute layout
	if err := layout.Layout(g); err != nil {
		fmt.Fprintf(os.Stderr, "Error computing layout: %v\n", err)
		return
	}

	// Run the TUI with default settings
	if err := tui.Run(g); err != nil {
		fmt.Fprintf(os.Stderr, "Error running TUI: %v\n", err)
		return
	}
}

// exampleProgrammatic demonstrates creating a graph programmatically without loading from a file.
func exampleProgrammatic() {
	// Create nodes
	nodes := []graph.Node{
		{ID: "1", Value: "Root"},
		{ID: "2", Value: "Child A"},
		{ID: "3", Value: "Child B"},
		{ID: "4", Value: "Grandchild A1"},
		{ID: "5", Value: "Grandchild A2"},
		{ID: "6", Value: "Grandchild B1"},
	}

	// Create edges to form a tree structure
	edges := []graph.Edge{
		{ID: "e1", Source: "1", Target: "2"},
		{ID: "e2", Source: "1", Target: "3"},
		{ID: "e3", Source: "2", Target: "4"},
		{ID: "e4", Source: "2", Target: "5"},
		{ID: "e5", Source: "3", Target: "6"},
	}

	// Create the graph
	g := graph.NewGraph(nodes, edges)

	// Compute layout
	if err := layout.Layout(g); err != nil {
		fmt.Fprintf(os.Stderr, "Error computing layout: %v\n", err)
		return
	}

	// Run the TUI
	if err := tui.Run(g); err != nil {
		fmt.Fprintf(os.Stderr, "Error running TUI: %v\n", err)
		return
	}
}

// exampleCustomKeybindings demonstrates how to customize keybindings.
func exampleCustomKeybindings() {
	// Load graph
	g, err := parser.LoadFromFile("../small_tree.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading graph: %v\n", err)
		return
	}

	// Compute layout
	if err := layout.Layout(g); err != nil {
		fmt.Fprintf(os.Stderr, "Error computing layout: %v\n", err)
		return
	}

	// Create custom keybindings (using WASD instead of HJKL)
	customKeys := tui.DefaultKeyMap()
	customKeys.Up = key.NewBinding(
		key.WithKeys("w", "up"),
		key.WithHelp("w/↑", "move up"),
	)
	customKeys.Down = key.NewBinding(
		key.WithKeys("s", "down"),
		key.WithHelp("s/↓", "move down"),
	)
	customKeys.Left = key.NewBinding(
		key.WithKeys("a", "left"),
		key.WithHelp("a/←", "move left"),
	)
	customKeys.Right = key.NewBinding(
		key.WithKeys("d", "right"),
		key.WithHelp("d/→", "move right"),
	)

	// Run with custom keybindings
	if err := tui.Run(g, tui.WithKeyMap(customKeys)); err != nil {
		fmt.Fprintf(os.Stderr, "Error running TUI: %v\n", err)
		return
	}
}

// exampleCustomStyles demonstrates how to customize the visual appearance.
func exampleCustomStyles() {
	// Load graph
	g, err := parser.LoadFromFile("../small_tree.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading graph: %v\n", err)
		return
	}

	// Compute layout
	if err := layout.Layout(g); err != nil {
		fmt.Fprintf(os.Stderr, "Error computing layout: %v\n", err)
		return
	}

	// Create custom styles using lipgloss
	customStyles := &theme.Styles{
		Node: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#00FFFF")).
			BorderForeground(lipgloss.Color("#00FFFF")).
			BorderStyle(lipgloss.DoubleBorder()).
			Padding(0, 2).
			Align(lipgloss.Center),

		NodeFocused: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF00FF")).
			BorderForeground(lipgloss.Color("#FF00FF")).
			BorderStyle(lipgloss.DoubleBorder()).
			Padding(0, 2).
			Bold(true).
			Align(lipgloss.Center),

		Edge: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#444444")),

		EdgeHighlight: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF00FF")).
			Bold(true),

		Background: lipgloss.NewStyle().
			Background(lipgloss.Color("#000000")).
			Foreground(lipgloss.Color("#FFFFFF")),

		Text: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFFFF")),

		Selection: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FF00FF")).
			Background(lipgloss.Color("#222222")).
			Bold(true),

		Highlight: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#FFFF00")).
			Background(lipgloss.Color("#222222")),

		Menu: lipgloss.NewStyle().
			BorderStyle(lipgloss.ThickBorder()).
			BorderForeground(lipgloss.Color("#00FFFF")).
			Padding(1, 3).
			Background(lipgloss.Color("#000000")),

		StatusLine: lipgloss.NewStyle().
			Foreground(lipgloss.Color("#AAAAAA")).
			Background(lipgloss.Color("#222222")),
	}

	// Run with custom styles
	if err := tui.Run(g, tui.WithStyles(customStyles)); err != nil {
		fmt.Fprintf(os.Stderr, "Error running TUI: %v\n", err)
		return
	}
}
