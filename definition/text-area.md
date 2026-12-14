---
id: text-area
name: Text Area
category: Input & Controls
priority: 6
status: draft
charm_mapping: wraps_bubbles
charm_packages:
  - github.com/charmbracelet/bubbles/textarea
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/bubbles/key
dependencies:
  - event-loop
  - theme-style-engine
  - focus-manager
  - focus-ring
dependents: []
ux_role: Comfortable multi-line text/code editing with clear focus exit and scroll cues
---

# Text Area

## Purpose & UX Intent
Supports multi-line text, notes, prompts, or code snippets inside a bounded scrollable editor box, complete with optional line numbers, character/line count footer, and an intuitive way to leave the editor via keyboard without getting trapped by `Tab`.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `bubbles/textarea.Model` (multi-line cursor, soft wrapping, internal vertical scrolling, line numbers toggle, `CharLimit`, `MaxWidth`/`MaxHeight`, `Placeholder`, `Focus()`/`Blur()`).
- **Framework Layer Adds**:
  - **Field Frame & Metadata Bar**: Label header + bordered container (`focus-ring`) + optional bottom metadata (`"Ln 4, Col 12 • 142/500 chars"` + explicit `"esc/ctrl+tab to leave"` hint when `Tab` inserts spaces).
  - **Explicit Focus-Escape Policy**: Prevents the classic "tab trap" in multi-line editors by clearly defining whether `Tab` moves focus (`IndentOnTab=false`, default for prose/forms) or inserts indentation (`IndentOnTab=true`, leaving `Esc` or `ctrl+tab` / `Shift+Tab` to exit).
  - **Text Capture Guard**: Sets `CapturesText = true` in `focus-manager` so typing never triggers `q`, `?`, or vim navigation globals.

## Behavioral & Message Contract
- **State**:
  - `ID`: string (`FocusID`)
  - `Model`: `bubbles/textarea.Model`
  - `Label`: string
  - `IndentOnTab`: `bool` (default `false` in forms so `Tab` stays predictable; `true` for code editors)
  - `ShowLineNumbers`: `bool`
  - `Error`: string
- **Messages**:
  - `TextAreaChangedMsg{ ID, Value }`
- **Operations**:
  - `SetSize(w, h int)`: Subtracts frame/label/footer height before calling `textarea.SetWidth` and `textarea.SetHeight`.
  - Focus sync: `FocusGainedMsg` → `Model.Focus()`; `FocusLostMsg` → `Model.Blur()`.

## Focus & Keybind Integration
- `CapturesText = true`: Captures runes, `Enter` (inserts newline!), `↑`/`↓`/`←`/`→`, `Backspace`.
- **Important Difference from `Text Input`**: `Enter` inserts a newline rather than submitting; form submission uses an explicit `ctrl+enter` / `ctrl+s` shortcut or tabbing to a `Button`.
- **Exiting Focus**:
  - When `IndentOnTab == false`: `Tab` / `Shift+Tab` move focus normally via `focus-manager`.
  - When `IndentOnTab == true`: `Tab` inserts spaces, and `Esc` (or `ctrl+tab`) triggers `focus-manager.Next()` (or blurs to parent container). Always surface this in `keybind-hints` while focused!

## Lip Gloss Styling & Layout Rules
- Uses `theme-style-engine` tokens mapped onto `textarea.FocusedStyle` and `textarea.BlurredStyle` (`CursorLine`, `LineNumber`, `Placeholder`, `Text`, `Prompt`).
- Outer container border uses `focus-ring.ApplyContainerFocus` (`Border` → `BorderFocused` or `Danger` on error) with zero frame size change.

## Cross-Element Compatibility Notes
- **Event Loop (`event-loop`)**: Respects `CapturesText = true` and `IndentOnTab` key routing.
- **Keybind Hints (`keybind-hints`)**: Displays `enter newline • tab next field` (or `esc exit editor`) when `Text Area` is focused.
- **Scrollable Area (`scrollable-area`)**: `Text Area` handles its own internal vertical scrolling (`bubbles/textarea`); avoid nesting a `Text Area` inside another vertical `Scrollable Area` without clear scroll-boundary forwarding.

## Edge Cases & Acceptance Criteria
1. **No tab trap**: User can always exit `Text Area` via keyboard (`Tab` by default, or `Esc` when `IndentOnTab == true`).
2. **Enter inserts newline**: Pressing `Enter` adds a line instead of accidentally submitting a surrounding `modal-dialog` or form.
3. **Line/char limits**: Enforces `CharLimit` cleanly and displays subtle remaining count warning (`Warning`/`Danger`) as limit approaches.
4. **Resize safety**: Shrinking terminal updates `textarea.SetWidth`/`SetHeight` without clipping cursor off-screen.
