package export

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"gopkg.in/yaml.v3"

	"github.com/clstb/wanda/pkg/graph"
)

func TestExportJSON(t *testing.T) {
	g := &graph.Graph{
		Nodes: []graph.Node{
			{ID: "n1", Value: "Node 1"},
			{ID: "n2", Value: "Node 2"},
		},
		Edges: []graph.Edge{
			{ID: "e1", Source: "n1", Target: "n2"},
		},
	}

	data, err := ExportJSON(g)
	if err != nil {
		t.Fatalf("ExportJSON failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("Expected non-empty JSON data")
	}

	// Verify it's valid JSON
	var result graph.Graph
	if err := json.Unmarshal(data, &result); err != nil {
		t.Errorf("Failed to parse exported JSON: %v", err)
	}

	// Verify data integrity
	if len(result.Nodes) != 2 {
		t.Errorf("Expected 2 nodes, got %d", len(result.Nodes))
	}
	if len(result.Edges) != 1 {
		t.Errorf("Expected 1 edge, got %d", len(result.Edges))
	}
}

func TestExportJSON_NilGraph(t *testing.T) {
	_, err := ExportJSON(nil)
	if err == nil {
		t.Error("Expected error for nil graph")
	}
}

func TestExportYAML(t *testing.T) {
	g := &graph.Graph{
		Nodes: []graph.Node{
			{ID: "n1", Value: "Node 1"},
			{ID: "n2", Value: "Node 2"},
		},
		Edges: []graph.Edge{
			{ID: "e1", Source: "n1", Target: "n2"},
		},
	}

	data, err := ExportYAML(g)
	if err != nil {
		t.Fatalf("ExportYAML failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("Expected non-empty YAML data")
	}

	// Verify it's valid YAML
	var result graph.Graph
	if err := yaml.Unmarshal(data, &result); err != nil {
		t.Errorf("Failed to parse exported YAML: %v", err)
	}

	// Verify data integrity
	if len(result.Nodes) != 2 {
		t.Errorf("Expected 2 nodes, got %d", len(result.Nodes))
	}
	if len(result.Edges) != 1 {
		t.Errorf("Expected 1 edge, got %d", len(result.Edges))
	}
}

func TestExportYAML_NilGraph(t *testing.T) {
	_, err := ExportYAML(nil)
	if err == nil {
		t.Error("Expected error for nil graph")
	}
}

func TestExportToFile_JSON(t *testing.T) {
	g := &graph.Graph{
		Nodes: []graph.Node{
			{ID: "n1", Value: "Node 1"},
		},
		Edges: []graph.Edge{},
	}

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "test.json")

	err := ExportToFile(g, outputPath, FormatJSON)
	if err != nil {
		t.Fatalf("ExportToFile failed: %v", err)
	}

	// Verify file was created
	if _, statErr := os.Stat(outputPath); os.IsNotExist(statErr) {
		t.Error("Output file was not created")
	}

	// Verify file contents
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	var result graph.Graph
	if err := json.Unmarshal(data, &result); err != nil {
		t.Errorf("Failed to parse exported file: %v", err)
	}

	if len(result.Nodes) != 1 {
		t.Errorf("Expected 1 node, got %d", len(result.Nodes))
	}
}

func TestExportToFile_YAML(t *testing.T) {
	g := &graph.Graph{
		Nodes: []graph.Node{
			{ID: "n1", Value: "Node 1"},
		},
		Edges: []graph.Edge{},
	}

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "test.yaml")

	err := ExportToFile(g, outputPath, FormatYAML)
	if err != nil {
		t.Fatalf("ExportToFile failed: %v", err)
	}

	// Verify file was created
	if _, statErr := os.Stat(outputPath); os.IsNotExist(statErr) {
		t.Error("Output file was not created")
	}

	// Verify file contents
	data, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	var result graph.Graph
	if err := yaml.Unmarshal(data, &result); err != nil {
		t.Errorf("Failed to parse exported file: %v", err)
	}

	if len(result.Nodes) != 1 {
		t.Errorf("Expected 1 node, got %d", len(result.Nodes))
	}
}

func TestExportToFile_CreatesDirectory(t *testing.T) {
	g := &graph.Graph{
		Nodes: []graph.Node{},
		Edges: []graph.Edge{},
	}

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "subdir", "test.json")

	err := ExportToFile(g, outputPath, FormatJSON)
	if err != nil {
		t.Fatalf("ExportToFile failed: %v", err)
	}

	// Verify directory was created
	if _, err := os.Stat(filepath.Dir(outputPath)); os.IsNotExist(err) {
		t.Error("Output directory was not created")
	}

	// Verify file was created
	if _, err := os.Stat(outputPath); os.IsNotExist(err) {
		t.Error("Output file was not created")
	}
}

