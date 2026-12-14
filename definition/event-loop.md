---
id: event-loop
name: Event Loop
category: Core Architecture & Utilities
priority: 1
status: draft
charm_mapping: runtime_native
charm_packages:
  - github.com/charmbracelet/bubbletea
  - github.com/charmbracelet/bubbles/key
dependencies:
  - terminal-backend
  - focus-manager
dependents:
  - diff-renderer
  - header-title-bar
  - status-bar
  - modal-dialog
  - scrollable-area
  - tabs
  - split-pane
  - keybind-hints
  - toast-notification
  - command-palette
  - tooltip
  - button
  - text-input
  - checkbox
  - radio-group
  - dropdown-select
  - text-area
  - slider
  - list-menu
  - log-stream-viewer
  - progress-bar
  - spinner
  - table-data-grid
  - tree-view
ux_role: Deterministic state transitions, responsive input routing, and zero-lag async command coordination
---

# Event Loop

## Purpose & UX Intent
Drives the entire application reactively so every keystroke, mouse click, resize, and background tick produces predictable, flicker-free UI updates. Enforces clear input precedence so typing in a field never accidentally quits the app, and opening a modal cleanly intercepts interactions.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: Bubble Tea's Elm architecture (`Init() tea.Cmd`, `Update(tea.Msg) (tea.Model, tea.Cmd)`, `View() string`), goroutine-safe `tea.Cmd` async execution, `tea.Batch`, `tea.Sequence`, `tea.Tick`, `tea.WindowSizeMsg`, `tea.KeyMsg`, and `tea.MouseMsg`.
- **Framework Layer Adds**:
  - A **5-stage key/mouse routing pipeline** coordinating overlays, text-capture guards, `focus-manager`, active screen components, and global shortcuts.
  - Unified layout invalidation: `tea.WindowSizeMsg` propagates down the layout tree (`header-title-bar`, `status-bar`, `split-pane`, `grid`, `scrollable-area`, overlays) before rendering.
  - Framework-standard lifecycle messages (focus changes, toast triggers, modal open/close, command execution).

## Behavioral & Message Contract
- **Root State Responsibilities**:
  - Holds terminal dimensions `(width, height)`, active screen/route, `focus-manager` instance, overlay stack (`modal-dialog`, `command-palette`, `dropdown-select` popup, `tooltip`), `toast-notification` queue, and shared `keyMap`.
- **Message Routing Pipeline in `Update(msg)`**:
  1. **Window Resize (`tea.WindowSizeMsg`)**: Store `(width, height)`, recompute chrome heights (`header-title-bar`, `status-bar`), propagate available content bounds to the active layout tree and any open overlays.
  2. **System / Async Messages** (`tick`, data stream chunks, toast expiry, validation results): Route to owning components or `tea.Batch` subscribers regardless of focus, ensuring background animations (`spinner`, `progress-bar`, `log-stream-viewer`) stay alive.
  3. **Mouse Events (`tea.MouseMsg`)**:
     - If an overlay (`command-palette`, `modal-dialog`, open `dropdown-select`) is active: hit-test inside overlay bounds; outside click either dismisses dismissible overlays or is absorbed.
     - Otherwise hit-test registered layout bounds to optionally focus clicked widget (`focus-manager`) or route wheel scroll to hovered `scrollable-area` / `list-menu` / `table-data-grid`.
  4. **Key Events (`tea.KeyMsg`) — Strict Precedence Order**:
     - **Tier 1 (Emergency Exit)**: `ctrl+c` always triggers `tea.Quit`.
     - **Tier 2 (Overlay Scope)**: If `command-palette`, `modal-dialog`, or open `dropdown-select` is active, route exclusively to the topmost overlay. `esc` closes/cancels the overlay and pops its `focus-manager` scope.
     - **Tier 3 (Text Capture Guard)**: If the focused widget is in text-entry mode (`text-input`, `text-area`, or filter/search mode in `list-menu`/`table-data-grid`), deliver character/editing keys directly to that widget so single-key globals (`q`, `?`, `j`, `k`) do not misfire.
     - **Tier 4 (Focus Navigation & Focused Widget)**: Delegate `tab` / `shift+tab` (and directional focus if configured) to `focus-manager`, or deliver key to the focused widget (`Update`).
     - **Tier 5 (Screen & Global Shortcuts)**: Handle `?` (`keybind-hints` full help toggle), screen-specific navigation (`esc`/`backspace` back), and safe-screen `q` quit.

## Focus & Keybind Integration
- Owns the root `focus-manager` and passes `bubbles/key.Binding` context to `keybind-hints` (`ShortHelp()` / `FullHelp()`) reflecting the **currently active scope** (root vs. modal vs. text-input editing).
- Clears ephemeral one-keystroke status messages only when explicitly configured (or delegates persistent feedback to `toast-notification` instead of overwriting `status-bar` blindly).

## Lip Gloss Styling & Layout Rules
- `View()` composes top-to-bottom: `header-title-bar` + active workspace body (wrapped in `split-pane`/`grid`/`box-panel`) + `status-bar` (with `keybind-hints`), then composites active floating layers in strict z-order: `dropdown-select` popup → `tooltip` → `modal-dialog` / `command-palette` (plus any nested `dropdown-select` inside a modal) → `toast-notification` (topmost), without shifting base layout.
- While `width == 0 || height == 0` (before first `tea.WindowSizeMsg`), renders a minimal non-empty loading state.

## Cross-Element Compatibility Notes
- **Terminal Backend (`terminal-backend`)**: Supplies raw `tea.Msg` stream and executes `tea.Cmd`.
- **Diff Renderer (`diff-renderer`)**: Consumes `View()` string output after each `Update`.
- **Focus Manager (`focus-manager`)**: Queried during key routing to know which widget holds focus and whether text-capture is active.
- **Toast / Notification (`toast-notification`)**: Receives `ShowToastMsg` / `ExpireToastMsg` via `tea.Tick` commands without blocking user input.

## Edge Cases & Acceptance Criteria
1. **Typing `q` or `?` in `text-input` or `text-area`**: Characters insert into the field; the app does not quit or toggle help.
2. **Modal open**: Pressing `tab` cycles only inside the modal; background buttons/lists ignore all key and mouse events.
3. **Rapid resize**: Consecutive `tea.WindowSizeMsg` events recalculate bounds cleanly with zero panic on tiny terminals (`width < 20` or `height < 6`).
4. **Concurrent background ticks**: `spinner`, `progress-bar`, and `toast-notification` timers coexist via `tea.Batch` without starving key responsiveness.
