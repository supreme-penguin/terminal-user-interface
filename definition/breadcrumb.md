---
id: breadcrumb
name: Breadcrumb
category: Navigation & Feedback
priority: 5
status: draft
charm_mapping: lipgloss_layout
charm_packages:
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/x/ansi
dependencies:
  - theme-style-engine
dependents: []
ux_role: Clear spatial location trail and quick backtracking in nested views or hierarchies
---

# Breadcrumb

## Purpose & UX Intent
Shows the user's current path inside multi-level screens, nested folders, or tree views (e.g., `Home › Settings › Keybindings`), preventing disorientation when drilling down and optionally enabling one-click or keyboard backtracking.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss.Style` segment styling, `lipgloss.JoinHorizontal`, and `x/ansi` width measurement.
- **Framework Layer Adds**:
  - **Smart Middle/Head Ellipsis Truncation**: When a path exceeds its allocated width (e.g., inside `header-title-bar`), preserves the **root** and the **current (last) segment** while collapsing middle ancestors into `…` (`Home › … › Detail`) rather than awkwardly cutting off the current page title on the right!
  - **Optional Interactive Back-Jump**: Records hit rectangles for mouse clicks on ancestor segments and optionally exposes keyboard jump actions.

## Behavioral & Message Contract
- **State**:
  - `Segments`: `[]BreadcrumbItem{ ID, Label, Route/Data }`
  - `Separator`: string (default `" › "` or `" / "`)
  - `MaxWidth`: `int`
  - `Interactive`: `bool` (whether ancestor segments respond to mouse click)
- **Messages**:
  - `BreadcrumbNavigateMsg{ TargetID, Index }` (emitted when an ancestor segment is clicked).
- **Operations**:
  - `SetPath(segments)` / `Push(segment)` / `Pop()`
  - `SetWidth(w int)`
  - `View() string`: Single-line rendered trail guaranteed `<= MaxWidth`.

## Focus & Keybind Integration
- By default, **non-focusable** display element inside `header-title-bar` so it never slows down `Tab` navigation through workspace controls (users navigate back via `esc`/`backspace` or clicking an ancestor).
- If explicitly placed as an interactive bar, supports mouse click hit-testing on ancestor segments.

## Lip Gloss Styling & Layout Rules
- Ancestor segments: `TextMuted` (hover/clickable emphasis if mouse-hovered).
- Separators: `BorderSubtle` / `TextMuted`.
- Active (final) segment: `Text` + `Bold(true)` (or `Primary` accent) so current location stands out clearly from ancestors.
- Guaranteed single-line (`Height = 1`).

## Cross-Element Compatibility Notes
- **Header / Title Bar (`header-title-bar`)**: Primary host slot; passes remaining header width into `Breadcrumb.SetWidth`.
- **Tree View (`tree-view`)**: Can sync `Breadcrumb` path with the selected node's ancestor chain.
- **Tabs (`tabs`) & Event Loop (`event-loop`)**: Screen transitions push/pop breadcrumb segments cleanly alongside route changes.

## Edge Cases & Acceptance Criteria
1. **Deep path in narrow header**: `A › B › C › D › Current` gracefully collapses to `A › … › Current` (or `… › Current` on ultra-narrow widths) without wrapping.
2. **Single segment**: Renders just the current label with no trailing or leading separator.
3. **Empty path**: Renders empty string cleanly without stray separators.
4. **Wide Unicode segment names**: Truncates by display cell width (`x/ansi`), never splitting multi-byte runes.