func TestExportToFile_NilGraph(t *testing.T) {
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "test.json")

	err := ExportToFile(nil, outputPath, FormatJSON)
	if err == nil {
		t.Error("Expected error for nil graph")
	}
}

func TestExportToFile_UnsupportedFormat(t *testing.T) {
	g := &graph.Graph{
		Nodes: []graph.Node{},
		Edges: []graph.Edge{},
	}

	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "test.txt")

	err := ExportToFile(g, outputPath, Format("txt"))
	if err == nil {
		t.Error("Expected error for unsupported format")
	}
}

func TestDetectFormat(t *testing.T) {
	tests := []struct {
		filename string
		expected Format
		wantErr  bool
	}{
		{"test.json", FormatJSON, false},
		{"test.yaml", FormatYAML, false},
		{"test.yml", FormatYAML, false},
		{"TEST.JSON", FormatJSON, false},
		{"TEST.YAML", FormatYAML, false},
		{"test.txt", "", true},
		{"test", "", true},
		{"test.xml", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			format, err := DetectFormat(tt.filename)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error for %s, got nil", tt.filename)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for %s: %v", tt.filename, err)
				}
				if format != tt.expected {
					t.Errorf("Expected format %s for %s, got %s", tt.expected, tt.filename, format)
				}
			}
		})
	}
}

func TestFormatFromString(t *testing.T) {
	tests := []struct {
		input    string
		expected Format
		wantErr  bool
	}{
		{"json", FormatJSON, false},
		{"JSON", FormatJSON, false},
		{"yaml", FormatYAML, false},
		{"YAML", FormatYAML, false},
		{"yml", FormatYAML, false},
		{"YML", FormatYAML, false},
		{"xml", "", true},
		{"", "", true},
		{"txt", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			format, err := FormatFromString(tt.input)

			if tt.wantErr {
				if err == nil {
					t.Errorf("Expected error for %s, got nil", tt.input)
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error for %s: %v", tt.input, err)
				}
				if format != tt.expected {
					t.Errorf("Expected format %s for %s, got %s", tt.expected, tt.input, format)
				}
			}
		})
	}
}

func TestDataPreservation_RoundTrip(t *testing.T) {
	original := &graph.Graph{
		Nodes: []graph.Node{
			{ID: "n1", Value: "Hello 世界"},
			{ID: "n2", Value: "Emoji 🚀"},
			{ID: "n3", Value: "Special <>&\"'"},
		},
		Edges: []graph.Edge{
			{ID: "e1", Source: "n1", Target: "n2"},
			{ID: "e2", Source: "n2", Target: "n3"},
		},
	}

	// Test JSON round-trip
	jsonData, err := ExportJSON(original)
	if err != nil {
		t.Fatalf("ExportJSON failed: %v", err)
	}

	var jsonResult graph.Graph
	if unmarshalErr := json.Unmarshal(jsonData, &jsonResult); unmarshalErr != nil {
		t.Fatalf("Failed to unmarshal JSON: %v", unmarshalErr)
	}

	if jsonResult.Nodes[0].Value != "Hello 世界" {
		t.Errorf("JSON: UTF-8 not preserved in node 0")
	}
	if jsonResult.Nodes[1].Value != "Emoji 🚀" {
		t.Errorf("JSON: Emoji not preserved in node 1")
	}
	if jsonResult.Nodes[2].Value != "Special <>&\"'" {
		t.Errorf("JSON: Special characters not preserved in node 2")
	}

	// Test YAML round-trip
	yamlData, err := ExportYAML(original)
	if err != nil {
		t.Fatalf("ExportYAML failed: %v", err)
	}

	var yamlResult graph.Graph
	if err := yaml.Unmarshal(yamlData, &yamlResult); err != nil {
		t.Fatalf("Failed to unmarshal YAML: %v", err)
	}

	if yamlResult.Nodes[0].Value != "Hello 世界" {
		t.Errorf("YAML: UTF-8 not preserved in node 0")
	}
	if yamlResult.Nodes[1].Value != "Emoji 🚀" {
		t.Errorf("YAML: Emoji not preserved in node 1")
	}
	if yamlResult.Nodes[2].Value != "Special <>&\"'" {
		t.Errorf("YAML: Special characters not preserved in node 2")
	}
}
