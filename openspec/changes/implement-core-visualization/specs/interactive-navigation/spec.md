## ADDED Requirements

### Requirement: Pan Navigation
The system SHALL allow users to pan the graph view.

#### Scenario: Pan with arrow keys
- **WHEN** a user presses arrow keys (↑, ↓, ←, →)
- **THEN** the view scrolls in the corresponding direction
- **AND** the movement is smooth and responsive

#### Scenario: Pan with vim keys
- **WHEN** a user presses h, j, k, l keys
- **THEN** the view scrolls in the corresponding direction (left, down, up, right)
- **AND** the movement is smooth and responsive

#### Scenario: Pan boundaries
- **WHEN** a user attempts to pan beyond the graph boundaries
- **THEN** the view stops at the edge of the graph content
- **AND** does not scroll beyond visible content

### Requirement: Zoom Navigation
The system SHALL allow users to zoom in and out of the graph.

#### Scenario: Zoom in
- **WHEN** a user presses the zoom in key (+ or =)
- **THEN** the graph scale increases
- **AND** nodes and edges appear larger
- **AND** more detail becomes visible

#### Scenario: Zoom out
- **WHEN** a user presses the zoom out key (- or _)
- **THEN** the graph scale decreases
- **AND** nodes and edges appear smaller
- **AND** more of the graph fits in the view

#### Scenario: Reset zoom
- **WHEN** a user presses the reset zoom key (0)
- **THEN** the graph scale returns to default
- **AND** the view is centered on the original position

#### Scenario: Zoom limits
- **WHEN** a user attempts to zoom beyond minimum or maximum limits
- **THEN** the zoom stops at the limit
- **AND** the graph remains visible and readable

### Requirement: Search Functionality
The system SHALL allow users to search for nodes.

#### Scenario: Open search
- **WHEN** a user presses the search key (/)
- **THEN** a search input field is displayed
- **AND** the cursor is positioned in the input field

#### Scenario: Search by node ID
- **WHEN** a user types a node ID and presses Enter
- **THEN** the matching node is highlighted
- **AND** the view scrolls to show the node
- **AND** the search input field is hidden

#### Scenario: Search by node value
- **WHEN** a user types a node value and presses Enter
- **THEN** nodes with matching values are highlighted
- **AND** the view scrolls to the first matching node
- **AND** the search input field is hidden

#### Scenario: Search with multiple matches
- **WHEN** a search term matches multiple nodes
- **THEN** all matching nodes are highlighted
- **AND** the view scrolls to the first match
- **AND** user can navigate between matches

#### Scenario: Search no matches
- **WHEN** a search term matches no nodes
- **THEN** a message indicates no matches found
- **AND** the search input field remains open for retry

#### Scenario: Cancel search
- **WHEN** a user presses Escape in the search field
- **THEN** the search input field is hidden
- **AND** any previous highlights are removed

### Requirement: Node Selection
The system SHALL allow users to select nodes.

#### Scenario: Select node
- **WHEN** a user clicks on a node (if supported) or navigates to a node
- **THEN** the node is visually selected
- **AND** connected edges are highlighted
- **AND** the node's details are displayed

#### Scenario: Deselect node
- **WHEN** a user presses Escape or clicks outside the node
- **THEN** the node selection is cleared
- **AND** edge highlights are removed
- **AND** the node details are hidden

### Requirement: Menu Navigation
The system SHALL provide a main menu for accessing features.

#### Scenario: Open main menu
- **WHEN** a user presses Space or Escape
- **THEN** the main menu is displayed
- **AND** menu options are listed (e.g., Exit, Export, Keybindings, Help)

#### Scenario: Navigate menu
- **WHEN** a user uses arrow keys in the menu
- **THEN** the menu selection moves to the highlighted item
- **AND** the previous selection is cleared

#### Scenario: Select menu item
- **WHEN** a user presses Enter on a menu item
- **THEN** the corresponding action is executed
- **AND** the menu is closed (if applicable)

#### Scenario: Close menu
- **WHEN** a user presses Escape in the menu
- **THEN** the menu is closed
- **AND** the graph view is restored

### Requirement: Keybindings Help
The system SHALL display available keyboard shortcuts.

#### Scenario: View keybindings
- **WHEN** a user selects "Keybindings" from the menu or presses 's'
- **THEN** a help screen is displayed
- **AND** all available keyboard shortcuts are listed
- **AND** descriptions explain each shortcut

#### Scenario: Close keybindings
- **WHEN** a user presses Escape or q in the keybindings screen
- **THEN** the keybindings screen is closed
- **AND** the graph view is restored

### Requirement: Exit Functionality
The system SHALL allow users to exit the application.

#### Scenario: Exit via menu
- **WHEN** a user selects "Exit" from the menu
- **THEN** the application terminates
- **AND** the terminal is restored

#### Scenario: Exit via keyboard
- **WHEN** a user presses Ctrl+C or q
- **THEN** the application terminates
- **AND** the terminal is restored

### Requirement: View Centering
The system SHALL allow users to center the view on specific content.

#### Scenario: Center on selected node
- **WHEN** a node is selected
- **THEN** the view centers on the selected node
- **AND** the node appears in the middle of the viewport

#### Scenario: Center on graph
- **WHEN** a user presses the center key (c)
- **THEN** the view centers on the entire graph
- **AND** the graph is positioned to maximize visibility
