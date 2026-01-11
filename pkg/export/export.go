// Package export provides functionality for exporting graph data to various formats.
// Supports JSON and YAML export with automatic format detection and data preservation.
package export

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/clstb/wanda/pkg/graph"
)

// Format represents the export format
type Format string

const (
	FormatJSON Format = "json"
	FormatYAML Format = "yaml"
)

// ExportToFile exports a graph to a file in the specified format.
// It creates the output directory if it doesn't exist and handles UTF-8 encoding.
//
// Parameters:
//   - g: The graph to export (must not be nil)
//   - outputPath: Path where the file should be written
//   - format: Output format (FormatJSON or FormatYAML)
//
// Returns an error if the graph is nil, the format is unsupported,
// or if file operations fail.
func ExportToFile(g *graph.Graph, outputPath string, format Format) error {
	if g == nil {
		return fmt.Errorf("graph is nil")
	}

	// Create directory if it doesn't exist
	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	var data []byte
	var err error

	switch format {
	case FormatJSON:
		data, err = ExportJSON(g)
	case FormatYAML:
		data, err = ExportYAML(g)
	default:
		return fmt.Errorf("unsupported format: %s (supported formats: json, yaml)", format)
	}

	if err != nil {
		return fmt.Errorf("failed to export: %w", err)
	}

	if err := os.WriteFile(outputPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}

	return nil
}

// ExportJSON exports a graph to JSON format with pretty-printing.
// The output is indented with 2 spaces for readability.
//
// Returns the JSON bytes or an error if marshaling fails.
func ExportJSON(g *graph.Graph) ([]byte, error) {
	if g == nil {
		return nil, fmt.Errorf("graph is nil")
	}

	data, err := json.MarshalIndent(g, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to marshal JSON: %w", err)
	}

	return data, nil
}

// ExportYAML exports a graph to YAML format.
// The output follows standard YAML conventions with proper indentation.
//
// Returns the YAML bytes or an error if marshaling fails.
func ExportYAML(g *graph.Graph) ([]byte, error) {
	if g == nil {
		return nil, fmt.Errorf("graph is nil")
	}

	data, err := yaml.Marshal(g)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal YAML: %w", err)
	}

	return data, nil
}

// DetectFormat detects the export format from the file extension.
// Supports .json, .yaml, and .yml extensions (case-insensitive).
//
// Returns FormatJSON, FormatYAML, or an error for unsupported extensions.
func DetectFormat(filename string) (Format, error) {
	ext := strings.ToLower(filepath.Ext(filename))

	switch ext {
	case ".json":
		return FormatJSON, nil
	case ".yaml", ".yml":
		return FormatYAML, nil
	default:
		return "", fmt.Errorf("unsupported file extension: %s (supported: .json, .yaml, .yml)", ext)
	}
}

// FormatFromString converts a string to a Format type.
// Accepts "json", "yaml", or "yml" (case-insensitive).
//
// Returns the corresponding Format or an error for unsupported formats.
func FormatFromString(s string) (Format, error) {
	switch strings.ToLower(s) {
	case "json":
		return FormatJSON, nil
	case "yaml", "yml":
		return FormatYAML, nil
	default:
		return "", fmt.Errorf("unsupported format: %s (supported: json, yaml)", s)
	}
}
