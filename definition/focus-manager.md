---
id: focus-manager
name: Focus Manager
category: Core Architecture & Utilities
priority: 2
status: draft
charm_mapping: custom_tea_model
charm_packages:
  - github.com/charmbracelet/bubbletea
  - github.com/charmbracelet/bubbles/key
dependencies: []
dependents:
  - event-loop
  - focus-ring
  - box-panel
  - modal-dialog
  - scrollable-area
  - tabs
  - split-pane
  - grid
  - keybind-hints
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
  - table-data-grid
  - tree-view
ux_role: Predictable keyboard navigation, modal focus trapping, and clean focus restoration
---

# Focus Manager

## Purpose & UX Intent
Tracks which container, section, or interactive widget currently holds keyboard focus and coordinates deterministic navigation (`Tab`, `Shift+Tab`, programmatic focus, and overlay scoping). Eliminates "lost cursor" frustration by ensuring focus is always visible, never lands on disabled/hidden controls, and cleanly traps inside overlays then restores where the user left off.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: Individual `bubbles` components (`textinput`, `textarea`, `table`, `list`) expose local `Focus()`/`Blur()` methods, but Bubble Tea has **no built-in global focus coordinator, tab-order graph, or modal scope stack**.
- **Framework Layer Adds**:
  - Centralized `FocusManager` state managed inside `event-loop`.
  - **Scope Stack** (`root` scope + pushed overlay scopes for `modal-dialog`, `command-palette`, `dropdown-select` popup).
  - **Ancestry / `FocusWithin` resolution** so parent containers (`box-panel`, `split-pane`, `grid`) know when one of their children is focused.
  - **Text-Capture Signal** (`CapturesTextInput() bool`) so `event-loop` knows not to trigger single-letter global shortcuts (`q`, `?`, `j`, `k`) while typing in `text-input` or `text-area`.

## Behavioral & Message Contract
- **Registered Node Metadata**:
  - `ID` (unique string, e.g. `"login.email"`), `ParentID` (optional container ID for `FocusWithin`), `ScopeID` (default `"root"`), `Enabled` (`bool`), `Visible` (`bool`), `CapturesText` (`bool`), `Order` (explicit or insertion tab index).
- **Core Operations**:
  - `Register(node)` / `Unregister(id)` / `SetEnabled(id, bool)` / `SetVisible(id, bool)` / `SetCapturesText(id, bool)` (used by `list-menu` / `table-data-grid` when toggling `/` filter mode)
  - `Focus(id) tea.Cmd` — Sets active ID if in active scope and focusable; emits focus transition notifications (`FocusLostMsg{ID}`, `FocusGainedMsg{ID}`) so wrapped `bubbles` widgets call `.Blur()` / `.Focus()`.
  - `Next() tea.Cmd` / `Prev() tea.Cmd` — Cycles forward/backward within the **topmost scope**, wrapping cleanly and skipping disabled/invisible nodes.
  - `PushScope(scopeID, initialFocusID)` — Saves current `activeID` onto the scope stack, switches active scope, and focuses `initialFocusID` (or first valid node in scope).
  - `PopScope()` — Discards overlay scope and restores the previously saved `activeID` (or nearest valid neighbor if that node was removed while overlay was open).
  - `StateOf(id) FocusState` — Returns `Focused | FocusWithin | Unfocused | Disabled`.
- **Outgoing/Incoming Messages**:
  - `FocusChangedMsg{PrevID, NextID, ScopeID}` so `keybind-hints`, `tooltip`, and `bubbles` wrappers update immediately.

## Focus & Keybind Integration
- Driven by `event-loop` Tier 4 key routing:
  - `Tab` → `Next()` (unless `text-area` explicitly claims `Tab` for indentation, in which case `ctrl+tab` or configured escape hatch moves focus, documented in `text-area`).
  - `Shift+Tab` → `Prev()`.
- Coordinates directly with `keybind-hints`: when focus moves to a widget, `keybind-hints` can reflect that widget's contextual bindings alongside global bindings.

## Lip Gloss Styling & Layout Rules
- `FocusManager` itself has zero visual rendering; all visual output is delegated to `focus-ring` querying `StateOf(id)`.

## Cross-Element Compatibility Notes
- **Event Loop (`event-loop`)**: Queries `ActiveID()`, `CapturesTextInput()`, and `ActiveScope()` before applying global keybindings.
- **Focus Ring / Highlight (`focus-ring`)**: Maps `FocusState` (`Focused`, `FocusWithin`, `Unfocused`, `Disabled`) to Lip Gloss styles.
- **Box / Panel (`box-panel`), Split Pane (`split-pane`), Grid (`grid`)**: Register as parent IDs (or focusable panes) so `StateOf(panelID)` returns `FocusWithin` when a child widget inside them is focused.
- **Modal / Dialog (`modal-dialog`), Command Palette (`command-palette`), Dropdown (`dropdown-select`)**: Must `PushScope` on open and `PopScope` on close/cancel.
- **Tooltip (`tooltip`)**: Listens for `FocusChangedMsg` to show/hide focus-triggered hints after hover/focus delay or key toggle.

## Edge Cases & Acceptance Criteria
1. **Empty or all-disabled scope**: `Next()` / `Prev()` terminates immediately without looping and sets `ActiveID` to `""`.
2. **Focused node becomes disabled or hidden**: Automatically advances focus to the next valid sibling in the active scope.
3. **Nested overlays**: Opening `dropdown-select` or confirmation `modal-dialog` inside another `modal-dialog` pushes a second scope; closing restores focus to the exact trigger control in the outer modal.
4. **Wrapped `bubbles` sync**: Transitioning focus between two `text-input` widgets reliably blurs the previous `bubbles/textinput` cursor and focuses the new one.
5. **Pure unit testability**: Scope stack, tab cycling, `FocusWithin` ancestry, and edge transitions can be verified in isolation without starting a terminal.

## Implementation Decisions (as built)
These win where they differ from the draft above. Code: `focusGroup` in `internal/ui/focus.go`.

1. There is one `focusGroup` per form or dialog, not one app-wide registry. The root model already routes keys in scope order (dialog, action palette, active tab), so closing an overlay returns focus without a scope stack.
2. `move(±1)` wraps and skips disabled controls. Disabling the focused control moves focus on. With everything disabled, nothing has focus.
3. `↑`/`↓` move between fields, because `tab` switches tabs (see `tabs.md`). In a dialog, `←`/`→` and `tab` move between buttons.
4. Text capture is the tab's `capturing()`.
5. Used by Preferences, Files, Serve, Drive, and dialogs.
