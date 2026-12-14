---
id: toast-notification
name: Toast / Notification
category: Navigation & Feedback
priority: 3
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
  - status-bar
dependents: []
ux_role: Non-blocking, calm confirmation and error feedback without interrupting user flow
---

# Toast / Notification

## Purpose & UX Intent
Communicates transient outcomes—`"Saved settings"`, `"Copied to clipboard"`, `"Connection lost"`—via a lightweight floating card in the screen corner that **never steals keyboard focus** and auto-dismisses cleanly. Replaces fragile one-keystroke status messages when feedback needs a moment to be read.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `tea.Tick` for non-blocking auto-dismissal timers, `lipgloss.Style` card borders/colors, and `x/ansi` for corner overlay splicing.
- **Framework Layer Adds**:
  - **Toast Queue & Stacking**: Supports up to `N` simultaneous stacked toasts (default max `3`) in a predictable anchor (`BottomRight` above `status-bar`, or `TopRight` below `header-title-bar`).
  - **Timer-Safe Expiry IDs**: Each toast carries a monotonic `ToastID` so expiring an older toast never cancels a newer one's timer.
  - **Zero Focus Theft**: Renders at the topmost visual layer without pushing onto `focus-manager` scopes.

## Behavioral & Message Contract
- **Severity Variants**:
  - `Info` (`ℹ`, `Info` border/accent)
  - `Success` (`✓`, `Success` border/accent)
  - `Warning` (`!`, `Warning` border/accent)
  - `Error` (`×`, `Danger` border/accent; longer default duration or sticky until dismissed)
- **State**:
  - `Toasts`: `[]ToastItem{ ID, Title, Message, Severity, CreatedAt, Duration, Dismissible }`
  - `Anchor`: `BottomRight | TopRight`
  - `MaxVisible`: `int` (default `3`)
- **Messages**:
  - `ShowToastMsg{ Title, Message, Severity, Duration }` → Adds toast and returns `tea.Tick(Duration, func(time.Time) tea.Msg { return ExpireToastMsg{ID} })`.
  - `ExpireToastMsg{ ID }` → Removes matching toast cleanly.
  - `DismissToastMsg{ ID }` / `ClearToastsMsg{}` (triggered by optional mouse click on toast `×` or `Esc` only when no modal/input consumes `Esc`).

## Focus & Keybind Integration
- **Never alters `focus-manager`**. Typing in `text-input` or navigating a `list-menu` continues uninterrupted when a toast appears.
- Optional mouse click inside a toast's rectangle dismisses that toast immediately without propagating the click to underlying widgets.

## Lip Gloss Styling & Layout Rules
- Elevated card (`SurfaceElevated`) with left semantic accent bar or `RoundedBorder` tinted by severity (`Success`, `Warning`, `Danger`, `Info`), compact `[0, 1]` padding, max width `min(42, terminalWidth - 4)`.
- **Anchor Positioning**:
  - `BottomRight`: Positioned `1` row *above* `status-bar.Height()` and `2` cols from right edge so `keybind-hints` remain visible.
  - Stacked upwards with `1`-row gap (or tight `0`-row stack on short terminals).
- Composited via `diff-renderer` ANSI-safe overlay splicing on top of base screen and modals.

## Cross-Element Compatibility Notes
- **Event Loop (`event-loop`)**: Handles `ShowToastMsg` / `ExpireToastMsg` across all screens globally.
- **Status Bar (`status-bar`)**: Respects `status-bar.Height()` (including when `?` full help expands) so toasts dynamically shift up and never cover keybind hints.
- **Diff Renderer (`diff-renderer`)**: Must splice toast rectangles cleanly using `x/ansi` so underlying text to the left of the toast remains untouched and uncorrupted.
- **Modal / Dialog (`modal-dialog`)**: Toasts render at a higher z-layer than modals so async completions or validation warnings remain visible while a modal is open.

## Edge Cases & Acceptance Criteria
1. **Flooding / rapid triggers**: Rapidly triggering 10 toasts caps visible stack at `MaxVisible` (evicting oldest or queuing) so the screen is never covered.
2. **Duplicate suppression (optional)**: Identical consecutive message updates timer instead of stacking duplicates.
3. **Narrow terminal (`width < 36`)**: Toast shrinks to `width - 4`, wrapping message up to 2–3 lines max and truncating gracefully with `…`.
4. **Zero focus interruption**: Appearing/expiring a toast causes zero blur/focus events or cursor blinks in active `text-input`.

## Implementation Decisions (as built)
These win where they differ from the draft above. Code: `internal/ui/toast.go`.

1. Tabs send `notify(text)` or `notifyError(text)`. The root model keeps the list, so a toast shows on any tab.
2. At most 3, stacked in the bottom-right corner above the status bar, newest at the bottom. A repeated message restarts its time instead of stacking.
3. Success (`✓`, green border) lasts 5 s; errors (`×`, red border) last 12 s. There is no timer per toast: expired toasts disappear on the next redraw, at most one 3 s poll later.
4. `esc` clears all toasts, and the active tab still gets the key. Toasts never take keys or the mouse.
5. A failure is also written in its tab, because its hint may be needed after the toast is gone. Validation messages are shown only in the tab.
