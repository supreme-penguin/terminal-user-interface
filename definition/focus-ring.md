---
id: focus-ring
name: Focus Ring / Highlight
category: Navigation & Feedback
priority: 2
status: draft
charm_mapping: lipgloss_layout
charm_packages:
  - github.com/charmbracelet/lipgloss
dependencies:
  - focus-manager
  - theme-style-engine
dependents:
  - box-panel
  - tabs
  - split-pane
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
ux_role: Unmistakable visual attention cues with zero layout shift across all terminal profiles
---

# Focus Ring / Highlight

## Purpose & UX Intent
Gives the user immediate, unmistakable visual confirmation of **where they are** on screen—distinguishing the active widget (`Focused`), the section containing it (`FocusWithin`), passive controls (`Unfocused`), and unavailable controls (`Disabled`). Designed so focus feels crisp and calm rather than visually noisy or jumpy.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss.Style` attributes (`BorderForeground`, `Foreground`, `Background`, `Bold`, `Underline`, `Reverse`, `Faint`) and border character sets (`RoundedBorder`, `NormalBorder`, `ThickBorder`, `DoubleBorder`).
- **Framework Layer Adds**:
  - Unified `FocusState` styling resolver mapping `(ElementKind, FocusState, Theme) -> ResolvedVisual` across:
    1. **Bordered containers** (`box-panel`, `split-pane`, `text-area`, `scrollable-area`): upgrades border color (`Border` → `BorderFocused`) and optionally border glyph style (`RoundedBorder` → `ThickBorder` or `DoubleBorder`, both 1-cell wide) + title highlight.
    2. **Inline controls** (`button`, `checkbox`, `radio-group`, `slider`, `tabs`): applies accent foreground/background pill, bold label, or bracket/caret indicator (`›` / `[ ]` vs `▸` / `【 】`) without altering character width.
    3. **Row/Item selections** (`list-menu`, `table-data-grid`, `tree-view`): differentiates **selected-while-focused** (`Accent` + bold + marker) from **selected-while-unfocused** (muted subtle highlight) so users know whether arrow keys will move that list right now.

## Behavioral & Message Contract
- **Focus States** (matching `focus-manager`):
  - `Unfocused`: Default resting token colors (`Border`, `Text`).
  - `Focused`: High-contrast active highlight (`BorderFocused` / `Primary` / `Accent` + bold).
  - `FocusWithin`: Subtle intermediate cue on parent containers (e.g., `Primary` border tint without bright title/cursor emphasis), clarifying active region without competing with the focused child widget.
  - `Disabled`: Dimmed (`TextMuted` + `Faint`), no interactive cursor or accent tint.
- **Helper Operations**:
  - `ApplyContainerFocus(baseStyle, state, theme) lipgloss.Style`
  - `ApplyInlineFocus(label, state, theme) string`
  - `SelectionStyle(isSelected, isListFocused, theme) lipgloss.Style`

## Focus & Keybind Integration
- Queries `focus-manager.StateOf(id)` during `View()` rendering—never caches stale focus booleans inside child views unless synchronized via `FocusChangedMsg`.
- Ensures at most **one** leaf widget renders `Focused` inside the active scope; background elements behind an open `modal-dialog` or `command-palette` render `Unfocused` (or dimmed) while the overlay is open.

## Lip Gloss Styling & Layout Rules
- **Zero-Reflow Guarantee**: Switching between `Unfocused`, `Focused`, and `FocusWithin` must **never** change `lipgloss.Style.GetFrameSize()` (e.g., never add a border or extra padding cell only when focused; reserve the space in `Unfocused` or change color/glyph only).
- **Degraded Terminal Safety**:
  - On 16-color / `NO_COLOR` profiles, `Focused` must still stand out via `Bold(true)` + `Reverse(true)` or distinct indicator prefix (`›` vs space) so color blindness or monochrome SSH sessions remain usable.

## Cross-Element Compatibility Notes
- **Focus Manager (`focus-manager`)**: Single source of truth for `FocusState`.
- **Theme / Style Engine (`theme-style-engine`)**: Provides `Border`, `BorderFocused`, `Primary`, `Accent`, `TextMuted`, `SurfaceElevated`.
- **Box / Panel (`box-panel`)**: Uses `ApplyContainerFocus` for bordered panels and `FocusWithin` when nested children are focused.
- **Modal / Dialog (`modal-dialog`)**: While a modal scope is active, elements outside the modal scope must render as `Unfocused` (never competing visually with the modal's active ring).
- **Text Input / Text Area**: Combines `FocusRing` border/label emphasis with `bubbles` cursor visibility (cursor shown only when `Focused`).

## Edge Cases & Acceptance Criteria
1. **Zero layout shift**: `lipgloss.Width` and `lipgloss.Height` of any rendered widget are identical in `Unfocused`, `Focused`, and `FocusWithin` states.
2. **Focused vs. Selected clarity**: In a split-pane with two lists, the inactive list keeps its highlighted row in a muted "inactive selection" style while only the active list shows the bright `Focused` ring.
3. **Overlay dimming**: Opening a `modal-dialog` suppresses `Focused` appearance on underlying screen widgets.
4. **Monochrome readability**: Focused controls remain clearly identifiable with `NO_COLOR=1`.

## Implementation Decisions (as built)
These win where they differ from the draft above. Code: `fieldRow` (`focus.go`), `listMenu.view` (`list.go`), `button.view` (`button.go`).

1. Every focused control differs by a character as well as color: `›` before a field or list row, `[›Label‹]` instead of `[ Label ]` for a button.
2. Focus never changes the width.
3. A field with focus also has its label in the accent color. A list without focus keeps its `›` but loses the accent color.
4. Behind a dialog all color is removed, so only the dialog shows focus. Containers do not show focus-within.
