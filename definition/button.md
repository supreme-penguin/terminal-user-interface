---
id: button
name: Button
category: Input & Controls
priority: 1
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
  - spinner
dependents:
  - modal-dialog
ux_role: Clear, tactile action trigger with unmistakable primary/secondary/destructive hierarchy
---

# Button

## Purpose & UX Intent
Provides a crisp, clickable and keyboard-triggerable action button (e.g., `[ Save ]`, `[ Cancel ]`, `[ Delete ]`). Distinguishes primary call-to-action, quiet secondary actions, and dangerous actions immediately through visual weight while keeping focus states unmistakable and layout dimensions fixed.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss.Style` pill/button styling, `tea.KeyMsg` (`enter` / `space`), `tea.MouseMsg` (click hit-testing), and `bubbles/key.Binding`.
- **Framework Layer Adds**:
  - Standardized `ButtonVariant` (`Primary | Secondary | Danger | Ghost`) and `ButtonState` (`Normal | Focused | Pressed | Disabled | Loading`).
  - Optional inline `spinner` / loading label (`"Saving…"`) that prevents double-submission while an async `tea.Cmd` is in flight.
  - Exact hit-rect registration so clicking a button with the mouse focuses and triggers it cleanly.

## Behavioral & Message Contract
- **State**:
  - `ID`: string (`FocusID` in `focus-manager`)
  - `Label`: string
  - `Variant`: `Primary | Secondary | Danger | Ghost`
  - `Disabled`: `bool`
  - `Loading`: `bool`
  - `Bounds`: `{ X, Y, W, H }` (updated on layout for mouse hit-testing)
- **Messages**:
  - Emits `ButtonPressedMsg{ ID }` (or configured `tea.Cmd` action) on `enter`, `space`, or mouse left-click release inside `Bounds`.
- **Operations**:
  - `SetDisabled(bool)` / `SetLoading(bool)` / `KeyBindings() []key.Binding` (`enter/space activate`).

## Focus & Keybind Integration
- Registers with `focus-manager` (`CapturesText = false`, so `q` and `?` continue to work normally while a button is focused unless inside a modal).
- `Disabled` buttons are marked `SetEnabled(false)` in `focus-manager` so `Tab` skips over them cleanly.
- Inside `modal-dialog` footers, `←/→` may optionally cycle sibling buttons alongside `Tab`/`Shift+Tab`.

## Lip Gloss Styling & Layout Rules
- **Variants (`Theme` tokens)**:
  - `Primary`: `Primary` fill + `TextInverse` bold (accented/reversed or bracketed `▸ Label ◂` when `Focused`).
  - `Secondary`: `SurfaceSubtle` fill + `Text` (highlights border/text on `Focused`).
  - `Danger`: `Danger` accent/fill + `TextInverse` (highlights distinctly on `Focused`).
  - `Ghost`: Transparent background + `TextMuted` (becomes `Text` underlined/highlighted on `Focused`).
- **Zero-Reflow Focus**: Brackets/padding (`[ Label ]` or ` Label `) keep identical character width across `Unfocused`, `Focused`, and `Disabled` states (`focus-ring`).

## Cross-Element Compatibility Notes
- **Modal / Dialog (`modal-dialog`)**: Uses `Button` rows for `Confirm` / `Cancel` / `Alert` actions.
- **Spinner (`spinner`)**: Can replace or prefix `Label` while `Loading == true`.
- **Tooltip (`tooltip`)**: Explains why a `Disabled` button cannot currently be clicked (when hovered).

## Edge Cases & Acceptance Criteria
1. **Double-trigger prevention**: When `Loading == true` or `Disabled == true`, `enter`, `space`, and clicks are ignored.
2. **Narrow container**: Truncates long labels gracefully with `…` rather than wrapping a button across two lines.
3. **Zero layout shift**: Focusing or disabling a button preserves exact cell width and height.
4. **Monochrome terminals**: Focused button remains clearly distinguishable from unfocused buttons using bold/reverse/brackets.

## Implementation Decisions (as built)
These win where they differ from the draft above. Code: `internal/ui/button.go`.

1. One line: `[ Label ]`, or `[›Label‹]` in bold on a colored background with focus. Dangerous actions use a red background.
2. `enter` presses the focused button. Each action also has its own key.
3. Used for Cancel and Confirm in dialogs, and Connect or Disconnect on the Dashboard.
4. There is no loading or disabled state and no mouse click. A button that cannot act is not shown.
