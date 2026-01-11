package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestCLI_HelpCommand tests that the help command works
func TestCLI_HelpCommand(t *testing.T) {
	cmd := exec.Command("go", "run", ".", "--help")
	cmd.Dir = filepath.Join("..", "..", "cmd", "wanda")

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Failed to run help command: %v\nOutput: %s", err, output)
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "wanda") {
		t.Error("Expected help output to contain 'wanda'")
	}
	if !strings.Contains(outputStr, "visualize") {
		t.Error("Expected help output to contain 'visualize' command")
	}
	if !strings.Contains(outputStr, "export") {
		t.Error("Expected help output to contain 'export' command")
	}
}

// TestCLI_ExportCommand tests the export command with example files
func TestCLI_ExportCommand(t *testing.T) {
	// Create temp directory for output
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "output.yaml")

	// Get absolute path to example file
	cwd, _ := os.Getwd()
	examplePath := filepath.Join(cwd, "..", "..", "examples", "small_tree.json")

	cmd := exec.Command("go", "run", ".", "export",
		"--file", examplePath,
		"--output", outputPath)
	cmd.Dir = filepath.Join("..", "..", "cmd", "wanda")

	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("Failed to run export command: %v\nOutput: %s", err, output)
	}

	// Verify output file was created
	if _, statErr := os.Stat(outputPath); os.IsNotExist(statErr) {
		t.Error("Expected output file to be created")
	}

	// Verify output file has content
	content, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("Failed to read output file: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "nodes:") {
		t.Error("Expected output to contain 'nodes:'")
	}
	if !strings.Contains(contentStr, "edges:") {
		t.Error("Expected output to contain 'edges:'")
	}
}

// TestCLI_ExportRoundTrip tests that export preserves data
func TestCLI_ExportRoundTrip(t *testing.T) {
	tmpDir := t.TempDir()

	// Get absolute path to example file
	cwd, _ := os.Getwd()
	examplePath := filepath.Join(cwd, "..", "..", "examples", "small_tree.json")

	// Export JSON to YAML
	yamlPath := filepath.Join(tmpDir, "output.yaml")

	cmd := exec.Command("go", "run", ".", "export",
		"--file", examplePath,
		"--output", yamlPath)
	cmd.Dir = filepath.Join("..", "..", "cmd", "wanda")

	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Failed to export JSON to YAML: %v\nOutput: %s", err, output)
	}

	// Export YAML back to JSON
	jsonPath := filepath.Join(tmpDir, "roundtrip.json")

	cmd = exec.Command("go", "run", ".", "export",
		"--file", yamlPath,
		"--output", jsonPath)
	cmd.Dir = filepath.Join("..", "..", "cmd", "wanda")

	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("Failed to export YAML to JSON: %v\nOutput: %s", err, output)
	}

	// Read both files and verify content
	jsonContent, err := os.ReadFile(jsonPath)
	if err != nil {
		t.Fatalf("Failed to read roundtrip JSON: %v", err)
	}

	jsonStr := string(jsonContent)
	if !strings.Contains(jsonStr, "root") {
		t.Error("Expected roundtrip JSON to contain 'root' node")
	}
	if !strings.Contains(jsonStr, "Left Child") {
		t.Error("Expected roundtrip JSON to contain 'Left Child' value")
	}
	if !strings.Contains(jsonStr, "Right Child") {
		t.Error("Expected roundtrip JSON to contain 'Right Child' value")
	}
}

// TestCLI_ExportWithInvalidFile tests error handling
func TestCLI_ExportWithInvalidFile(t *testing.T) {
	tmpDir := t.TempDir()
	outputPath := filepath.Join(tmpDir, "output.yaml")

	cmd := exec.Command("go", "run", ".", "export",
		"--file", "/nonexistent/file.json",
		"--output", outputPath)
	cmd.Dir = filepath.Join("..", "..", "cmd", "wanda")

	output, err := cmd.CombinedOutput()
	if err == nil {
		t.Error("Expected error when exporting nonexistent file")
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "failed to load") && !strings.Contains(outputStr, "Error") {
		t.Errorf("Expected error message in output, got: %s", outputStr)
	}
}

// TestCLI_ExportMissingFlags tests that required flags are validated
func TestCLI_ExportMissingFlags(t *testing.T) {
	cmd := exec.Command("go", "run", ".", "export")
	cmd.Dir = filepath.Join("..", "..", "cmd", "wanda")

	output, err := cmd.CombinedOutput()
	if err == nil {
		t.Error("Expected error when running export without flags")
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "required") && !strings.Contains(outputStr, "Error") {
		t.Errorf("Expected error about required flags, got: %s", outputStr)
	}
}

// TestCLI_VisualizeWithDirection tests that the direction flag is accepted
// TestCLI_VisualizeWithDirection tests that the direction flag is accepted
func TestCLI_VisualizeWithDirection(t *testing.T) {
	// Skip this test in short mode since it tries to run the TUI
	if testing.Short() {
		t.Skip("Skipping TUI test in short mode")
	}

	// Test invalid direction which should fail fast
	t.Run("invalid_direction", func(t *testing.T) {
		cwd, _ := os.Getwd()
		examplePath := filepath.Join(cwd, "..", "..", "examples", "small_tree.json")

		cmd := exec.Command("go", "run", ".", "visualize",
			"--file", examplePath,
			"--direction", "invalid")
		cmd.Dir = filepath.Join("..", "..", "cmd", "wanda")

		output, err := cmd.CombinedOutput()
		if err == nil {
			t.Error("Expected error when using invalid direction")
		}

		outputStr := string(output)
		if !strings.Contains(outputStr, "invalid direction") {
			t.Errorf("Expected error about invalid direction, got: %s", outputStr)
		}
	})
}

// TestCLI_VisualizeWithInvalidDirection tests error handling for invalid direction
func TestCLI_VisualizeWithInvalidDirection(t *testing.T) {
	// Get absolute path to example file
	cwd, _ := os.Getwd()
	examplePath := filepath.Join(cwd, "..", "..", "examples", "small_tree.json")

	cmd := exec.Command("go", "run", ".", "visualize",
		"--file", examplePath,
		"--direction", "invalid")
	cmd.Dir = filepath.Join("..", "..", "cmd", "wanda")

	output, err := cmd.CombinedOutput()
	if err == nil {
		t.Error("Expected error when using invalid direction")
	}

	outputStr := string(output)
	if !strings.Contains(outputStr, "invalid direction") {
		t.Errorf("Expected error about invalid direction, got: %s", outputStr)
	}
	if !strings.Contains(outputStr, "down, up, left, right") {
		t.Errorf("Expected error to mention valid directions, got: %s", outputStr)
	}
}

// TestCLI_VisualizeDirectionDefault tests that default direction is used
// TestCLI_VisualizeDirectionDefault tests that default direction is used
func TestCLI_VisualizeDirectionDefault(t *testing.T) {
	// Skip this test - it would try to run the TUI
	t.Skip("Skipping TUI test - would hang waiting for user input")
}
