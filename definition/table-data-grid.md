---
id: table-data-grid
name: Table / Data Grid
category: Data Display
priority: 5
status: draft
charm_mapping: wraps_bubbles
charm_packages:
  - github.com/charmbracelet/bubbles/table
  - github.com/charmbracelet/lipgloss/table
  - github.com/charmbracelet/bubbles/key
  - github.com/charmbracelet/x/ansi
dependencies:
  - event-loop
  - theme-style-engine
  - focus-manager
  - focus-ring
dependents: []
ux_role: Scannable, sortable structured records with proportional columns and clear row selection
---

# Table / Data Grid

## Purpose & UX Intent
Presents multi-column structured data (processes, files, API results, metrics) with crisp header alignment, readable row density, keyboard/mouse row selection, column sorting, and proportional column resizing so tables look balanced at any terminal width.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `bubbles/table.Model` (interactive row cursor, vertical scrolling, column definitions, `Focus()`/`Blur()`) and `lipgloss/table` (rich cell borders, zebra striping, per-cell style functions, auto column sizing).
- **Framework Layer Adds**:
  - **Responsive Column Width Solver**: Computes column widths dynamically from allocated `width` using `Fixed`, `Min`, `Weight` rules instead of static hardcoded column widths that overflow narrow terminals or leave huge dead gaps on wide ones.
  - **Interactive Column Sorting**: Tracks `SortColumn` + `SortDirection` (`Asc | Desc | None`), draws clear header sort glyphs (`▲` / `▼`), and emits `TableSortMsg` (or sorts in-memory) via keyboard (`s` / `[` / `]`) or clicking header cells.
  - **Optional Quick Filter + Focused vs. Unfocused Selection Styling**: Mirrors `list-menu`'s `CapturesText` filter safety and `focus-ring` inactive-selection clarity.

## Behavioral & Message Contract
- **State**:
  - `ID`: string (`FocusID`)
  - `Columns`: `[]ColumnDef{ Key, Title, WidthSpec, Align, Sortable }`
  - `Rows`: `[]RowData`
  - `Cursor`: `int`
  - `SortBy`: `string`, `SortDir`: `None | Asc | Desc`
  - `Width`, `Height`: `int`
- **Messages**:
  - `TableRowSelectedMsg{ ID, RowIndex, Row }` (on `Enter` or double-click)
  - `TableSortChangedMsg{ ID, ColumnKey, Direction }`

## Focus & Keybind Integration
- Registers with `focus-manager`; syncs `.Focus()` / `.Blur()` on `FocusChangedMsg`.
- When focused (`CapturesText = false` unless filtering):
  - `↑`/`k`, `↓`/`j`, `pgup`/`pgdn`, `g`/`G` → move row cursor.
  - `enter` → activate selected row (`TableRowSelectedMsg`).
  - `s` (or `←`/`→` + `enter` on header mode) → cycle sort column/direction.
  - `/` (if filterable) → opens inline filter (`CapturesText = true`).
- Mouse wheel scrolls rows; clicking a row selects it; clicking a sortable header toggles sort.

## Lip Gloss Styling & Layout Rules
- Header row: `Bold(true)`, bottom border rule (`─`), `Text` or `Primary` foreground, right-aligned numeric columns.
- Active selected row:
  - When table is `Focused`: `Accent` or `Primary` background pill + `TextInverse` bold.
  - When table is `Unfocused`: `SurfaceSubtle` muted highlight so selection remains visible without stealing focus attention.
- Optional subtle zebra striping (`Surface` vs. `SurfaceSubtle`) on wide tables for effortless horizontal scanning.
- Cell text truncated cleanly with `…` via `x/ansi.Truncate` to column width so a long cell never wraps and breaks row alignment.

## Cross-Element Compatibility Notes
- **Grid (`grid`)**: `Table / Data Grid` renders *structured data rows/columns*; `Grid` arranges *arbitrary layout widgets*.
- **Focus Ring (`focus-ring`)**: Styles table outer frame (if bordered) and active vs. inactive row highlight.
- **Split Pane (`split-pane`)**: Commonly paired with a detail `box-panel` / `markdown-rich-text` pane showing the selected row's full details.

## Edge Cases & Acceptance Criteria
1. **Narrow terminal (`width < sum(MinWidths)`)**: Hides lower-priority columns gracefully or scales proportionally while preserving at least the primary column without panic.
2. **Empty dataset**: Renders table headers cleanly with a centered `"No records to display"` empty state below.
3. **Long cell text / ANSI values**: Single-line cells truncate cleanly without multi-line row height misalignment.
4. **Sort indicator preservation**: Header sort glyph (`▲`/`▼`) fits within column width without shifting neighboring column boundaries.
