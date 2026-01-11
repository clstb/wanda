# Design: Core Graph Visualization with Bubbletea

## Context
Wanda is a Go port of the Cosmo graph visualizer (TypeScript). The project needs to render interactive graphs in the terminal with pan, zoom, search, and theming capabilities. This is the foundational implementation that will establish the architecture for all future features.

### Constraints
- **Terminal compatibility**: Must work across major terminals (macOS, Linux, Windows)
- **Performance**: Should handle hundreds of nodes smoothly
- **No external GUI**: Pure terminal UI
- **Go 1.25.5**: Minimum version requirement

### Stakeholders
- End users: Developers who need to visualize graph data structures in terminal
- Maintainers: Future contributors who need to understand the architecture

## Goals / Non-Goals

### Goals
- **Functional visualization**: Render graphs and trees from JSON/YAML files
- **Interactive navigation**: Pan, zoom, and search through large graphs
- **Extensible architecture**: Clean separation of concerns for future features
- **Theme support**: Multiple color schemes for visual customization
- **CLI usability**: Intuitive command-line interface
- **Export capability**: Save modified graph data to JSON/YAML

### Non-Goals
- Graph layout algorithms (start with simple positioning, enhance later)
- SVG/PNG export (deferred to future work)
- In-place editing (deferred to future work)
- Real-time file watching (deferred to future work)
- Collaborative features (out of scope)
- Web-based interface (terminal-only)

## Decisions

### Decision 1: Use Bubbletea Ecosystem for TUI
**What**: Use bubbletea for state management, lipgloss for styling, and bubbles for UI components

**Why**:
- **Actively maintained**: Charmbracelet libraries have strong community support
- **Go-native**: No TypeScript/JavaScript translation needed
- **Component-based**: bubbles provides reusable components (textinput, viewport, etc.)
- **Type safety**: Strong typing prevents runtime errors common in TUI development
- **Testable**: Bubbletea programs are easily testable with message passing model
- **Performance**: Efficient rendering and updates

**Alternatives considered**:
- **termui**: Older, less maintained, less flexible state management
- **gocui**: Lower-level, requires more boilerplate, less active development
- **tcell**: Lower-level building block, would require building our own TUI framework

### Decision 2: Package Structure
**What**: Modular architecture with separate packages for core concerns

**Structure**:
```
cmd/wanda/        # CLI entry point
pkg/graph/         # Graph data structures (Node, Edge, Graph)
pkg/parser/        # JSON/YAML parsing
pkg/tui/           # Bubbletea UI components
  ├── view/        # Main view component
  ├── model/       # Bubbletea Model (main state)
  ├── msg/         # Custom messages
  ├── theme/       # Color schemes
  └── components/  # Reusable UI components
pkg/config/        # Configuration management
pkg/export/        # Export functionality
```

**Why**:
- **Clear separation**: Each package has single responsibility
- **Testable**: Packages can be unit tested independently
- **Reusable**: Graph and parser packages usable as library
- **Maintainable**: Easy to locate and modify specific functionality

### Decision 3: Data Model
**What**: Graph data structure with nodes and edges

**Model**:
```go
type Node struct {
    ID    string `json:"id"`
    Value string `json:"value"`
}

type Edge struct {
    ID     string `json:"id"`
    Source string `json:"source"`
    Target string `json:"target"`
}

type Graph struct {
    Nodes []Node `json:"nodes"`
    Edges []Edge `json:"edges"`
}
```

**Why**:
- **Simple**: Matches original Cosmo data format exactly
- **JSON/YAML compatible**: Easy serialization
- **Extensible**: Can add metadata later without breaking changes

### Decision 4: Rendering Strategy
**What**: Use bubbletea viewport for pan/zoom with absolute positioning

**Approach**:
- Viewport handles scrollable area
- Nodes and edges positioned using coordinates
- Lipgloss for styling (colors, borders, etc.)
- Update loop renders on state changes only

