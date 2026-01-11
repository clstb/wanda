## 1. Project Setup and Foundation
- [x] 1.1 Initialize Go project structure
- [x] 1.2 Set up go.mod with dependencies (bubbletea, lipgloss, bubbles, cobra, yaml.v3)
- [x] 1.3 Create package directories (cmd/wanda, pkg/graph, pkg/parser, pkg/tui, pkg/config, pkg/export)
- [x] 1.4 Set up initial git repository and .gitignore
- [x] 1.5 Create basic Makefile for common operations (build, test, install)
- [x] 1.6 Add gofmt, go vet, and golangci-lint configuration

## 2. Core Data Structures (pkg/graph)
- [x] 2.1 Implement Node struct with ID and Value fields
- [x] 2.2 Implement Edge struct with ID, Source, and Target fields
- [x] 2.3 Implement Graph struct with Nodes and Edges slices
- [x] 2.4 Add JSON marshaling/unmarshaling for Graph, Node, Edge
- [x] 2.5 Add YAML marshaling/unmarshaling for Graph, Node, Edge
- [x] 2.6 Write unit tests for data structures and serialization
- [x] 2.7 Add graph validation methods (unique IDs, valid edge references)

## 3. File Parsing (pkg/parser)
- [x] 3.1 Implement JSON parser with file reading
- [x] 3.2 Implement YAML parser with file reading
- [x] 3.3 Add file format detection based on extension
- [x] 3.4 Implement validation logic (unique IDs, valid edge references, required fields)
- [x] 3.5 Add error handling with descriptive messages
- [x] 3.6 Write unit tests for valid JSON/YAML parsing
- [x] 3.7 Write unit tests for error cases (malformed files, invalid data)
- [x] 3.8 Add benchmark tests for large file parsing

## 4. Theming System (pkg/tui/theme)
- [x] 4.1 Define Theme struct with color fields (background, node, edge, text, selection, highlight)
- [x] 4.2 Implement aura theme color definitions
- [x] 4.3 Implement dracula theme color definitions
- [x] 4.4 Implement atom theme color definitions
- [x] 4.5 Implement catppuccin theme color definitions
- [x] 4.6 Add theme loading and validation logic
- [x] 4.7 Create default theme configuration
- [x] 4.8 Write unit tests for theme loading and validation
- [x] 4.9 Add lipgloss style helpers using theme colors

## 5. Bubbletea Model and Messages (pkg/tui)
- [x] 5.1 Define main Model struct with graph, theme, viewport, selection, search state
- [x] 5.2 Implement Init method for initial state setup
- [x] 5.3 Implement Update method for message handling
- [x] 5.4 Implement View method for rendering
- [x] 5.5 Define custom message types (PanMsg, ZoomMsg, SearchMsg, SelectMsg, MenuMsg, ThemeMsg)
- [x] 5.6 Add viewport component integration
- [x] 5.7 Add textinput component for search
- [x] 5.8 Implement state transition logic for pan/zoom/select/menu
- [x] 5.9 Write unit tests for model state transitions

## 6. Graph Rendering (pkg/tui/view)
- [x] 6.1 Implement node rendering with lipgloss styling
- [x] 6.2 Implement edge rendering with lipgloss styling
- [x] 6.3 Add coordinate system for node positioning
- [x] 6.4 Implement viewport integration for pan/zoom
- [x] 6.5 Add selection highlighting logic
- [x] 6.6 Add search result highlighting logic
- [x] 6.7 Implement edge connection rendering between nodes
- [x] 6.8 Write unit tests for rendering logic
- [ ] 6.9 Add visual tests/snapshots for different graph configurations

## 7. Interactive Navigation (pkg/tui)
- [x] 7.1 Implement pan handling (arrow keys, h/j/k/l)
- [x] 7.2 Implement zoom handling (+/- keys, reset with 0)
- [x] 7.3 Implement search functionality with textinput
- [x] 7.4 Implement node selection logic
- [x] 7.5 Implement main menu rendering and navigation
- [x] 7.6 Implement keybindings help screen
- [x] 7.7 Add exit functionality (Ctrl+C, q, menu)
- [x] 7.8 Implement view centering logic
- [ ] 7.9 Write unit tests for navigation message handling
- [ ] 7.10 Add integration tests for full navigation workflows

