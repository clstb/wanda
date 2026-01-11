package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/clstb/wanda/pkg/export"
	"github.com/clstb/wanda/pkg/layout"
	"github.com/clstb/wanda/pkg/parser"
	"github.com/clstb/wanda/pkg/tui"
)

var (
	file      string
	theme     string
	direction string
	output    string
	format    string
)

var rootCmd = &cobra.Command{
	Use:   "wanda",
	Short: "Wanda - Terminal Graph Visualizer",
	Long: `Wanda is a terminal-based graph visualizer for exploring graphs and trees.
It provides an interactive interface for navigating, searching, and visualizing
graph data structures from JSON or YAML files.`,
}

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number of Wanda",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Wanda v0.1.0")
		fmt.Println("Terminal Graph Visualizer")
		fmt.Println("https://github.com/clstb/wanda")
	},
}

var visualizeCmd = &cobra.Command{
	Use:   "visualize",
	Short: "Visualize a graph from a file",
	Long: `Visualize a graph from a JSON or YAML file in an interactive terminal interface.
	
Examples:
  wanda visualize --file graph.json
  wanda visualize --file graph.yaml --theme dracula
  wanda visualize --file graph.json --direction right
  wanda visualize --file graph.json --theme atom --direction left`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if file == "" {
			return fmt.Errorf("--file flag is required")
		}

		// Parse the graph file
		g, err := parser.LoadFromFile(file)
		if err != nil {
			return fmt.Errorf("failed to load graph: %w", err)
		}

		// Compute layout using ELK (do this ONCE, like Cosmo does)
		// This populates node positions and edge paths
		opts := layout.DefaultLayoutOptions()
		if direction != "" {
			// Parse direction flag (convert to uppercase for Direction constants)
			var dir layout.Direction
			switch direction {
			case "down":
				dir = layout.DirectionDown
			case "up":
				dir = layout.DirectionUp
			case "left":
				dir = layout.DirectionLeft
			case "right":
				dir = layout.DirectionRight
			default:
				return fmt.Errorf("invalid direction %q, must be one of: down, up, left, right", direction)
			}
			opts.Direction = dir
		}
		err = layout.LayoutWithOptions(g, opts)
		if err != nil {
			return fmt.Errorf("failed to compute layout: %w", err)
		}

		// Create the TUI model
		if theme == "" {
			theme = "aura"
		}
		m, err := tui.NewModel(
			tui.WithGraph(g),
			tui.WithTheme(theme),
			tui.WithLayoutOptions(opts),
		)
		if err != nil {
			return fmt.Errorf("error creating TUI model: %w", err)
		}

		// Start the bubbletea program
		p := tea.NewProgram(m, tea.WithAltScreen())
		if _, err := p.Run(); err != nil {
			return fmt.Errorf("error running program: %w", err)
		}

		return nil
	},
}

var exportCmd = &cobra.Command{
	Use:   "export",
	Short: "Export a graph to a file",
	Long: `Export a graph from one format to another.
Supports JSON and YAML formats.

Examples:
  wanda export --file graph.json --output graph.yaml
  wanda export --file graph.yaml --output graph.json --format json`,
	RunE: func(cmd *cobra.Command, args []string) error {
		if file == "" {
			return fmt.Errorf("--file flag is required")
		}
		if output == "" {
			return fmt.Errorf("--output flag is required")
		}

		// Parse the input graph file
		g, err := parser.LoadFromFile(file)
		if err != nil {
			return fmt.Errorf("failed to load graph: %w", err)
		}

		// Determine output format
		var outputFormat export.Format
		if format != "" {
			// Use explicit format if provided
			outputFormat, err = export.FormatFromString(format)
			if err != nil {
				return fmt.Errorf("invalid format: %w", err)
			}
		} else {
			// Auto-detect from output file extension
			outputFormat, err = export.DetectFormat(output)
			if err != nil {
				return fmt.Errorf("failed to detect output format: %w", err)
			}
		}

		// Export the graph
		if err := export.ExportToFile(g, output, outputFormat); err != nil {
			return fmt.Errorf("failed to export graph: %w", err)
		}

		fmt.Printf("Successfully exported graph to %s\n", output)
		return nil
	},
}

func init() {
	visualizeCmd.Flags().StringVarP(&file, "file", "f", "", "Path to graph file (JSON or YAML)")
	visualizeCmd.Flags().StringVarP(&theme, "theme", "t", "aura", "Color theme (aura, dracula, atom, catppuccin)")
	visualizeCmd.Flags().StringVarP(&direction, "direction", "d", "down", "Layout direction (down, up, left, right)")
	_ = visualizeCmd.MarkFlagRequired("file")

	exportCmd.Flags().StringVarP(&file, "file", "f", "", "Path to input graph file (JSON or YAML)")
	exportCmd.Flags().StringVarP(&output, "output", "o", "", "Path to output file")
	exportCmd.Flags().StringVar(&format, "format", "", "Output format (json, yaml) - auto-detected if not specified")
	_ = exportCmd.MarkFlagRequired("file")
	_ = exportCmd.MarkFlagRequired("output")

	rootCmd.AddCommand(visualizeCmd)
	rootCmd.AddCommand(exportCmd)
	rootCmd.AddCommand(versionCmd)
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