**Why**:
- **Performant**: Viewport efficiently handles large content
- **Declarative**: Lipgloss styles are composable and reusable
- **Scalable**: Can handle hundreds of nodes without lag

### Decision 5: CLI Framework
**What**: Use Cobra for command-line interface

**Structure**:
```
wanda visualize --file <path> [--theme <name>]
wanda export --file <path> --output <path>
```

**Why**:
- **Standard in Go**: Widely used, well-documented
- **Feature-rich**: Built-in help, auto-completion, subcommands
- **Extensible**: Easy to add new commands and flags

### Decision 6: State Management
**What**: Single bubbletea Model with internal state components

**Model**:
```go
type model struct {
    graph          *graph.Graph
    theme          *theme.Theme
    viewport       viewport.Model
    search         string
    selectedNode   string
    showMenu       bool
    showKeybindings bool
}
```

**Why**:
- **Centralized**: All state in one place, predictable updates
- **Type-safe**: Compile-time checks on state access
- **Testable**: Can verify state transitions through messages

## Risks / Trade-offs

### Risk 1: Performance with Large Graphs
**Risk**: Rendering hundreds of nodes may cause lag

**Mitigation**:
- Use viewport for efficient scrolling
- Only render visible nodes (culling)
- Benchmark with progressively larger graphs
- Consider virtualization if needed

### Risk 2: Terminal Compatibility
**Risk**: Different terminals may have inconsistent rendering

**Mitigation**:
- Test on multiple terminal emulators during development
- Use bubbletea's terminal abstraction layer
- Provide fallback themes for limited color support
- Document supported terminals

### Trade-off 1: Complexity vs. Features
**Trade-off**: More features increase complexity

**Balance**:
- Start with core features (rendering, pan, zoom)
- Defer complex features (editing, layout algorithms)
- Use incremental development
- Maintain clean architecture for extensibility

### Trade-off 2: External Dependencies
**Trade-off**: Using Charmbracelet libraries adds dependencies

**Balance**:
- Dependencies are well-maintained and standard in Go TUI
- Reduces development time and complexity
- Benefits outweigh dependency management overhead

## Migration Plan
N/A - New project, no existing code to migrate

## Open Questions

1. **Graph Layout Algorithm**: Should we implement a basic force-directed layout or simple positioning?
   - **Decision**: Start with simple positioning (x,y coordinates from data or auto-layout), enhance later

2. **Edge Rendering**: How should edges be drawn (straight lines, curves, with labels)?
   - **Decision**: Straight lines for MVP, curves and labels in future iterations

3. **Search Scope**: Should search match node IDs, values, or both?
   - **Decision**: Both for better user experience

4. **Zoom Level**: What are reasonable zoom increments (1.2x, 1.5x)?
   - **Decision**: 1.2x for smooth zooming

## Implementation Order
1. Data structures and parsing (pkg/graph, pkg/parser)
2. Basic rendering with bubbletea (pkg/tui/model, pkg/tui/view)
3. CLI integration (cmd/wanda)
4. Interactive navigation (pan, zoom, search)
5. Theming (pkg/tui/theme)
6. Export functionality (pkg/export)

## Testing Strategy
- **Unit tests**: Graph data structures, parsing logic
- **Integration tests**: CLI commands, file I/O
- **Component tests**: Bubbletea model updates
- **Manual testing**: Interactive sessions in terminal
- **Performance testing**: Benchmark with large graphs

## Dependencies
- `github.com/charmbracelet/bubbletea` - TUI framework
- `github.com/charmbracelet/lipgloss` - Styling
- `github.com/charmbracelet/bubbles` - UI components
- `github.com/charmbracelet/bubbletext` - Text rendering
- `github.com/spf13/cobra` - CLI framework
- `gopkg.in/yaml.v3` - YAML parsing
- `encoding/json` - JSON parsing (standard library)
