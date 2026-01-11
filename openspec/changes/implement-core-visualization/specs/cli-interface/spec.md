## ADDED Requirements

### Requirement: CLI Installation
The system SHALL provide a command-line tool that can be installed and executed.

#### Scenario: Install via go install
- **WHEN** a user runs `go install github.com/clstb/wanda/cmd/wanda@latest`
- **THEN** the wanda binary is installed in the GOPATH/bin directory
- **AND** the binary is executable

#### Scenario: Execute wanda command
- **WHEN** a user runs `wanda --help`
- **THEN** help text is displayed
- **AND** available commands and flags are listed

### Requirement: Visualize Command
The system SHALL provide a command to visualize graph files.

#### Scenario: Visualize JSON file
- **WHEN** a user runs `wanda visualize --file graph.json`
- **THEN** the graph from the file is rendered in the terminal
- **AND** the user can interact with the graph

#### Scenario: Visualize YAML file
- **WHEN** a user runs `wanda visualize --file graph.yaml`
- **THEN** the graph from the file is rendered in the terminal
- **AND** the user can interact with the graph

#### Scenario: Specify theme
- **WHEN** a user runs `wanda visualize --file graph.json --theme dracula`
- **THEN** the graph is rendered using the dracula theme
- **AND** colors match the dracula color scheme

#### Scenario: Missing file flag
- **WHEN** a user runs `wanda visualize` without --file flag
- **THEN** an error message is displayed
- **AND** the command exits with a non-zero status

#### Scenario: Invalid file path
- **WHEN** a user runs `wanda visualize --file nonexistent.json`
- **THEN** an error message indicates the file does not exist
- **AND** the command exits with a non-zero status

### Requirement: Export Command
The system SHALL provide a command to export graph data.

#### Scenario: Export to JSON
- **WHEN** a user runs `wanda export --file input.json --output output.json`
- **THEN** the graph data is written to output.json
- **AND** the output is valid JSON with nodes and edges arrays

#### Scenario: Export to YAML
- **WHEN** a user runs `wanda export --file input.json --output output.yaml`
- **THEN** the graph data is written to output.yaml
- **AND** the output is valid YAML with nodes and edges arrays

#### Scenario: Export preserves data
- **WHEN** a graph is exported
- **THEN** all nodes and edges from the input are present in the output
- **AND** the structure and values remain unchanged

### Requirement: Command-line Help
The system SHALL provide helpful documentation via CLI help.

#### Scenario: View main help
- **WHEN** a user runs `wanda --help` or `wanda help`
- **THEN** usage information is displayed
- **AND** available subcommands are listed
- **AND** global flags are documented

#### Scenario: View subcommand help
- **WHEN** a user runs `wanda visualize --help`
- **THEN** the visualize command usage is displayed
- **AND** available flags for visualize are documented
- **AND** examples are provided if available

### Requirement: Error Handling
The system SHALL provide clear error messages for CLI errors.

#### Scenario: Invalid file format
- **WHEN** a user provides a file that is neither JSON nor YAML
- **THEN** an error message indicates the format is unsupported
- **AND** the command exits gracefully

#### Scenario: Malformed JSON
- **WHEN** a user provides a JSON file with syntax errors
- **THEN** an error message indicates the parsing error
- **AND** the command exits with a non-zero status

#### Scenario: Missing required fields
- **WHEN** a graph file is missing required node or edge fields
- **THEN** an error message indicates which field is missing
- **AND** the command exits with a non-zero status

### Requirement: Flag Validation
The system SHALL validate command-line flags.

#### Scenario: Invalid theme name
- **WHEN** a user specifies a theme that does not exist
- **THEN** an error message lists available themes
- **AND** the command exits with a non-zero status

#### Scenario: Invalid output format
- **WHEN** a user specifies an output format that is not supported
- **THEN** an error message indicates supported formats
- **AND** the command exits with a non-zero status
