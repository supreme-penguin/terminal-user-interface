---
id: keybind-hints
name: Keybind Hints
category: Navigation & Feedback
priority: 1
status: draft
charm_mapping: wraps_bubbles
charm_packages:
  - github.com/charmbracelet/bubbles/help
  - github.com/charmbracelet/bubbles/key
  - github.com/charmbracelet/lipgloss
dependencies:
  - theme-style-engine
  - event-loop
  - focus-manager
dependents:
  - status-bar
  - modal-dialog
  - command-palette
ux_role: Discoverable keyboard shortcuts that adapt dynamically to the active focus and overlay scope
---

# Keybind Hints

## Purpose & UX Intent
Makes keyboard-driven TUIs effortless to learn without cluttering the screen. Displays concise, context-relevant shortcuts at the bottom of the screen (via `status-bar`) and expands into an organized, multi-column cheat sheet when the user presses `?`.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `bubbles/help.Model` (`ShortHelpView`, `FullHelpView`, automatic width truncation with `…`) and `bubbles/key.Binding` / `help.KeyMap` (`ShortHelp()`, `FullHelp()`), already wired in `internal/ui/keys.go`.
- **Framework Layer Adds**:
  - **Scoped KeyMap Composition**: Combines:
    1. **Focused Widget Bindings** (e.g., `space toggle` on `checkbox`, `←/→ adjust` on `slider`, `enter open` on `dropdown-select`)
    2. **Active Screen / Overlay Bindings** (e.g., `esc close` inside `modal-dialog`)
    3. **Global Bindings** (`tab next`, `? help`, `ctrl+c quit`)
  - **Smart Suppression**: When `focus-manager.CapturesTextInput()` is true (e.g., typing in `text-input`), hides or dims single-letter shortcuts like `q` or `j/k` that are temporarily captured, showing relevant editing bindings (`esc done`, `tab next`) instead.

## Behavioral & Message Contract
- **State**:
  - `Help`: `bubbles/help.Model`
  - `ShowAll`: `bool` (toggled via `?` when not in text-capture mode)
  - `GlobalKeys` + `ContextualKeys` (`[]key.Binding` / `[][]key.Binding` supplied by active scope/widget).
- **Operations**:
  - `SetWidth(w int)` — Sets `help.Model.Width`.
  - `ToggleFullHelp()` — Toggles `ShowAll`.
  - `SetContext(keyMap help.KeyMap)` — Updates displayed bindings on `FocusChangedMsg` or screen/overlay transition.
  - `View() string` — Delegates to `help.View(composedKeyMap)`.

## Focus & Keybind Integration
- Non-focusable display component.
- Subscribes to `FocusChangedMsg` from `focus-manager` and scope transitions (`modal-dialog`, `command-palette`) from `event-loop` so hints always match what pressing a key right now will actually do.

## Lip Gloss Styling & Layout Rules
- Wires `help.Model.Styles` directly to `theme-style-engine`:
  - `ShortKey` / `FullKey`: `Text` or `Primary` bold
  - `ShortDesc` / `FullDesc`: `TextMuted`
  - `ShortSeparator` / `FullSeparator`: `BorderSubtle` (`•` or `│`)
- `ShortHelp` must fit cleanly on **1 row** inside `status-bar` (or inside a `modal-dialog` footer).

## Cross-Element Compatibility Notes
- **Status Bar (`status-bar`)**: Primary host for `Keybind Hints`; queries `Height()` when `ShowAll` toggles.
- **Modal / Dialog (`modal-dialog`) & Command Palette (`command-palette`)**: May embed a compact `Keybind Hints` line in their own footer showing only overlay-relevant keys (`enter confirm • esc cancel • tab switch`).
- **Text Input / Text Area**: Suppresses `?` help toggle while focused and supplies editing-safe hints (`tab next • esc blur`).

## Edge Cases & Acceptance Criteria
1. **Dynamic update on focus change**: Moving from `list-menu` to `text-input` immediately updates footer hints from `↑/↓ move • q quit` to `tab next • esc done`.
2. **Narrow terminal (`width < 40`)**: `bubbles/help` truncates trailing hints gracefully with `…` on a single line without wrapping.
3. **Single source of truth**: Every shortcut shown in `Keybind Hints` corresponds to an active `key.Binding` actually handled by `event-loop` or the focused widget.

## Implementation Decisions (as built)
- The footer order is `tab/shift+tab`, `?`, the active tab's keys, then refresh and quit. A narrow window cuts the end.
- While a field takes text, only `enter`, `esc`, and the tab keys are listed.
- Pairs share one entry (`↑/↓ move`). These display-only bindings are in `keys.go` and are never matched.
- It is assembled (`helpKeys` in `internal/ui/model.go`). Each tab lists its own bindings in `help()`.
- `tab` and `shift+tab` are shown in the footer on every tab, since they always work (see `tabs.md`, Navigation).
- The footer is truncated to the window width with ANSI-aware truncation, because `bubbles/help` alone let one line run a few cells past the window.
- The `?` expanded help shows the global groups plus the active tab's bindings as a final group.

