---
id: dropdown-select
name: Dropdown / Select
category: Input & Controls
priority: 5
status: draft
charm_mapping: custom_tea_model
charm_packages:
  - github.com/charmbracelet/bubbletea
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/bubbles/key
  - github.com/charmbracelet/x/ansi
dependencies:
  - event-loop
  - diff-renderer
  - theme-style-engine
  - focus-manager
  - focus-ring
  - text-input
  - list-menu
dependents: []
ux_role: Compact single-choice selector with an elevated, searchable floating option menu
---

# Dropdown / Select

## Purpose & UX Intent
Saves screen space when choosing one option from medium-to-large lists (`5–100+` items) by displaying only the currently selected value in a compact trigger field (`[ Production ▾ ]`), then opening an elevated, scrollable (and optionally filterable) popup menu when activated.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss` trigger & popup styling, `bubbles/textinput` (when filterable), and `x/ansi` overlay splicing.
- **Framework Layer Adds**:
  - **Floating Popup Layer**: Opening the dropdown composites an elevated option list above surrounding controls (via `diff-renderer`) without pushing down or reflowing form fields underneath!
  - **Edge-Aware Placement**: Drops `Below` trigger by default, flipping `Above` if near the bottom of the terminal / `status-bar`, and caps popup height with scrolling.
  - **Scoped Focus Trap**: Pushes a temporary `focus-manager` scope while open so `↑`/`↓`/`Esc`/`Enter` operate cleanly on the menu and restore focus to the trigger on close.

## Behavioral & Message Contract
- **State**:
  - `ID`: string (`FocusID` of trigger)
  - `Label`: field label
  - `Placeholder`: shown when nothing is selected (e.g., `"Select region…"`)
  - `Options`: `[]SelectOption{ Value, Label, Description, Disabled }`
  - `SelectedIndex`: `int` (`-1` if none)
  - `Open`: `bool`
  - `HighlightIndex`: `int` (tracks cursor inside popup without committing until `Enter`)
  - `Filterable`: `bool` (embeds `text-input` filter when `len(Options) > 8` or enabled)
  - `TriggerRect`: `{ X, Y, W, H }` (anchor for floating menu)
- **Messages**:
  - `SelectChangedMsg{ ID, Value, Label, Index }`

## Focus & Keybind Integration
- **Closed (Trigger Focused)**:
  - `Enter`, `Space`, or `↓` opens popup (`Open = true`), pushes `focus-manager` scope (`"select:"+id`), and sets `HighlightIndex = max(0, SelectedIndex)`.
- **Open (Popup Scope Active — Tier 2 Overlay)**:
  - `↑` / `↓` (or `k` / `j` if `!Filterable`) moves `HighlightIndex` across enabled options.
  - Typing characters filters options when `Filterable == true` (`CapturesText = true`).
  - `Enter` commits `SelectedIndex`, closes popup, pops scope, emits `SelectChangedMsg`.
  - `Esc` or outside mouse click cancels without changing `SelectedIndex`, closes popup, and restores focus to trigger.

## Lip Gloss Styling & Layout Rules
- **Trigger**: Fixed 1-line bordered/pill box (`[ Selected Label  ▾ ]` closed, `[ Selected Label  ▴ ]` open) styled via `focus-ring`.
- **Popup Menu**: `SurfaceElevated` background, `BorderFocused` rounded frame, width `>= TriggerWidth` (clamped to terminal width), max visible rows `min(len(Options), 8)` with scroll indicators `↑`/`↓` or scrollbar when longer.
- Selection highlight matches `list-menu` (`focus-ring.SelectionStyle`).

## Cross-Element Compatibility Notes
- **Event Loop (`event-loop`) & Diff Renderer (`diff-renderer`)**: Open popup registers as an overlay layer above base screens and `modal-dialog` bodies, composited via `x/ansi` splicing so background form rows stay stationary.
- **Focus Manager (`focus-manager`)**: Uses `PushScope`/`PopScope` just like `modal-dialog` so `Tab` doesn't leak behind the open menu.
- **Text Input (`text-input`) & List / Menu (`list-menu`)**: Reuses filter input and scrollable row selection conventions.

## Edge Cases & Acceptance Criteria
1. **Trigger near bottom of terminal**: Popup flips upwards above the trigger instead of clipping behind `status-bar`.
2. **Cancel restores value**: Moving cursor in popup and pressing `Esc` leaves original `SelectedIndex` untouched.
3. **Inside a `modal-dialog`**: Opening a `Dropdown / Select` inside a modal pushes a nested scope and floats above the modal cleanly; closing returns focus to the trigger inside the modal.
4. **Long option labels**: Trigger truncates selected label with `…` keeping the `▾` indicator visible; popup can expand slightly wider (within terminal bounds) to show full option text.
