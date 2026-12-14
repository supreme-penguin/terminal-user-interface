---
id: theme-style-engine
name: Theme / Style Engine
category: Core Architecture & Utilities
priority: 3
status: draft
charm_mapping: lipgloss_layout
charm_packages:
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/bubbles/progress
  - github.com/charmbracelet/bubbles/spinner
dependencies:
  - terminal-backend
dependents:
  - focus-ring
  - box-panel
  - header-title-bar
  - status-bar
  - modal-dialog
  - scrollable-area
  - tabs
  - split-pane
  - grid
  - keybind-hints
  - toast-notification
  - command-palette
  - breadcrumb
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
  - markdown-rich-text
  - tree-view
  - sparkline-chart
ux_role: Cohesive visual hierarchy, light/dark adaptability, semantic color feedback, and consistent spacing
---

# Theme / Style Engine

## Purpose & UX Intent
Provides the single source of truth for colors, typography attributes, borders, spacing scale, and semantic component styles (extending `internal/ui/styles.go`). Ensures the entire TUI feels intentional, legible on both light and dark terminals, accessible without relying solely on color, and free of ad-hoc color literals in views.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss.Style`, `lipgloss.AdaptiveColor`, built-in `lipgloss.Border` presets (`RoundedBorder`, `NormalBorder`, `ThickBorder`, `DoubleBorder`, `HiddenBorder`), and style inheritance (`Inherit`, `Copy`).
- **Framework Layer Adds**:
  - A **Theme struct** containing:
    1. **Semantic Color Tokens** (`AdaptiveColor`):
       - `Primary`, `Accent`
       - `Text`, `TextMuted`, `TextInverse`
       - `Surface`, `SurfaceSubtle`, `SurfaceElevated` (for modals/tooltips/popups)
       - `Border`, `BorderFocused`, `BorderSubtle`
       - `Success`, `Warning`, `Danger`, `Info`
    2. **Spacing & Radius Scale**: Standard padding units (`SpaceXS=0`, `SpaceSM=1`, `SpaceMD=2`) and consistent border style (`RoundedBorder` default for panels/modals, `NormalBorder` for compact controls/tables).
    3. **Component Style Presets** derived from tokens (Header, StatusBar, Box, BoxFocused, Input, Button, Badge/Pill, Toast variants, Table header/row/selected, Markdown headings/code).
  - **Degraded Capability Rules**: On `ASCII` or `16-color` profiles (reported by `terminal-backend`), automatically pair semantic states with structural cues (bold, underline, reverse video, or distinct glyphs like `✓`, `!`, `×`, `›`) so meaning never depends purely on RGB tint.

## Behavioral & Message Contract
- Exposed as a read-only/injectable `Theme` value passed down or accessed cleanly across `internal/ui` (replacing flat package-only globals when supporting theme switching).
- **Optional Dynamic Theme Switching**: Supports a `ThemeChangedMsg` (e.g., toggling presets from `command-palette` or settings) that re-derives component styles (`bubbles/help`, `bubbles/list`, `bubbles/table`, `bubbles/progress`) cleanly on the next `Update`/`View`.

## Focus & Keybind Integration
- Works directly with `focus-ring` to define exact token transitions for `Unfocused`, `Focused`, `FocusWithin`, and `Disabled` states.
- Supplies consistent styling for `keybind-hints` (`Key` foreground vs. `Desc` muted foreground vs. `Separator`).

## Lip Gloss Styling & Layout Rules
- **No Hard-Coded Colors in Components**: Widgets must reference semantic tokens (e.g., `theme.Colors.Danger`, `theme.Styles.SurfaceElevated`) rather than raw hex strings.
- **Invariant Frame Geometry**: `Border` and `BorderFocused` must share identical `1`-cell edge thickness so switching styles on focus never alters `GetFrameSize()`.
- **Consistent Elevation Contrast**: Floating layers (`modal-dialog`, `command-palette`, `tooltip`, `dropdown-select` menu, `toast-notification`) use `SurfaceElevated` + distinct border tint + optional drop-gutter spacing to visually separate from underlying `Box / Panel` layers.

## Cross-Element Compatibility Notes
- **Terminal Backend (`terminal-backend`)**: Supplies `AdaptiveColor` polarity and `colorprofile` capability; ensures readable contrast in both dark and light terminals.
- **Focus Ring / Highlight (`focus-ring`)**: Consumes `BorderFocused`, `Primary`, `Accent`, `TextInverse`, and `TextMuted` tokens to style focus across bordered and inline widgets.
- **All Widgets & Containers**: Derive padding, borders, disabled dimming, error states (`Danger`), and active selections (`Accent`/`Primary`) from `Theme`.

## Edge Cases & Acceptance Criteria
1. **Light & dark terminal contrast**: Every semantic token uses `lipgloss.AdaptiveColor` with legible contrast in both modes.
2. **Monochrome / `NO_COLOR` fallback**: Disabled, Focused, Selected, Warning, and Danger states remain visually distinguishable via weight (`Bold`, `Faint`, `Reverse`, `Underline`) and prefixes/icons.
3. **Zero layout shift between states**: Focused, Error, and Disabled style variants preserve identical `Width`/`Height` frame sizes.
4. **Centralized control**: Changing `Primary` or border preset in `Theme` updates all 34 components uniformly without per-widget edits.
