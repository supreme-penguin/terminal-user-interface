---
id: tooltip
name: Tooltip
category: Navigation & Feedback
priority: 6
status: draft
charm_mapping: custom_tea_model
charm_packages:
  - github.com/charmbracelet/bubbletea
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/x/ansi
dependencies:
  - event-loop
  - diff-renderer
  - theme-style-engine
  - focus-manager
dependents: []
ux_role: Quiet, non-intrusive contextual help on hover or focused pause without cluttering screens
---

# Tooltip

## Purpose & UX Intent
Provides concise, just-in-time explanation for terse controls, icons, truncated labels, or validation rules—visible only when requested (mouse hover, brief dwell on a focused control, or `?`/`F1` micro-help), keeping the primary interface calm and uncluttered.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `tea.Tick` for hover/focus dwell delay, `tea.MouseMsg` (`MouseActionMotion` when enabled) for pointer coordinates, `lipgloss.Style` floating micro-card, and `x/ansi` overlay compositing.
- **Framework Layer Adds**:
  - **Viewport-Aware Anchor Flipping**: Automatically positions relative to target widget `(x, y, w, h)` — preferring `Above` or `Below`, and flipping to the opposite side or clamping horizontally if near terminal edges so tooltips never clip off-screen.
  - **Dwell Delay & Instant Dismiss**: Waits briefly (e.g., `400ms` on focus/hover or immediate on explicit help key) before appearing, and disappears immediately on any key press, scroll, or focus blur.

## Behavioral & Message Contract
- **State**:
  - `TargetID`: `string`
  - `Text`: `string` (short 1–2 line hint, optional shortcut tag)
  - `AnchorRect`: `{ X, Y, W, H }`
  - `Visible`: `bool`
  - `PendingToken`: `int` (cancels stale `tea.Tick` timers when focus/mouse moves away before dwell completes)
- **Messages**:
  - `ShowTooltipTickMsg{ TargetID, Token }`
  - Responds to `FocusChangedMsg` (from `focus-manager`) and `tea.MouseMsg` (hover hit-test).

## Focus & Keybind Integration
- **Purely passive**: Never registers in `focus-manager`, never captures keys or mouse clicks, and never blocks `Modal / Dialog` or `Dropdown / Select` interactions.
- Automatically hides whenever `FocusChangedMsg` fires, a `Modal / Dialog` or `Command Palette` opens, or the user begins typing.

## Lip Gloss Styling & Layout Rules
- Compact `SurfaceElevated` background, `BorderSubtle` rounded or 1-line compact pill border, `Text` foreground, max width `36` cells, padding `[0, 1]`.
- Rendered in `diff-renderer` overlay pass **above** base panels and **below** `toast-notification` / `command-palette`.

## Cross-Element Compatibility Notes
- **Focus Manager (`focus-manager`)**: Listens to `FocusChangedMsg` to schedule or clear focus-driven tooltips.
- **Scrollable Area (`scrollable-area`)**: Any scroll event hides active tooltips immediately so a tooltip never floats detached from its scrolled target.
- **Dropdown / Select (`dropdown-select`) & Modal / Dialog (`modal-dialog`)**: Opening an overlay clears any active background tooltip.
- **Keybind Hints (`keybind-hints`)**: `Keybind Hints` communicates *shortcuts*; `Tooltip` communicates *meaning/explanation* (e.g., why a button is disabled).

## Edge Cases & Acceptance Criteria
1. **Target near top/right terminal edge**: Tooltip flips from `Above` → `Below` and shifts left to stay 100% inside `(0..width, 0..height)`.
2. **Rapid `Tab` cycling**: Moving focus before the dwell timer expires increments `PendingToken` so stale tooltips never flash briefly.
3. **Disabled control explanation**: Hovering/navigating near or inspecting a disabled control's hint explains *why* it is disabled cleanly.
4. **Zero layout impact**: Showing or hiding a tooltip never shifts any underlying widget coordinates.
