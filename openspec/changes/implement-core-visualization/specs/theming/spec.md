## ADDED Requirements

### Requirement: Built-in Themes
The system SHALL provide multiple built-in color themes.

#### Scenario: Aura theme
- **WHEN** a user selects the aura theme
- **THEN** nodes use aura-specified colors
- **AND** edges use aura-specified colors
- **AND** background uses aura-specified color
- **AND** text uses aura-specified color

#### Scenario: Dracula theme
- **WHEN** a user selects the dracula theme
- **THEN** nodes use dracula-specified colors
- **AND** edges use dracula-specified colors
- **AND** background uses dracula-specified color
- **AND** text uses dracula-specified color

#### Scenario: Atom theme
- **WHEN** a user selects the atom theme
- **THEN** nodes use atom-specified colors
- **AND** edges use atom-specified colors
- **AND** background uses atom-specified color
- **AND** text uses atom-specified color

#### Scenario: Catppuccin theme
- **WHEN** a user selects the catppuccin theme
- **THEN** nodes use catppuccin-specified colors
- **AND** edges use catppuccin-specified colors
- **AND** background uses catppuccin-specified color
- **AND** text uses catppuccin-specified color

### Requirement: Default Theme
The system SHALL use a default theme when none is specified.

#### Scenario: Use default theme
- **WHEN** a user runs wanda without specifying a theme
- **THEN** the default theme is applied
- **AND** colors are visually distinct and readable

### Requirement: Theme Configuration
The system SHALL allow theme selection via command-line.

#### Scenario: Specify theme via flag
- **WHEN** a user runs `wanda visualize --file graph.json --theme dracula`
- **THEN** the dracula theme is applied
- **AND** the graph is rendered with dracula colors

#### Scenario: Invalid theme name
- **WHEN** a user specifies a theme that does not exist
- **THEN** an error message lists available themes
- **AND** the application exits with a non-zero status

### Requirement: Theme Elements
The system SHALL support theming of various UI elements.

#### Scenario: Node background color
- **WHEN** a theme is applied
- **THEN** node backgrounds use the theme's node background color
- **AND** the color is visually distinct from the terminal background

#### Scenario: Node border color
- **WHEN** a theme is applied
- **THEN** node borders use the theme's node border color
- **AND** the color complements the node background

#### Scenario: Node text color
- **WHEN** a theme is applied
- **THEN** node text uses the theme's node text color
- **AND** the text is readable against the node background

#### Scenario: Edge color
- **WHEN** a theme is applied
- **THEN** edges use the theme's edge color
- **AND** the color is visible against the background

#### Scenario: Background color
- **WHEN** a theme is applied
- **THEN** the terminal background uses the theme's background color
- **AND** the color supports readability of other elements

#### Scenario: Selection color
- **WHEN** a node is selected
- **THEN** the node is highlighted using the theme's selection color
- **AND** the selection is visually distinct from unselected nodes

#### Scenario: Highlight color
- **WHEN** nodes or edges are highlighted (e.g., search results)
- **THEN** the highlighted elements use the theme's highlight color
- **AND** the highlight is visually distinct from selection color

### Requirement: Theme Persistence
The system SHALL remember the last used theme.

#### Scenario: Remember theme preference
- **WHEN** a user runs wanda with a specific theme
- **THEN** the theme preference is saved
- **AND** subsequent runs use the same theme unless overridden

#### Scenario: Override saved theme
- **WHEN** a user runs wanda with a different theme flag
- **THEN** the specified theme is used
- **AND** the saved preference is updated

### Requirement: Terminal Color Support
The system SHALL adapt to terminal color capabilities.

#### Scenario: 16-color terminal
- **WHEN** the terminal supports only 16 colors
- **THEN** the system maps theme colors to available colors
- **AND** visual distinction is maintained

#### Scenario: 256-color terminal
- **WHEN** the terminal supports 256 colors
- **THEN** the system uses the full 256-color palette
- **AND** theme colors are rendered accurately

#### Scenario: True-color terminal
- **WHEN** the terminal supports true color (24-bit)
- **THEN** the system uses full RGB colors
- **AND** theme colors are rendered with maximum fidelity

### Requirement: Theme Switching
The system SHALL allow switching themes during runtime.

#### Scenario: Switch theme via menu
- **WHEN** a user selects a different theme from the menu
- **THEN** the new theme is applied immediately
- **AND** the graph is re-rendered with the new theme
- **AND** no data is lost

#### Scenario: Cycle through themes
- **WHEN** a user presses the theme cycle key (t)
- **THEN** the next theme in the list is applied
- **AND** the graph is re-rendered with the new theme
