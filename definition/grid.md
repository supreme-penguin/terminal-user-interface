---
id: grid
name: Grid
category: Layout & Containers
priority: 8
status: draft
charm_mapping: lipgloss_layout
charm_packages:
  - github.com/charmbracelet/lipgloss
dependencies:
  - theme-style-engine
  - focus-manager
  - box-panel
dependents:
  - sparkline-chart
ux_role: Structured multi-column dashboards, forms, and responsive card alignment
---

# Grid

## Purpose & UX Intent
Arranges widgets or `box-panel` cards into clean, aligned rows and columns (e.g., metric dashboards, multi-column forms, button matrices) with consistent gutters and responsive column reflow when the terminal width changes.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss.JoinHorizontal`, `lipgloss.JoinVertical`, `lipgloss.Width`, and `lipgloss.Height`.
- **Framework Layer Adds**:
  - **Track Sizing Engine**: Supports fixed cell widths (`Fixed(20)`), proportional weights (`Fr(1)`, `Fr(2)`), and responsive breakpoints (`MinColumnWidth`) that automatically reduce column count (e.g., 3 cols → 2 cols → 1 col stack) on narrower terminals.
  - **Row Height Equalization**: Computes max row height across cells in the same row (or uses explicit row height) and pads shorter cells so baselines and borders align perfectly.
  - **Optional 2D Grid Focus Navigation**: Maps `(row, col)` coordinates for `focus-manager` when desired (e.g., dashboard cards or palette grids) alongside standard `Tab` order.

## Behavioral & Message Contract
- **Configuration / Props**:
  - `Columns`: Track definitions (`[]TrackSize`: `Fixed | Fraction | Auto`) or `MinCellWidth` for auto-fit responsive columns.
  - `GapX`, `GapY`: Gutter spacing in cells (default `GapX = 2`, `GapY = 1`).
  - `Cells`: Ordered items `{ Component, ColSpan, RowSpan }`.
- **Operations**:
  - `Layout(totalW, totalH) -> []CellRect`: Computes exact `(x, y, w, h)` for every visible cell and calls `SetSize(w, h)` on child components.
  - `View() string`: Joins rows and columns cleanly using `lipgloss.JoinHorizontal` / `JoinVertical` with exact spacer strings for gutters.

## Focus & Keybind Integration
- Registers child focusable elements in row-major reading order (`left-to-right`, `top-to-bottom`) with `focus-manager`.
- Optionally supports 2D arrow navigation between grid cells when cells are non-text cards (e.g., KPI cards or icon tiles); leaves arrows alone when focused cell is a `text-input` or `list-menu`.

## Lip Gloss Styling & Layout Rules
- Grid itself is transparent layout structure (uses `Theme` spacing constants, zero own border unless wrapped in `box-panel`).
- Uniform gutters (`GapX`, `GapY`) prevent adjacent `box-panel` borders from crowding together visually.
- Remainder pixels from integer division of `Fr` tracks are distributed deterministically (`1` extra column to the first `R` tracks) so total row width matches `totalW` with zero ragged right margin.

## Cross-Element Compatibility Notes
- **Box / Panel (`box-panel`)**: Primary child item for dashboard grids; `Grid` equalizes heights across row peers so panels align at both top and bottom edges.
- **Sparkline / Chart (`sparkline-chart`) & Progress Bar (`progress-bar`)**: Commonly arranged inside `Grid` cards for metrics views.
- **Table / Data Grid (`table-data-grid`)**: `Grid` is a *layout container* for arbitrary widgets; `Table / Data Grid` is a *data display* widget for tabular records. Do not conflate them.

## Edge Cases & Acceptance Criteria
1. **Integer remainder width**: Total rendered width of columns + gutters equals `totalW` exactly (no off-by-one whitespace gaps or overflows).
2. **Responsive reflow**: Narrowing terminal below `2 * MinCellWidth + GapX` stacks cells into 1 clean column automatically.
3. **Uneven child heights**: Shorter cells in a row stretch/pad vertically to match the tallest cell in that row.
4. **ColSpan exceeding column count**: Clamped safely to active column count on narrow viewports.
