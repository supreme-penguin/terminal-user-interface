---
id: status-bar
name: Status Bar
category: Layout & Containers
priority: 2
status: draft
charm_mapping: lipgloss_layout
charm_packages:
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/x/ansi
dependencies:
  - theme-style-engine
  - event-loop
  - keybind-hints
dependents:
  - toast-notification
ux_role: Quiet, persistent footer showing active mode, ephemeral feedback, and contextual keybinds
---

# Status Bar

## Purpose & UX Intent
Anchors the bottom edge of the screen as a dependable dashboard strip combining current operational state (mode, cursor/selection count, background activity) with `keybind-hints` so the user never has to guess what keys work in the current context.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss.JoinHorizontal` / `JoinVertical`, `lipgloss.Style` bar styling, and `bubbles/help` output rendered by `keybind-hints`.
- **Framework Layer Adds**:
  - **Multi-Zone Footer Layout**:
    - **Zone A (Status/Mode Segment)**: Left-aligned mode pill (e.g., `NORMAL`, `EDIT`, `FILTER`), transient status text, or compact `spinner`/`progress-bar`.
    - **Zone B (Keybind Hints)**: Embedded `keybind-hints` short bar (or expanded multi-column drawer when `?` is toggled).
    - **Zone C (Metadata Segment)**: Right-aligned context info (e.g., `"Ln 12, Col 4"`, `"3/24 items"`, `"Focus: Search"`).
  - **Explicit Height Reporting**: Exposes `Height() int` (`1` row compact, or `N` rows when `?` full help is expanded) to `event-loop` so the workspace shrinks cleanly without clipping.

## Behavioral & Message Contract
- **State**:
  - `ModeLabel`: String (`"MENU"`, `"INSERT"`, `"MODAL"`, etc.).
  - `StatusMessage`: Optional transient message with severity (`Info | Success | Warning | Error`) and optional expiry (avoiding disappearing in 1 keystroke unless intentionally ephemeral).
  - `MetaRight`: Right-aligned compact metadata string.
  - `Width`: Terminal width from `tea.WindowSizeMsg`.
- **Operations**:
  - `SetStatus(text, severity, duration) tea.Cmd` (for lightweight footer updates; urgent/floating alerts should prefer `toast-notification`).
  - `Height() int` and `View() string`.

## Focus & Keybind Integration
- Non-focusable chrome (skipped by `focus-manager`).
- Embeds `keybind-hints`, automatically reflecting whichever widget or overlay scope is currently active in `focus-manager`.

## Lip Gloss Styling & Layout Rules
- Uses `Theme` tokens: `SurfaceSubtle` background, `Primary`/`Accent` mode pill, `TextMuted` for secondary metadata, and semantic tints (`Success`, `Warning`, `Danger`) for inline status text.
- **Width Budget Priority** on narrow terminals:
  1. Always keep `ModeLabel` or active `StatusMessage` if non-empty.
  2. Pass remaining width to `keybind-hints` (which automatically elides lower-priority hints with `…`).
  3. Drop `MetaRight` below `50` columns before truncating `keybind-hints`.

## Cross-Element Compatibility Notes
- **Event Loop (`event-loop`)**: Queries `StatusBar.Height()` during layout pass so toggling `?` full help pushes the workspace bottom up cleanly instead of overlapping content.
- **Keybind Hints (`keybind-hints`)**: Embedded directly inside `Status Bar`.
- **Toast / Notification (`toast-notification`)**: `Status Bar` handles quiet, persistent state/hints; `Toast` handles non-blocking floating notifications that require user attention without occupying footer space.
- **Spinner & Progress Bar**: May render in ultra-compact inline form inside Zone A or C.

## Edge Cases & Acceptance Criteria
1. **Help expansion (`?`)**: Expanding full help increases `Status Bar` height cleanly and reduces workspace height accordingly; collapsing restores exact layout.
2. **Long status text**: Truncates cleanly with `…` so Zone C and `keybind-hints` never wrap onto extra rows.
3. **Zero overlap with overlays**: Floating `toast-notification` positions above the `Status Bar` row (`bottomMargin = statusBar.Height() + 1`) so keybind hints remain readable.

## Implementation Decisions (as built)
These win where they differ from the draft above. Code: `internal/ui/statusbar.go`.

1. One row directly above the key hints. It replaced a blank row, so the body lost no space. State and hints are separate rows because one 80-column row cannot hold both.
2. Left: `● connected` (green), `○ <backend state>` (amber), `◌ connecting…` before the first poll, or `✕ <failure> · retrying` (red). Then the machine name and `exit via <node>` if an exit node is in use. The symbol carries the state without color.
3. Right: the number of unapplied changes (amber) and `updated HH:MM:SS`, the last successful poll.
4. When both sides do not fit, the right side is dropped.
