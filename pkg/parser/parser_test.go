package parser

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestLoadFromFile_JSON(t *testing.T) {
	// Create a temporary JSON file
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.json")
	content := `{
		"nodes": [
			{"id": "n1", "value": "Node 1"},
			{"id": "n2", "value": "Node 2"}
		],
		"edges": [
			{"id": "e1", "source": "n1", "target": "n2"}
		]
	}`
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	// Load and verify
	g, err := LoadFromFile(tmpFile)
	if err != nil {
		t.Fatalf("LoadFromFile failed: %v", err)
	}

	if len(g.Nodes) != 2 {
		t.Errorf("Expected 2 nodes, got %d", len(g.Nodes))
	}
	if len(g.Edges) != 1 {
		t.Errorf("Expected 1 edge, got %d", len(g.Edges))
	}
}

func TestLoadFromFile_YAML(t *testing.T) {
	// Create a temporary YAML file
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.yaml")
	content := `nodes:
  - id: n1
    value: Node 1
  - id: n2
    value: Node 2
edges:
  - id: e1
    source: n1
    target: n2
`
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	// Load and verify
	g, err := LoadFromFile(tmpFile)
	if err != nil {
		t.Fatalf("LoadFromFile failed: %v", err)
	}

	if len(g.Nodes) != 2 {
		t.Errorf("Expected 2 nodes, got %d", len(g.Nodes))
	}
	if len(g.Edges) != 1 {
		t.Errorf("Expected 1 edge, got %d", len(g.Edges))
	}
}

func TestLoadFromFile_UnsupportedExtension(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(tmpFile, []byte("test"), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	_, err := LoadFromFile(tmpFile)
	if err == nil {
		t.Error("Expected error for unsupported extension, got nil")
	}
}

func TestLoadFromFile_NonexistentFile(t *testing.T) {
	_, err := LoadFromFile("/nonexistent/file.json")
	if err == nil {
		t.Error("Expected error for nonexistent file, got nil")
	}
}

func TestLoadFromFile_MalformedJSON(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "malformed.json")
	content := `{"nodes": [{"id": "n1", "value": "Node 1"` // Missing closing brackets
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	_, err := LoadFromFile(tmpFile)
	if err == nil {
		t.Error("Expected error for malformed JSON, got nil")
	}
}

func TestLoadFromFile_MalformedYAML(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "malformed.yaml")
	content := `nodes:
  - id: n1
    value: Node 1
  - id: n2
    value: # Missing value
edges:
`
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	_, err := LoadFromFile(tmpFile)
	if err == nil {
		t.Error("Expected error for missing required field, got nil")
	}
}

func TestLoadFromFile_InvalidStructure(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "invalid.json")
	content := `{
		"nodes": [
			{"id": "n1", "value": "Node 1"}
		],
		"edges": [
			{"id": "e1", "source": "n1", "target": "n_nonexistent"}
		]
	}`
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	_, err := LoadFromFile(tmpFile)
	if err == nil {
		t.Error("Expected error for invalid edge reference, got nil")
	}
}

func TestParseJSON_Valid(t *testing.T) {
	data := []byte(`{
		"nodes": [
			{"id": "n1", "value": "Node 1"},
			{"id": "n2", "value": "Node 2"}
		],
		"edges": [
			{"id": "e1", "source": "n1", "target": "n2"}
		]
	}`)

	g, err := ParseJSON(data)
	if err != nil {
		t.Fatalf("ParseJSON failed: %v", err)
	}

	if len(g.Nodes) != 2 {
		t.Errorf("Expected 2 nodes, got %d", len(g.Nodes))
	}
}

func TestParseJSON_Invalid(t *testing.T) {
	data := []byte(`invalid json`)

	_, err := ParseJSON(data)
	if err == nil {
		t.Error("Expected error for invalid JSON, got nil")
	}
}

func TestParseYAML_Valid(t *testing.T) {
	data := []byte(`nodes:
  - id: n1
    value: Node 1
  - id: n2
    value: Node 2
edges:
  - id: e1
    source: n1
    target: n2
`)

	g, err := ParseYAML(data)
	if err != nil {
		t.Fatalf("ParseYAML failed: %v", err)
	}

	if len(g.Nodes) != 2 {
		t.Errorf("Expected 2 nodes, got %d", len(g.Nodes))
	}
}

