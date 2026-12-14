# Checklist

This file is how we keep track of defining the environment we are trying to create.

Items within each group are ordered by priority, highest first. Priority reflects how much other elements depend on it and how soon this starter app needs it.

## Layout & Containers
- [x] **[Header / Title Bar](definition/header-title-bar.md)**: Top bar displaying app name and context.
- [ ] **[Status Bar](definition/status-bar.md)**: Persistent bottom bar showing state and keybinds.
- [x] **[Box / Panel](definition/box-panel.md)**: Bordered container for grouping related content.
- [x] **[Modal / Dialog](definition/modal-dialog.md)**: Overlay window for alerts, confirmations, or prompts.
- [ ] **[Scrollable Area](definition/scrollable-area.md)**: Viewport with vertical or horizontal scrolling support.
- [x] **[Tabs](definition/tabs.md)**: Switches between multiple views in one area.
- [ ] **[Split Pane](definition/split-pane.md)**: Divides screen into resizable horizontal/vertical sections.
- [ ] **[Grid](definition/grid.md)**: Aligns widgets into structured rows and columns.

## Input & Controls
- [ ] **[Button](definition/button.md)**: Triggerable element activated via keyboard or mouse.
- [x] **[Text Input](definition/text-input.md)**: Single-line field for typing short text.
- [ ] **[Checkbox](definition/checkbox.md)**: Toggleable box for boolean or multi-select options.
- [ ] **[Radio Group](definition/radio-group.md)**: Mutually exclusive selection from a small list.
- [ ] **[Dropdown / Select](definition/dropdown-select.md)**: Collapsible menu for choosing one option.
- [ ] **[Text Area](definition/text-area.md)**: Multi-line editor for longer text or code.
- [ ] **[Slider](definition/slider.md)**: Adjusts a numeric value along a range.

## Data Display
- [ ] **[List / Menu](definition/list-menu.md)**: Scrollable, selectable list of items or actions.
- [ ] **[Log / Stream Viewer](definition/log-stream-viewer.md)**: Auto-scrolling pane for real-time output or logs.
- [ ] **[Progress Bar](definition/progress-bar.md)**: Visualizes completion percentage of a running task.
- [x] **[Spinner](definition/spinner.md)**: Animated indicator for ongoing indeterminate background work.
- [ ] **[Table / Data Grid](definition/table-data-grid.md)**: Structured rows and columns with sortable headers.
- [ ] **[Markdown / Rich Text](definition/markdown-rich-text.md)**: Renders styled text, headings, and code blocks.
- [ ] **[Tree View](definition/tree-view.md)**: Hierarchical expandable/collapsible list for nested data.
- [ ] **[Sparkline / Chart](definition/sparkline-chart.md)**: Compact ASCII/Unicode graph for metrics and trends.

## Navigation & Feedback
- [x] **[Keybind Hints](definition/keybind-hints.md)**: Displays available keyboard shortcuts for current context.
- [ ] **[Focus Ring / Highlight](definition/focus-ring.md)**: Visual indicator showing which widget is active.
- [ ] **[Toast / Notification](definition/toast-notification.md)**: Temporary popup message for status or errors.
- [ ] **[Command Palette](definition/command-palette.md)**: Searchable popup for quickly running any action.
- [ ] **[Breadcrumb](definition/breadcrumb.md)**: Shows current navigation path in nested views.
- [ ] **[Tooltip](definition/tooltip.md)**: Contextual help text shown on focus/hover.

## Core Architecture & Utilities
- [x] **[Event Loop](definition/event-loop.md)**: Handles keyboard, mouse, resize, and tick events.
- [ ] **[Focus Manager](definition/focus-manager.md)**: Tracks and cycles keyboard focus between widgets.
- [x] **[Theme / Style Engine](definition/theme-style-engine.md)**: Manages colors, borders, padding, and text attributes.
- [x] **[Terminal Backend](definition/terminal-backend.md)**: Abstracts raw mode, alternate screen, and ANSI codes.
- [x] **[Diff Renderer](definition/diff-renderer.md)**: Redraws only changed cells to prevent flicker.

## Implementation status

Built (checked above), with where each one lives:
- Header / Title Bar, Box / Panel, Tabs: `internal/ui/model.go` (`View`, `tabBarView`; the tab bar scrolls around the active tab).
- Modal / Dialog: `internal/ui/modal.go`. It replaces the screen body instead of overlaying it.
- Text Input: `internal/ui/input.go` (`newInput`, a `bubbles/textinput` with a static cursor).
- Spinner: `internal/ui/files.go`, `internal/ui/commands.go`.
- Keybind Hints: footer in `model.go`, generated from `keys.go`.
- Theme / Style Engine: `internal/ui/styles.go`.
- Event Loop, Terminal Backend, Diff Renderer: provided by Bubble Tea (`main.go` sets alt screen and mouse).

Partly built, not checked:
- Status Bar: the footer shows keybinds but not connection state; the state is on the dashboard.
- Checkbox, Radio Group, Dropdown / Select: preferences use on/off rows and value cycling (`internal/ui/prefs.go`), not these widgets.
- List / Menu, Table / Data Grid: tables are `bubbles/table`; there are no sortable headers and no scrolling beyond the table's own.
- Scrollable Area: long output is truncated (`truncateLines`), not scrolled.
- Split Pane: the peer detail sits below the table, not beside it.
- Focus Ring / Highlight, Focus Manager: focus is a `›` marker and a tab index, with no shared focus model.
- Toast / Notification: results are shown inline in each tab, not as a popup.
- Command Palette: a filterable command list in the Commands tab, limited to read-only commands and not a popup.

Not started: Button, Grid, Text Area, Slider, Log / Stream Viewer, Progress Bar, Markdown / Rich Text, Tree View, Sparkline / Chart, Breadcrumb, Tooltip.

## Starting Options

1. **Foundation first** — Focus Manager, Focus Ring / Highlight, Box / Panel. Everything interactive depends on knowing which widget has focus and having a container to draw it in. Highest effort up front, but unblocks every input and navigation element.
2. **Menu first** — Status Bar, Keybind Hints, List / Menu. Extends the existing menu screen in `internal/ui`, so it's the smallest change and immediately visible. Low risk, but it doesn't yet add new interaction capability.
3. **Form first** — Text Input, Button, Modal / Dialog. Adds the first real user-entered data and confirmation flow. Depends on focus handling, so it works best after option 1 or alongside a minimal focus manager.
