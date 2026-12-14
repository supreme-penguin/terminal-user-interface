---
id: split-pane
name: Split Pane
category: Layout & Containers
priority: 7
status: draft
charm_mapping: lipgloss_layout
charm_packages:
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/bubbles/key
dependencies:
  - event-loop
  - theme-style-engine
  - focus-manager
  - focus-ring
  - box-panel
  - scrollable-area
dependents: []
ux_role: Side-by-side or stacked multi-pane workspaces with effortless resize and pane switching
---

# Split Pane

## Purpose & UX Intent
Divides available workspace into two (or recursively nested) resizable regions—horizontally (left/right, e.g., sidebar + detail) or vertically (top/bottom, e.g., editor + logs)—allowing users to compare context simultaneously, resize ratios smoothly, and collapse/expand panes on smaller screens.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss.JoinHorizontal(lipgloss.Top, left, right)` and `lipgloss.JoinVertical(lipgloss.Left, top, bottom)`.
- **Framework Layer Adds**:
  - **Proportional Ratio & Min-Size Math**: Computes exact `(w1, h1)` and `(w2, h2)` from `Ratio` (`0.1`–`0.9`), `MinPrimarySize`, `MinSecondarySize`, and optional 1-cell divider handle.
  - **Responsive Auto-Collapse / Stack**: Automatically collapses secondary pane or switches `Horizontal` → `Vertical` below a configurable terminal width threshold so narrow terminals never squash content to unreadable 5-column strips.
  - **Interactive Resize & Pane Focus**: Supports keyboard resize (`ctrl+←/→` or `[` / `]`), mouse drag on the divider line, and pane-jumping (`FocusWithin` tracking).

## Behavioral & Message Contract
- **State**:
  - `Orientation`: `Horizontal` (left/right) | `Vertical` (top/bottom)
  - `Ratio`: `float64` (default `0.35` or `0.50`)
  - `MinSizeA`, `MinSizeB`: `int` (cells)
  - `Collapsed`: `None | CollapseA | CollapseB`
  - `ShowDivider`: `bool` (when child panels already render borders, divider can be `0` or `1` cell gap; when borderless, renders `1`-cell hairline `│` / `─`)
  - `Dragging`: `bool` (tracks mouse drag state on divider)
- **Operations**:
  - `SetSize(w, h int)` → Computes `RectA` and `RectB` and propagates `SetSize` to both child components.
  - `ResizeBy(deltaRatio)` / `ToggleCollapse(pane)`
  - `Update(msg) (Model, tea.Cmd)`: Routes events to children; handles mouse press/drag/release on divider coordinates and resize shortcuts.

## Focus & Keybind Integration
- Registers pane containers as `ParentID` nodes in `focus-manager` so `box-panel` / pane headers show `FocusWithin` when a child inside that pane is active.
- Supports quick pane-switch binding (e.g., `ctrl+w` / `ctrl+h/l` or `tab` natural order through Pane A's widgets then Pane B's widgets).
- Interactive resize keys (`ctrl+left`/`ctrl+right` or `ctrl+up`/`ctrl+down`) never collide with `text-input` normal typing.

## Lip Gloss Styling & Layout Rules
- Divider renders in `Theme.Colors.BorderSubtle` (`│` or `─`), highlighting to `Theme.Colors.BorderFocused` while actively dragging with the mouse.
- Both child panes must render to **exact** `(wA, hA)` and `(wB, hB)` dimensions before `lipgloss.JoinHorizontal` / `JoinVertical` so rows stay strictly aligned.

## Cross-Element Compatibility Notes
- **Box / Panel (`box-panel`)**: Most split panes host a `Box / Panel` in each slot (with `ShowDivider=false` and a 1-cell gap, or shared crisp border).
- **Scrollable Area (`scrollable-area`), List / Menu (`list-menu`), Table / Data Grid (`table-data-grid`), Log / Stream Viewer (`log-stream-viewer`)**: Receive exact allocated sub-dimensions via `SetSize`.
- **Focus Ring (`focus-ring`)**: Ensures the active pane clearly outshines the inactive pane (`Focused` / `FocusWithin` vs. `Unfocused`).

## Edge Cases & Acceptance Criteria
1. **Terminal too narrow for `MinSizeA + MinSizeB`**: Gracefully collapses secondary pane or stacks vertically (if configured) without negative dimensions.
2. **Mouse drag beyond bounds**: Clamps `Ratio` to honor `MinSizeA` and `MinSizeB`.
3. **Nested split panes**: A horizontal `Split Pane` containing a vertical `Split Pane` propagates `SetSize` accurately with zero 1-cell drift.
4. **Collapsible restoration**: Uncollapsing a pane restores its previous `Ratio`.

## Implementation Decisions (as built)
These win where they differ from the draft above. Code: `split` in `internal/ui/layout.go`, used by Peers and Commands.

1. `newSplit(width, height, leftW, minRight)` puts two panes side by side with a ` │ ` divider when the second gets at least `minRight` columns (34). Otherwise they stack with a `─` rule between them.
2. Peers gives the table three fifths of the width. Stacked, the details get up to 8 rows and the table gets the rest. Commands gives the list 21 columns.
3. Each pane is drawn to its exact size with `fit`: long lines wrap, extra lines are cut.
4. There is no resizing by key or mouse, and no pane focus: one pane takes keys, the other only shows its details.
