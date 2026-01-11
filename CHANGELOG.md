# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-01-11

### Added
- Initial release of Wanda graph visualizer
- Terminal-based interactive graph visualization using Bubbletea
- Support for JSON and YAML file formats
- Four built-in color themes (Aura, Dracula, Atom, Catppuccin)
- Multiple layout directions (down, up, left, right)
- Interactive navigation with keyboard controls
  - Arrow keys and vim-style navigation (hjkl)
  - Pan and zoom functionality
  - Node selection and search
- Export functionality to JSON/YAML formats
- Library API for embedding in Go applications
- Comprehensive configuration options:
  - Custom keybindings
  - Custom styles with Lipgloss
  - Layout direction and spacing
  - Initial zoom and pan
  - Theme selection
- Embedded ELK layout engine (no Node.js required)
- Cross-platform support (macOS Intel/ARM, Linux x64/ARM64, Windows x64)
- Extensive test coverage (195+ tests, 80%+ coverage on core packages)
- Development tooling:
  - Makefile with common tasks
  - golangci-lint configuration
  - Automated code formatting with goimports
  - Vulnerability scanning with govulncheck
  - Complete test suite with race detector

### Technical Details
- Uses Eclipse Layout Kernel (elkjs) for graph layout algorithms
- Self-contained binaries with embedded layout engine (~63MB)
- Built with Charm's Bubbletea TUI framework
- Comprehensive error handling and edge case coverage
- Full documentation and examples

[0.1.0]: https://github.com/clstb/wanda/releases/tag/v0.1.0
