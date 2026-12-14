---
id: command-palette
name: Command Palette
category: Navigation & Feedback
priority: 4
status: draft
charm_mapping: custom_tea_model
charm_packages:
  - github.com/charmbracelet/bubbletea
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/bubbles/textinput
  - github.com/charmbracelet/bubbles/key
dependencies:
  - event-loop
  - diff-renderer
  - theme-style-engine
  - focus-manager
  - text-input
  - list-menu
  - keybind-hints
dependents: []
ux_role: Fast, keyboard-first fuzzy discovery and execution of any app action or route
---

# Command Palette

## Purpose & UX Intent
Provides instant "power-user speed and beginner discoverability" via a centered, searchable action launcher (triggered by `ctrl+p` or `ctrl+k` / `:`). Lets users jump to screens, toggle settings, switch themes, or invoke contextual commands without memorizing deep menus or multi-key chords.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `bubbles/textinput` for the search prompt, `lipgloss` for elevated overlay frame and match highlighting, and `bubbles/key` for keybinding metadata display.
- **Framework Layer Adds**:
  - **Unified Command Registry**: Aggregates global commands + currently active screen/widget commands, including `ID`, `Title`, `Category`, `ShortcutHint`, `Enabled`, and `Action tea.Cmd`.
  - **Fuzzy Matching + Match Highlighting**: Ranks commands by substring/fuzzy score and highlights matched characters in `Accent` bold.
  - **Single-Scope Interaction**: Combines live text entry (search input) *and* list navigation (`↑`/`↓`, `ctrl+n`/`ctrl+p`, `enter`) seamlessly without requiring `Tab` between the search box and results list!

## Behavioral & Message Contract
- **State**:
  - `Open`: `bool`
  - `QueryInput`: wrapped `text-input` (`CapturesText=true`, always active while palette is open)
  - `Commands`: `[]CommandItem` (filtered & scored dynamically on each keystroke)
  - `Cursor`: `int` (selected result index, resets to `0` on query change)
  - `ScrollOffset`: `int` (viewport window when filtered results exceed max visible rows, e.g., `8–12` rows)
- **Messages**:
  - `OpenCommandPaletteMsg` / `CloseCommandPaletteMsg`
  - `ExecuteCommandMsg{ CommandID }` → Closes palette, pops `focus-manager` scope, then dispatches the command's `tea.Cmd` / `tea.Msg`.

## Focus & Keybind Integration
- **Open**: `focus-manager.PushScope("command-palette", "palette.query")`.
- **Key Handling** (single unified handler inside Tier 2 overlay routing):
  - Printable runes, `backspace`, `←`/`→`, `ctrl+a`/`ctrl+e` → edit `QueryInput`.
  - `↑` / `↓` / `ctrl+p` / `ctrl+n` / `pgup` / `pgdn` → move `Cursor` in results list (with wrap-around).
  - `enter` → execute selected enabled command and close palette.
  - `esc` → close palette and restore previous focus via `PopScope()`.
- **Note**: Because `QueryInput` captures text, `?` and `q` type into the search query rather than toggling help or quitting.

## Lip Gloss Styling & Layout Rules
- Centered horizontally near top-third of screen (`top = max(2, height/6)`), width `min(68, terminalWidth - 6)`.
- Elevated `SurfaceElevated` panel with `BorderFocused` rounded frame:
  - Top row: `› ` prompt + `text-input` + match count (`"4/18"`).
  - Hairline divider (`─`).
  - Scrollable result rows: `[Category badge] Title` on left, muted `ShortcutHint` pill right-aligned.
  - Optional compact `keybind-hints` footer (`↑/↓ navigate • enter run • esc close`).

## Cross-Element Compatibility Notes
- **Focus Manager (`focus-manager`)**: Pushes exclusive scope on open and restores exact prior widget focus on close.
- **Text Input (`text-input`)**: Reuses `text-input` editing ergonomics while keeping `↑`/`↓` bound to list selection instead of history/cursor movement.
- **List / Menu (`list-menu`)**: Shares row selection styling (`focus-ring.SelectionStyle`) and empty-state rendering (`"No matching commands"`).
- **Modal / Dialog (`modal-dialog`)**: Opening a command that launches a `Modal / Dialog` must **close and pop the palette scope first** before pushing the modal scope so scopes never tangle.

## Edge Cases & Acceptance Criteria
1. **Zero matches**: Shows helpful empty state (`"No commands match '<query>'"`) and `enter` is a safe no-op.
2. **Disabled / unavailable commands**: Either hidden when inapplicable or shown dimmed (`Disabled`) and non-executable.
3. **Scrollable results**: Long command lists scroll smoothly keeping `Cursor` inside the visible slice.
4. **Immediate cleanup**: Executing a command pops the palette scope *before* executing the command's side effect, so focus transitions triggered by the command work cleanly.

## Implementation Decisions (as built)
These win where they differ from the draft above. Code: `internal/ui/palette.go`. This is separate from the Commands tab, which shows command output.

1. `ctrl+p` opens it from anywhere; `:` opens it when no text field has focus. It does not open over a confirmation.
2. Contents, in order: "Go to <tab>", then "<Tab>: <action>" for every single-key action, "Run <command>" for the read-only commands, then "App:" actions (refresh, help, quit). The actions come from each tab's `help()`, so a new keybinding appears without extra work.
3. `enter`, `esc`, arrow, and paging bindings are left out, because what they do depends on the selection.
4. Choosing an item opens its tab and sends the same key press the user would have typed. Confirmations are therefore never skipped.
5. Actions of a tab with an open text field are left out, because the key would be typed into the field.
6. Every typed word must appear in the label, in any order. Only `↑`/`↓` move, since letters are typed. The shortcut is shown on the right, so the palette also teaches the keys.
7. The box is 60 columns wide with 10 rows and does not change size while typing.
