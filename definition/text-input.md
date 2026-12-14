---
id: text-input
name: Text Input
category: Input & Controls
priority: 2
status: draft
charm_mapping: wraps_bubbles
charm_packages:
  - github.com/charmbracelet/bubbles/textinput
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/bubbles/key
dependencies:
  - event-loop
  - theme-style-engine
  - focus-manager
  - focus-ring
dependents:
  - command-palette
  - dropdown-select
ux_role: Responsive single-line text entry with clear labels, placeholders, and inline validation
---

# Text Input

## Purpose & UX Intent
Provides polished single-line text editing (names, search filters, URLs, passwords) with clear field labels, subtle placeholders, masked echo support, and calm inline error messages—while protecting the user from accidentally triggering global single-letter shortcuts like `q` or `?` while typing.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `bubbles/textinput.Model` (cursor movement, horizontal scrolling for long text, `EchoPassword` masking, `Placeholder`, `CharLimit`, `Validate` func, `Suggestions` autocomplete, `Focus()`/`Blur()`).
- **Framework Layer Adds**:
  - **Structured Field Chrome**: Combines `Label` (above or left) + bordered/underlined input box + inline `ErrorText` / `HelperText` line (with reserved or predictable height) + optional right-side clear/count badge.
  - **Focus Manager Sync & Text Capture**: Registers with `CapturesText = true` so `event-loop` Tier 3 routes all printable runes directly to the input and suppresses single-key globals (`q`, `?`, `j`, `k`).
  - **Consistent Validation UX**: Displays validation errors only after touch/blur or submit (not angrily on an untouched empty field!).

## Behavioral & Message Contract
- **State**:
  - `ID`: string (`FocusID`)
  - `Model`: `bubbles/textinput.Model`
  - `Label`: string
  - `Required`: `bool`
  - `Error`: string (explicit validation feedback)
  - `Dirty` / `Touched`: `bool`
  - `Width`: int (outer field width; inner `textinput.Width` accounts for prompt + borders + padding)
- **Messages**:
  - `TextChangedMsg{ ID, Value }` (emitted when value changes)
  - `TextSubmittedMsg{ ID, Value }` (emitted on `enter` when valid, or triggers validation display if invalid)
- **Focus Lifecycle**:
  - On `FocusGainedMsg{ID}` → calls `Model.Focus()` + `textinput.Blink`.
  - On `FocusLostMsg{ID}` → calls `Model.Blur()`, sets `Touched = true`, runs validation.

## Focus & Keybind Integration
- `CapturesText = true` when focused: `q`, `?`, `space`, `j`, `k`, `backspace`, `←`, `→` all belong to `bubbles/textinput`.
- `Tab` / `Shift+Tab` still move focus via `focus-manager` (`event-loop` checks `Tab` before or alongside text capture so users are never trapped inside a single-line input).
- `Esc`: Optional blur/clear-search escape hatch (inside forms, blurs or reverts; inside `command-palette`, closes palette).

## Lip Gloss Styling & Layout Rules
- Border/underline switches via `focus-ring`: `Border` (resting) → `BorderFocused` (active) → `Danger` (when `Error != ""`), keeping identical 1-cell border thickness.
- `PlaceholderStyle` and `PromptStyle` mapped to `Theme.Colors.TextMuted` and `Theme.Colors.Primary`.
- Error line rendered in `Theme.Colors.Danger` (`! Error message`) truncated cleanly to `Width`.

## Cross-Element Compatibility Notes
- **Event Loop (`event-loop`)**: Respects `CapturesText = true` so typing never quits the app or opens `?` help.
- **Focus Manager (`focus-manager`)**: Synchronizes `bubbles/textinput` `.Focus()` / `.Blur()` cursor blinking on `FocusChangedMsg`.
- **Command Palette (`command-palette`) & Dropdown (`dropdown-select`)**: Embed `Text Input` as their live filter prompt (overriding `↑`/`↓` to navigate filtered items).
- **Modal / Dialog (`modal-dialog`)**: Commonly contains `Text Input` fields for prompt dialogs.

## Edge Cases & Acceptance Criteria
1. **Typing reserved global keys**: Typing `"quit?"` inserts all 5 characters without quitting or toggling help.
2. **Long value overflow**: Text longer than `Width` scrolls smoothly horizontally inside `bubbles/textinput` without expanding field box width.
3. **Password masking**: `EchoPassword` hides characters cleanly while preserving cursor movement and length feedback.
4. **Validation timing**: Untouched required fields don't show error red until blur or submit attempt.
