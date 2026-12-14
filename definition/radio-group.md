---
id: radio-group
name: Radio Group
category: Input & Controls
priority: 4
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
ux_role: Mutually exclusive selection among a small visible set of choices with arrow navigation
---

# Radio Group

## Purpose & UX Intent
Lets the user pick exactly one option from a short list (`2–6` choices) where seeing all alternatives simultaneously aids decision-making (e.g., `"Output Format: (●) JSON  ( ) YAML  ( ) Table"`). Prevents tabbing through every radio button individually by treating the group as a single `Tab` stop with arrow navigation inside.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss` vertical/horizontal option layout (`JoinVertical`/`JoinHorizontal`), `bubbles/key` matching.
- **Framework Layer Adds**:
  - **Roving Focus Pattern**: The entire `Radio Group` occupies **one** `FocusID` in `focus-manager`; `↑`/`↓` (or `←`/`→` in horizontal orientation) moves between options, keeping `Tab` navigation fast across forms!
  - Support for both `Vertical` (with optional option descriptions) and `Horizontal` compact layouts.

## Behavioral & Message Contract
- **State**:
  - `ID`: string (`FocusID`)
  - `Label`: group prompt/title
  - `Options`: `[]RadioOption{ Value, Label, Description, Disabled }`
  - `SelectedIndex`: `int` (committed selection)
  - `CursorIndex`: `int` (focused candidate option; can move + select immediately, or select on `Space`/`Enter`—default: arrow moves & selects immediately for standard radio UX, skipping disabled options)
  - `Orientation`: `Vertical | Horizontal`
- **Messages**:
  - `RadioChangedMsg{ ID, Value, Index }`

## Focus & Keybind Integration
- Registers as a single `FocusID` in `focus-manager` (`CapturesText = false`).
- When focused:
  - `↑`/`k` or `←`/`h`: previous enabled option.
  - `↓`/`j` or `→`/`l`: next enabled option.
  - `Space`/`Enter`: confirms/re-emits selection (helpful when a disabled/unselected initial state exists).
  - `Tab` / `Shift+Tab`: exits group cleanly to next/previous form control.

## Lip Gloss Styling & Layout Rules
- Glyphs (fixed 3-cell width):
  - Selected: `(●)` (`Primary`/`Accent` bold) — ASCII fallback `(*)`
  - Unselected: `( )` (`Border`/`TextMuted`)
- Distinguishes **focused group** (`focus-ring` active cursor marker `›` + highlighted label) from **unfocused group** (keeps `(●)` visible in muted primary so the chosen value stays clear).
- Group `Label` renders above options in bold `Text` (or `Primary` when focused).

## Cross-Element Compatibility Notes
- **Focus Manager (`focus-manager`)**: Single tab stop prevents tedious `Tab` fatigue in forms with multiple radio options.
- **Checkbox (`checkbox`)**: Distinct parentheses `(●)` shape signals mutual exclusivity vs. `[✓]` square brackets for independent booleans.
- **Dropdown / Select (`dropdown-select`)**: Prefer `Radio Group` for `<= 5` short options; prefer `Dropdown / Select` when options exceed ~5 or screen space is tight.

## Edge Cases & Acceptance Criteria
1. **Disabled individual option**: Arrow navigation skips disabled options without getting stuck.
2. **All options disabled**: Group becomes disabled in `focus-manager` and skipped by `Tab`.
3. **Horizontal overflow**: Automatically wraps or falls back to `Vertical` if terminal width cannot fit horizontal options cleanly.
4. **Roving tab stop**: Pressing `Tab` once moves out of the entire `Radio Group` to the next widget.
