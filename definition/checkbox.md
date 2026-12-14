---
id: checkbox
name: Checkbox
category: Input & Controls
priority: 3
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
ux_role: Fast, unmistakable boolean or multi-select toggling via keyboard and mouse
---

# Checkbox

## Purpose & UX Intent
Allows the user to toggle a binary setting (`true`/`false`) or select multiple items independently from a list of options, with clear checked/unchecked/indeterminate glyphs and optional helper descriptions.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss.Style` rendering, `bubbles/key.Binding`, and `tea.MouseMsg` click support.
- **Framework Layer Adds**:
  - Clean single-checkbox and multi-checkbox group ergonomics (`[x]` / `[✓]` / `[ ]` / `[-]`).
  - Clear focus ring around the box/label (`focus-ring`) that never shifts character width when toggled.
  - Mouse click hit-testing across the full row (glyph + label), matching modern UI ergonomics.

## Behavioral & Message Contract
- **State**:
  - `ID`: string (`FocusID`)
  - `Label`: string
  - `Description`: optional muted sub-label
  - `Checked`: `bool`
  - `Indeterminate`: `bool` (optional tri-state for "select all" parent headers)
  - `Disabled`: `bool`
- **Messages**:
  - `CheckboxChangedMsg{ ID, Checked }`
- **Operations**:
  - `Toggle()` (if `!Disabled`, clears `Indeterminate` and flips `Checked`)
  - `SetChecked(bool)`

## Focus & Keybind Integration
- Registers in `focus-manager` (`CapturesText = false`).
- When focused:
  - `Space` or `Enter` toggles `Checked` and emits `CheckboxChangedMsg`.
- Mouse left-click inside row bounds focuses and toggles (if enabled).
- Supplies `space toggle` to `keybind-hints` when focused.

## Lip Gloss Styling & Layout Rules
- Glyphs (fixed 3-cell width so toggling never shifts label alignment):
  - Unchecked: `[ ]` (`Border` / `TextMuted`)
  - Checked: `[✓]` (`Primary` / `Success` bold) — ASCII fallback `[x]` on non-Unicode terminals
  - Indeterminate: `[-]` (`Accent`)
- `Focused` state (`focus-ring`): Prefixes `› ` (reserving `  ` space when unfocused) or highlights box + label in `Accent`/`Primary` bold without shifting column offset.
- `Disabled` state: Both glyph and label rendered in `TextMuted` + `Faint`.

## Cross-Element Compatibility Notes
- **Focus Manager (`focus-manager`)**: Participates in standard `Tab`/`Shift+Tab` order; skipped if `Disabled`.
- **Radio Group (`radio-group`)**: Visually distinct (`[✓]` square brackets for multi/boolean vs. `(●)` parentheses for mutually exclusive `Radio Group`).
- **Scrollable Area (`scrollable-area`)**: When inside a long scrollable settings form, wraps cleanly without exceeding `innerWidth`.

## Edge Cases & Acceptance Criteria
1. **Fixed glyph width**: `[ ]`, `[✓]`, and `[-]` occupy identical display width so labels stay aligned vertically.
2. **Disabled checkbox**: Skipped by `Tab` navigation and ignores `Space`/`Enter`/clicks.
3. **Long label**: Wraps or truncates cleanly to allocated `width` while keeping the `[ ]` box pinned on the first line.
4. **ASCII fallback**: Works cleanly with `[x]` when Unicode glyphs are unavailable.
