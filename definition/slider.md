---
id: slider
name: Slider
category: Input & Controls
priority: 7
status: draft
charm_mapping: custom_tea_model
charm_packages:
  - github.com/charmbracelet/bubbletea
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/bubbles/key
dependencies:
  - event-loop
  - theme-style-engine
  - focus-manager
  - focus-ring
dependents: []
ux_role: Tactile numeric range adjustment with live value feedback and fine/coarse stepping
---

# Slider

## Purpose & UX Intent
Provides an intuitive, responsive horizontal control for adjusting bounded numeric values (e.g., volume, opacity, timeout seconds, concurrency count) using `←`/`→` keys or mouse clicks along a clean track (`━━━━━━●──── 60%`), with both fine and coarse step increments.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss.Style` track/thumb coloring, `bubbles/key.Binding`, and `tea.MouseMsg` click/drag coordinates.
- **Framework Layer Adds**:
  - **Value-to-Cell Mapping**: Accurately maps `[Min, Max]` stepped by `Step` onto `trackWidth` terminal cells, and reverses mouse X coordinates back to snapped `Step` values.
  - **Coarse vs. Fine Stepping**: Normal `←`/`→` adjusts by `Step`; `Shift+←`/`Shift+→` (or `pgdn`/`pgup`) jumps by `LargeStep` (e.g., `10%` of range).

## Behavioral & Message Contract
- **State**:
  - `ID`: string (`FocusID`)
  - `Label`: string
  - `Min`, `Max`, `Step`, `LargeStep`: `float64` (or `int`)
  - `Value`: `float64`
  - `Unit`: string (e.g., `"%"`, `"ms"`, `""`)
  - `TrackWidth`: int
  - `Disabled`: `bool`
- **Messages**:
  - `SliderChangedMsg{ ID, Value }`
- **Operations**:
  - `SetValue(v)` (clamped to `[Min, Max]` and snapped to nearest `Step`)
  - `Increment(coarse bool)` / `Decrement(coarse bool)`

## Focus & Keybind Integration
- Registers with `focus-manager` (`CapturesText = false`).
- When focused:
  - `←` / `h` / `-` → decrement by `Step`
  - `→` / `l` / `+` → increment by `Step`
  - `Shift+←` / `Shift+→` (or `pgdn`/`pgup`) → coarse step
  - `Home` / `End` → jump to `Min` / `Max`
- Mouse click or drag along track X positions sets `Value` proportionally and focuses the slider.
- Supplies `←/→ adjust` to `keybind-hints` when focused.

## Lip Gloss Styling & Layout Rules
- Layout: `Label` + `[Track: filled ━ + thumb ● + empty ─]` + `Value+Unit` readout (`" 65%"`) right-aligned with fixed-width numeric padding so changing `9%` → `100%` never wiggles the track width!
- Filled track + thumb: `Primary` (resting) → `Accent` bold (when `Focused` via `focus-ring`).
- Unfilled track: `BorderSubtle` (`─` or `━` faint).
- ASCII fallback: `====O----` when Unicode glyphs are unsupported.

## Cross-Element Compatibility Notes
- **Focus Manager (`focus-manager`)**: Uses `Tab`/`Shift+Tab` to enter/exit; arrows stay local to the slider while focused.
- **Scrollable Area (`scrollable-area`)**: When a slider is focused inside a `Scrollable Area`, `←`/`→` belong to the slider, not horizontal scroll.
- **Progress Bar (`progress-bar`)**: Shares visual track vocabulary (`━` / `─`), but `Slider` includes an interactive thumb (`●`) and numeric input affordance while `Progress Bar` is read-only.

## Edge Cases & Acceptance Criteria
1. **Fixed readout width**: Value label reserves width for `Max` digits + `Unit` so dragging from `0` to `100` never shifts the track.
2. **Rounding/floating-point drift**: Stepping `0.1` ten times snaps cleanly to exact `Step` multiples (`1.0`, not `0.9999999999`).
3. **Narrow track (`TrackWidth < 6`)**: Gracefully switches to compact numeric stepper `< 65% >` if terminal width cannot draw a readable track.
4. **Disabled slider**: Dimmed track/thumb, skipped in `Tab` order, ignores keys and mouse clicks.