func TestParseYAML_Invalid(t *testing.T) {
	data := []byte(`nodes:
  - id: n1
    value: Node 1
edges: [invalid yaml
`)

	_, err := ParseYAML(data)
	if err == nil {
		t.Error("Expected error for invalid YAML, got nil")
	}
}

func TestLoadFromFile_UTF8(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "utf8.json")
	content := `{
		"nodes": [
			{"id": "n1", "value": "Hello 世界 🌍"},
			{"id": "n2", "value": "Emoji 🚀"}
		],
		"edges": []
	}`
	if err := os.WriteFile(tmpFile, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}

	g, err := LoadFromFile(tmpFile)
	if err != nil {
		t.Fatalf("LoadFromFile failed: %v", err)
	}

	if g.Nodes[0].Value != "Hello 世界 🌍" {
		t.Errorf("UTF-8 not preserved, got: %s", g.Nodes[0].Value)
	}
}

// Benchmark tests for large file parsing

func BenchmarkParseJSON_100Nodes(b *testing.B) {
	data := generateJSONGraph(100)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ParseJSON(data)
		if err != nil {
			b.Fatalf("ParseJSON failed: %v", err)
		}
	}
}

func BenchmarkParseJSON_500Nodes(b *testing.B) {
	data := generateJSONGraph(500)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ParseJSON(data)
		if err != nil {
			b.Fatalf("ParseJSON failed: %v", err)
		}
	}
}

func BenchmarkParseJSON_1000Nodes(b *testing.B) {
	data := generateJSONGraph(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ParseJSON(data)
		if err != nil {
			b.Fatalf("ParseJSON failed: %v", err)
		}
	}
}

func BenchmarkParseYAML_100Nodes(b *testing.B) {
	data := generateYAMLGraph(100)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ParseYAML(data)
		if err != nil {
			b.Fatalf("ParseYAML failed: %v", err)
		}
	}
}

func BenchmarkParseYAML_500Nodes(b *testing.B) {
	data := generateYAMLGraph(500)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ParseYAML(data)
		if err != nil {
			b.Fatalf("ParseYAML failed: %v", err)
		}
	}
}

func BenchmarkParseYAML_1000Nodes(b *testing.B) {
	data := generateYAMLGraph(1000)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := ParseYAML(data)
		if err != nil {
			b.Fatalf("ParseYAML failed: %v", err)
		}
	}
}

func BenchmarkLoadFromFile_JSON_100Nodes(b *testing.B) {
	tmpDir := b.TempDir()
	tmpFile := filepath.Join(tmpDir, "bench.json")
	data := generateJSONGraph(100)
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		b.Fatalf("Failed to create temp file: %v", err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := LoadFromFile(tmpFile)
		if err != nil {
			b.Fatalf("LoadFromFile failed: %v", err)
		}
	}
}

func BenchmarkLoadFromFile_YAML_100Nodes(b *testing.B) {
	tmpDir := b.TempDir()
	tmpFile := filepath.Join(tmpDir, "bench.yaml")
	data := generateYAMLGraph(100)
	if err := os.WriteFile(tmpFile, data, 0644); err != nil {
		b.Fatalf("Failed to create temp file: %v", err)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := LoadFromFile(tmpFile)
		if err != nil {
			b.Fatalf("LoadFromFile failed: %v", err)
		}
	}
}

// Helper functions to generate test graph data

func generateJSONGraph(nodeCount int) []byte {
	var result string
	result = `{"nodes": [`
	for i := 0; i < nodeCount; i++ {
		if i > 0 {
			result += ","
		}
		result += fmt.Sprintf(`{"id": "n%d", "value": "Node %d"}`, i, i)
	}
	result += `], "edges": [`
	for i := 0; i < nodeCount-1; i++ {
		if i > 0 {
			result += ","
		}
		result += fmt.Sprintf(`{"id": "e%d", "source": "n%d", "target": "n%d"}`, i, i, i+1)
	}
	result += `]}`
	return []byte(result)
}

func generateYAMLGraph(nodeCount int) []byte {
	var result string
	result = "nodes:\n"
	for i := 0; i < nodeCount; i++ {
		result += fmt.Sprintf("  - id: n%d\n", i)
		result += fmt.Sprintf("    value: Node %d\n", i)
	}
	result += "edges:\n"
	for i := 0; i < nodeCount-1; i++ {
		result += fmt.Sprintf("  - id: e%d\n", i)
		result += fmt.Sprintf("    source: n%d\n", i)
		result += fmt.Sprintf("    target: n%d\n", i+1)
	}
	return []byte(result)
}