## 8. CLI Framework (cmd/wanda)
- [x] 8.1 Initialize Cobra root command
- [x] 8.2 Implement visualize subcommand with --file flag
- [x] 8.3 Implement visualize subcommand with --theme flag
- [x] 8.4 Implement export subcommand with --file and --output flags
- [x] 8.5 Add command-line help and usage documentation
- [x] 8.6 Implement error handling for CLI commands
- [ ] 8.7 Add auto-completion support
- [x] 8.8 Write integration tests for CLI commands
- [ ] 8.9 Add manual testing scenarios for CLI workflows

## 9. Export Functionality (pkg/export)
- [x] 9.1 Implement JSON export logic
- [x] 9.2 Implement YAML export logic
- [x] 9.3 Add file format detection for output
- [x] 9.4 Implement data preservation during export
- [x] 9.5 Write unit tests for export functionality
- [x] 9.6 Write integration tests for CLI export command

## 10. Terminal Responsiveness (pkg/tui)
- [x] 10.1 Implement window resize handling
- [x] 10.2 Add viewport bounds checking
- [ ] 10.3 Implement scroll indicators
- [ ] 10.4 Handle terminal size edge cases (very small windows)
- [ ] 10.5 Write tests for resize scenarios
- [ ] 10.6 Manual testing on various terminal emulators

## 11. Performance Optimization
- [ ] 11.1 Implement viewport culling (only render visible nodes)
- [x] 11.2 Add performance benchmarks for 100, 500, 1000 nodes
- [ ] 11.3 Optimize rendering loop to minimize unnecessary updates
- [ ] 11.4 Profile and optimize memory usage
- [ ] 11.5 Add performance regression tests

## 12. Configuration Management (pkg/config)
- [ ] 12.1 Implement config file loading (optional)
- [ ] 12.2 Implement theme preference persistence
- [ ] 12.3 Add config validation
- [ ] 12.4 Write unit tests for config management

## 13. Documentation and Examples
- [x] 13.1 Create README.md with installation and usage instructions
- [x] 13.2 Add example JSON graph files
- [x] 13.3 Add example YAML graph files
- [ ] 13.4 Create screenshots or animated GIFs demonstrating features
- [x] 13.5 Write inline code documentation
- [ ] 13.6 Create CONTRIBUTING.md with development guidelines

## 14. Testing and Validation
- [x] 14.1 Run all unit tests and ensure >80% coverage
- [ ] 14.2 Run integration tests for CLI and TUI
- [ ] 14.3 Manual testing on macOS Terminal
- [ ] 14.4 Manual testing on iTerm2
- [ ] 14.5 Manual testing on Linux terminal (GNOME Terminal)
- [ ] 14.6 Manual testing on Windows Terminal
- [ ] 14.7 Test with various graph sizes (10, 50, 100, 500 nodes)
- [ ] 14.8 Test with all built-in themes
- [ ] 14.9 Test JSON and YAML file parsing with edge cases
- [x] 14.10 Verify export functionality preserves data

## 15. Build and Distribution
- [ ] 15.1 Create build scripts for different platforms (darwin, linux, windows)
- [ ] 15.2 Set up GitHub Actions for CI/CD
- [ ] 15.3 Add automated testing in CI pipeline
- [ ] 15.4 Add release automation
- [ ] 15.5 Create Homebrew formula (optional)
- [ ] 15.6 Create binary releases on GitHub

## 16. Final Polish
- [x] 16.1 Review all code for consistency with Go best practices
- [x] 16.2 Run gofmt, go vet, golangci-lint and fix all issues
- [ ] 16.3 Update documentation with final features
- [ ] 16.4 Create end-to-end demo scenarios
- [ ] 16.5 Final validation of all requirements from specs
