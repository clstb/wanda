package theme

import (
	"testing"
)

func TestGet(t *testing.T) {
	tests := []struct {
		name     Name
		expected Name
	}{
		{Aura, Aura},
		{Dracula, Dracula},
		{Atom, Atom},
		{Catppuccin, Catppuccin},
		{"nonexistent", DefaultTheme}, // Should return default
	}

	for _, tt := range tests {
		t.Run(string(tt.name), func(t *testing.T) {
			theme := Get(tt.name)
			if theme.Name != tt.expected {
				t.Errorf("Expected theme %s, got %s", tt.expected, theme.Name)
			}
		})
	}
}

func TestGetByString(t *testing.T) {
	theme := GetByString("dracula")
	if theme.Name != Dracula {
		t.Errorf("Expected Dracula theme, got %s", theme.Name)
	}

	theme = GetByString("invalid")
	if theme.Name != DefaultTheme {
		t.Errorf("Expected default theme, got %s", theme.Name)
	}
}

func TestList(t *testing.T) {
	names := List()
	if len(names) != 4 {
		t.Errorf("Expected 4 themes, got %d", len(names))
	}

	// Check all themes are present
	found := make(map[Name]bool)
	for _, name := range names {
		found[name] = true
	}

	expected := []Name{Aura, Dracula, Atom, Catppuccin}
	for _, name := range expected {
		if !found[name] {
			t.Errorf("Theme %s not found in list", name)
		}
	}
}

func TestExists(t *testing.T) {
	if !Exists(Aura) {
		t.Error("Expected Aura theme to exist")
	}

	if Exists("nonexistent") {
		t.Error("Expected nonexistent theme to not exist")
	}
}

func TestThemeColors(t *testing.T) {
	tests := []struct {
		name   Name
		colors map[string]string
	}{
		{
			name: Aura,
			colors: map[string]string{
				"White":  "#EDECEE",
				"Black":  "#15141B",
				"Green":  "#00FFC6",
				"Red":    "#FF6767",
				"Yellow": "#FFCA85",
				"Cyan":   "#A277FF",
			},
		},
		{
			name: Dracula,
			colors: map[string]string{
				"White":  "#f8f8f2",
				"Black":  "#282a36",
				"Green":  "#50fa7b",
				"Red":    "#ff5555",
				"Yellow": "#f1fa8c",
				"Cyan":   "#8be9fd",
			},
		},
	}

	for _, tt := range tests {
		t.Run(string(tt.name), func(t *testing.T) {
			theme := Get(tt.name)

			if theme.White != tt.colors["White"] {
				t.Errorf("White color mismatch: expected %s, got %s", tt.colors["White"], theme.White)
			}
			if theme.Black != tt.colors["Black"] {
				t.Errorf("Black color mismatch: expected %s, got %s", tt.colors["Black"], theme.Black)
			}
			if theme.Green != tt.colors["Green"] {
				t.Errorf("Green color mismatch: expected %s, got %s", tt.colors["Green"], theme.Green)
			}
		})
	}
}

func TestNewStyles(t *testing.T) {
	theme := Get(Aura)
	styles := NewStyles(theme)

	if styles == nil {
		t.Fatal("NewStyles returned nil")
	}

	// Verify styles are initialized by checking they produce non-empty output
	if styles.Node.Render("test") == "" {
		t.Error("Node style not initialized")
	}
	if styles.NodeFocused.Render("test") == "" {
		t.Error("NodeFocused style not initialized")
	}
	if styles.Edge.Render("|") == "" {
		t.Error("Edge style not initialized")
	}
}

func TestDefaultTheme(t *testing.T) {
	theme := Get(DefaultTheme)
	if theme.Name != Aura {
		t.Errorf("Expected default theme to be Aura, got %s", theme.Name)
	}
}
