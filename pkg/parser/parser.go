// Package parser provides functionality for parsing graph files from JSON and YAML.
// Based on Graph.loadFromFile from turutupa/cosmo:
// https://github.com/turutupa/cosmo/blob/main/src/graph.ts
// Package parser provides functionality for loading and parsing graph data from files.
// Supports JSON and YAML formats with automatic format detection based on file extension.
// All parsed graphs are validated to ensure data integrity (unique IDs, valid references).
package parser

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/clstb/wanda/pkg/graph"
)

// LoadFromFile loads a graph from a JSON or YAML file.
// Returns an error if the file cannot be read, parsed, or has invalid structure.
func LoadFromFile(filePath string) (*graph.Graph, error) {
	// Detect format based on extension
	ext := strings.ToLower(filepath.Ext(filePath))
	if ext != ".json" && ext != ".yaml" && ext != ".yml" {
		return nil, fmt.Errorf("unsupported file extension: %s (supported: .json, .yaml, .yml)", ext)
	}

	// Read file
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("cannot read file: %s (%w)", filePath, err)
	}

	var g graph.Graph

	// Parse based on format
	if ext == ".json" {
		if err := json.Unmarshal(data, &g); err != nil {
			return nil, fmt.Errorf("failed to parse JSON graph file: %w", err)
		}
	} else {
		if err := yaml.Unmarshal(data, &g); err != nil {
			return nil, fmt.Errorf("failed to parse YAML graph file: %w", err)
		}
	}

	// Validate structure
	if err := g.Validate(); err != nil {
		return nil, fmt.Errorf("invalid graph structure: %w", err)
	}

	return &g, nil
}

// ParseJSON parses a graph from JSON bytes.
func ParseJSON(data []byte) (*graph.Graph, error) {
	var g graph.Graph
	if err := json.Unmarshal(data, &g); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	if err := g.Validate(); err != nil {
		return nil, fmt.Errorf("invalid graph structure: %w", err)
	}

	return &g, nil
}

// ParseYAML parses a graph from YAML bytes.
func ParseYAML(data []byte) (*graph.Graph, error) {
	var g graph.Graph
	if err := yaml.Unmarshal(data, &g); err != nil {
		return nil, fmt.Errorf("failed to parse YAML: %w", err)
	}

	if err := g.Validate(); err != nil {
		return nil, fmt.Errorf("invalid graph structure: %w", err)
	}

	return &g, nil
}
