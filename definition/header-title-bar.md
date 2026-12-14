---
id: header-title-bar
name: Header / Title Bar
category: Layout & Containers
priority: 1
status: draft
charm_mapping: lipgloss_layout
charm_packages:
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/x/ansi
dependencies:
  - theme-style-engine
  - event-loop
dependents: []
ux_role: Persistent spatial orientation, active context branding, and top-level status glanceability
---

# Header / Title Bar

## Purpose & UX Intent
Anchors the top edge of the screen with immediate orientation: what app the user is in, which view or context is active, and any lightweight global status (e.g., active spinner or connection badge). Keeps vertical footprint compact (typically 1–2 rows) so primary content gets maximum screen real estate.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss.Style` background pills/bars, `lipgloss.JoinHorizontal`, `lipgloss.PlaceHorizontal`, and `x/ansi.Truncate`.
- **Framework Layer Adds**:
  - **Three-Slot Responsive Layout**: `[Left: App Name / Context Badge]` + `[Center/Grow: Breadcrumb or View Title]` + `[Right: Optional Status / Spinner / Version Pill]`.
  - **Height Reporting**: Exposes exact rendered row height (`Height() int`) to `event-loop` so the workspace area receives `totalHeight - headerHeight - statusBarHeight`.

## Behavioral & Message Contract
- **Configuration / Props**:
  - `AppTitle`: Primary brand/app label (e.g., `"Terminal User Interface"`).
  - `ContextSlot`: Optional string or embedded `breadcrumb` output showing current screen/path.
  - `RightSlot`: Optional compact status indicator (e.g., `spinner` + `"Syncing…"` or environment badge).
  - `Width`: Current terminal width from `tea.WindowSizeMsg`.
- **Operations**:
  - `SetWidth(w int)`
  - `View() string`: Always outputs exact `Width` columns and fixed height (`1` row standard, or `2` rows if a subtle bottom divider rule is enabled).

## Focus & Keybind Integration
- Non-focusable chrome (`focus-manager` does not include it in `Tab` order), keeping navigation fast and focused on workspace controls.
- If `tabs` or clickable `breadcrumb` segments live near the top, they live in their own sub-row or slot and manage their own focus/mouse regions cleanly without shifting `Header / Title Bar` height.

## Lip Gloss Styling & Layout Rules
- Uses `Theme` tokens: `Primary` background pill + `TextInverse` bold text for app badge (matching `styles.Title` in `internal/ui/styles.go`), `SurfaceSubtle` or clean full-width bar background, and `TextMuted` for secondary metadata.
- **Overflow / Narrow Terminal Priority**:
  1. Keep `AppTitle` (truncated only below 24 cols).
  2. Truncate `ContextSlot` middle/left via `breadcrumb` rules when space tightens.
  3. Drop `RightSlot` gracefully if remaining width `< 12` cols rather than wrapping onto a second line.

## Cross-Element Compatibility Notes
- **Event Loop (`event-loop`)**: Subtracts `Header.Height()` from `tea.WindowSizeMsg.Height` before sizing the main body.
- **Breadcrumb (`breadcrumb`)**: Commonly renders inside the `Header / Title Bar` context slot.
- **Spinner (`spinner`)**: Can render inline in `RightSlot` for global background activity without stealing workspace space.
- **Status Bar (`status-bar`)**: Mirrors `Header / Title Bar` as the bottom anchor; neither should duplicate the same information.

## Edge Cases & Acceptance Criteria
1. **Single-line guarantee**: Never wraps onto extra lines even on narrow terminals (`width = 20`), preventing vertical layout shift.
2. **Exact width fill**: Spans full `width` consistently so background color or divider runs cleanly edge-to-edge.
3. **Overlay safety**: Renders beneath `modal-dialog`, `command-palette`, and `toast-notification` layers during `diff-renderer` compositing.
