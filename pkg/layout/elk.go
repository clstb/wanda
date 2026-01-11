// Package layout provides graph layout algorithms using ELK (Eclipse Layout Kernel).
// This package wraps the elkjs JavaScript library to provide the same layout
// algorithm that Cosmo uses.
package layout

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"runtime"

	"github.com/clstb/wanda/pkg/graph"
)

// Direction represents the layout direction for the graph
type Direction string

const (
	// DirectionDown lays out the graph from top to bottom (default)
	DirectionDown Direction = "DOWN"
	// DirectionUp lays out the graph from bottom to top
	DirectionUp Direction = "UP"
	// DirectionRight lays out the graph from left to right
	DirectionRight Direction = "RIGHT"
	// DirectionLeft lays out the graph from right to left
	DirectionLeft Direction = "LEFT"
)

// LayoutOptions configures the graph layout algorithm
type LayoutOptions struct {
	// Direction specifies the layout direction (DOWN, UP, RIGHT, LEFT)
	Direction Direction
	// NodeSpacing is the spacing between nodes (default: 6)
	NodeSpacing int
}

// DefaultLayoutOptions returns the default layout options
func DefaultLayoutOptions() LayoutOptions {
	return LayoutOptions{
		Direction:   DirectionDown,
		NodeSpacing: 6,
	}
}

// ELKNode represents a node in the ELK graph format
type ELKNode struct {
	ID     string  `json:"id"`
	Width  int     `json:"width"`
	Height int     `json:"height"`
	X      float64 `json:"x,omitempty"`
	Y      float64 `json:"y,omitempty"`
}

// ELKEdge represents an edge in the ELK graph format
type ELKEdge struct {
	ID       string           `json:"id"`
	Sources  []string         `json:"sources"`
	Targets  []string         `json:"targets"`
	Sections []ELKEdgeSection `json:"sections,omitempty"`
}

// ELKEdgeSection represents a section of an edge path
type ELKEdgeSection struct {
	StartPoint ELKCoordinate   `json:"startPoint"`
	EndPoint   ELKCoordinate   `json:"endPoint"`
	BendPoints []ELKCoordinate `json:"bendPoints,omitempty"`
}

// ELKCoordinate represents a coordinate with float values (as returned by ELK)
type ELKCoordinate struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

// ELKGraph represents the ELK graph format
type ELKGraph struct {
	ID            string                 `json:"id"`
	LayoutOptions map[string]interface{} `json:"layoutOptions"`
	Children      []ELKNode              `json:"children"`
	Edges         []ELKEdge              `json:"edges"`
}

// Layout computes the layout for a graph using ELK's mrtree algorithm.
// This matches exactly what Cosmo does, using default DOWN direction.
func Layout(g *graph.Graph) error {
	return LayoutWithOptions(g, DefaultLayoutOptions())
}

// LayoutWithOptions computes the layout for a graph using ELK's mrtree algorithm
// with custom layout options.
func LayoutWithOptions(g *graph.Graph, opts LayoutOptions) error {
	// Set defaults for zero values
	if opts.Direction == "" {
		opts.Direction = DirectionDown
	}
	if opts.NodeSpacing == 0 {
		opts.NodeSpacing = 15 // Balanced spacing for clean visualization
	}

	// Prepare the ELK graph structure
	elkGraph := ELKGraph{
		ID: "root",
		LayoutOptions: map[string]interface{}{
			"elk.algorithm":        "mrtree",
			"elk.direction":        string(opts.Direction),
			"elk.spacing.nodeNode": opts.NodeSpacing,
		},
		Children: make([]ELKNode, 0, len(g.Nodes)),
		Edges:    make([]ELKEdge, 0, len(g.Edges)),
	}

	// Add nodes
	for _, node := range g.Nodes {
		elkGraph.Children = append(elkGraph.Children, ELKNode{
			ID:     node.ID,
			Width:  16, // DefaultNodeWidth from Cosmo
			Height: 6,  // nodeHeight from Cosmo
		})
	}

	// Add edges
	for _, edge := range g.Edges {
		elkGraph.Edges = append(elkGraph.Edges, ELKEdge{
			ID:      fmt.Sprintf("%s-%s", edge.Source, edge.Target),
			Sources: []string{edge.Source},
			Targets: []string{edge.Target},
		})
	}

	// Call the layout function
	result, err := layoutViaEmbedded(&elkGraph)
	if err != nil {
		return fmt.Errorf("failed to compute ELK layout: %w", err)
	}

	// Apply the computed positions to nodes
	for i := range g.Nodes {
		for _, elkNode := range result.Children {
			if elkNode.ID == g.Nodes[i].ID {
				g.Nodes[i].Position = &graph.Coordinate{
					X: int(elkNode.X),
					Y: int(elkNode.Y),
				}
				break
			}
		}
	}

	// Note: We don't use ELK's edge paths - we use simple orthogonal routing like Cosmo
	// This is simpler and works better for terminal rendering

	return nil
}

// layoutViaEmbedded executes the embedded elk-layout.mjs script using Node.js
func layoutViaEmbedded(graph *ELKGraph) (*ELKGraph, error) {
	// Marshal graph to JSON
	graphJSON, err := json.Marshal(graph)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal graph: %w", err)
	}

	// Get the binary name based on platform
	var binaryName string
	switch runtime.GOOS {
	case "darwin":
		if runtime.GOARCH == "arm64" {
			binaryName = "elk-layout-darwin-arm64"
		} else {
			binaryName = "elk-layout-darwin-amd64"
		}
	case "linux":
		if runtime.GOARCH == "arm64" {
			binaryName = "elk-layout-linux-arm64"
		} else {
			binaryName = "elk-layout-linux-amd64"
		}
	case "windows":
		binaryName = "elk-layout-windows-amd64.exe"
	default:
		return nil, fmt.Errorf("unsupported platform: %s/%s", runtime.GOOS, runtime.GOARCH)
	}

	// Create a temporary file for the binary
	tmpFile, err := os.CreateTemp("", binaryName+"-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp file: %w", err)
	}
	defer func() {
		_ = os.Remove(tmpFile.Name())
	}()

	// Write the binary data to the temp file
	if _, err := tmpFile.Write(embeddedBinary); err != nil {
		_ = tmpFile.Close()
		return nil, fmt.Errorf("failed to write binary: %w", err)
	}

	// Make it executable
	if err := tmpFile.Chmod(0755); err != nil {
		_ = tmpFile.Close()
		return nil, fmt.Errorf("failed to make binary executable: %w", err)
	}
	_ = tmpFile.Close()

	// Execute the binary with the graph as stdin
	cmd := exec.Command(tmpFile.Name())
	cmd.Stdin = bytes.NewReader(graphJSON)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("failed to execute layout: %w, stderr: %s", err, stderr.String())
	}

	// Parse the result
	var result ELKGraph
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		return nil, fmt.Errorf("failed to parse layout result: %w, output: %s", err, stdout.String())
	}

	return &result, nil
}
