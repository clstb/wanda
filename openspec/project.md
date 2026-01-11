# Project Context

## Purpose
Wanda is a Go implementation of the [Cosmo graph visualizer](https://github.com/turutupa/cosmo) by turutupa. Cosmo is an interactive terminal-based tool for visualizing and exploring graphs and trees directly in the command line. The project aims to port the TypeScript/JavaScript implementation to Go while maintaining the same core functionality:
- Render graphs and trees from JSON/YAML files in the terminal
- Interactive navigation (pan, zoom, search)
- Multiple color schemes (aura, dracula, atom, catppuccin)
- Programmatic API for integration
- Export graph data to JSON/YAML

## Tech Stack
- **Language**: Go 1.25.5
- **Module**: `github.com/clstb/wanda`
- **Terminal UI**: TBD (potential candidates: bubbletea, termui, gocui, or similar TUI libraries)
- **Data Parsing**: Standard Go `encoding/json` and `gopkg.in/yaml.v3` packages
- **Graph Data Structures**: Custom node/edge implementation

## Project Conventions

### Code Style
- Follow [Effective Go](https://go.dev/doc/effective_go) guidelines
- Use `gofmt` for code formatting
- Use `golint` and `go vet` for code quality
- Naming conventions: PascalCase for exported identifiers, camelCase for unexported
- Package names: short, lowercase, single words (e.g., `graph`, `viewer`, `config`)
- Error handling: explicit error checks, no silent failures

### Architecture Patterns
- **Modular design**: Separate packages for core functionality (e.g., `graph`, `viewer`, `parser`, `theme`)
- **CLI separation**: Use the [Cobra](https://github.com/spf13/cobra) library for command-line interface
- **Clean architecture**: Domain logic separated from presentation and infrastructure
- **Interface-driven design**: Define interfaces for swappable components (renderers, themes)
- **Configuration**: Support both CLI flags and config files for settings

### Testing Strategy
- Unit tests for core graph logic and data structures
- Integration tests for CLI commands
- Use Go's built-in `testing` package
- Test coverage goal: 80%+
- Example-based tests for graph parsing and rendering

### Git Workflow
- Main branch: `main`
- Feature branches: `feature/<description>` or `feat/<description>`
- Bugfix branches: `fix/<description>`
- Commit message format: conventional commits (e.g., `feat: add graph layout algorithm`, `fix: correct edge rendering`)

## Domain Context

### Graph Data Structures
- **Nodes**: Objects with required `id` (string) and `value` (string) fields
- **Edges**: Objects with required `id`, `source`, and `target` (all strings) fields
- Graph can be trees (hierarchical) or general graphs (cyclic allowed)

### Terminal UI Concepts
- **Pan/Zoom**: Navigation controls for moving through large graphs
- **Theming**: Color schemes for different visual elements (nodes, edges, backgrounds)
- **Input handling**: Keyboard navigation (arrow keys, hjkl, search shortcuts)
- **Responsive layout**: Adapt to terminal size changes

### File Formats
- **JSON**: Standard JSON with `nodes` and `edges` arrays
- **YAML**: YAML equivalent with same structure
- Export formats: JSON and YAML

## Important Constraints
- **Terminal compatibility**: Must work across major terminal emulators (macOS Terminal, iTerm2, GNOME Terminal, Windows Terminal)
- **Performance**: Should handle graphs with hundreds of nodes smoothly
- **No external GUI**: Pure terminal UI, no graphical window requirements
- **Go 1.25.5**: Minimum Go version requirement

## External Dependencies
- **CLI framework**: [Cobra](https://github.com/spf13/cobra) for command-line parsing
- **TUI library**: TBD (evaluating [bubbletea](https://github.com/charmbracelet/bubbletea), [termui](https://github.com/gizak/termui), [gocui](https://github.com/jroimartin/gocui))
- **YAML parsing**: `gopkg.in/yaml.v3` (standard choice in Go ecosystem)
- No external services or APIs required - fully standalone tool

## Roadmap
Based on the original Cosmo project's roadmap:
1. Core graph rendering and navigation
2. CLI tool with file input support
3. JSON/YAML parsing and export
4. Interactive search functionality
5. Multiple color schemes
6. Pan and zoom controls
7. Main menu and keybindings
8. File explorer
9. Future: Improved edge paths, in-place editing, layout options, SVG/PNG export
