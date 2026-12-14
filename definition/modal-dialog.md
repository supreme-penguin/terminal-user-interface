---
id: modal-dialog
name: Modal / Dialog
category: Layout & Containers
priority: 4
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
  - box-panel
  - scrollable-area
  - keybind-hints
  - button
dependents: []
ux_role: Focused, interruption-worthy confirmations, alerts, and short overlay workflows
---

# Modal / Dialog

## Purpose & UX Intent
Presents an elevated floating window above the active workspace for high-attention interactions: destructive confirmations, critical alerts, or focused mini-forms. Uses clear backdrop separation, automatic focus trapping, and safe `Esc` dismissal so the user always understands why they were interrupted and how to return cleanly.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss.Style` borders/elevation, `lipgloss.Place` (when full-screen), and `x/ansi` for line-level overlay splicing.
- **Framework Layer Adds**:
  - **True Overlay Compositing**: Unlike replacing the whole screen with `lipgloss.Place`, `Modal / Dialog` composites over the dimmed/base `View()` string (via `diff-renderer` overlay splicing) so the user keeps spatial context of what sits behind the modal.
  - **Focus Scope Trapping**: Calls `focus-manager.PushScope` on open and `PopScope` on close, ensuring `Tab` cycles strictly inside modal controls (`Text Input`, `Checkbox`, `Button` actions).
  - **Auto-Scrollable Body**: Automatically embeds `scrollable-area` if modal content exceeds `80%` of terminal height.

## Behavioral & Message Contract
- **Variants**:
  - `Alert` (informational + `OK` button)
  - `Confirm` (title, message, `Cancel` + `Confirm`/`Destructive` `button` pair)
  - `Custom` (arbitrary body widget/form + footer action buttons + compact `keybind-hints`)
- **State**:
  - `ID`, `Open`, `Title`, `Severity` (`Default | Info | Warning | Danger`), `Dismissible` (`bool` for `Esc` / outside-click), `MaxWidth`, `MaxHeight`.
  - `BodyScroll`: `scrollable-area` wrapper when content overflows.
  - `Actions`: `[]button` (aligned bottom-right; destructive primary button defaults focus to `Cancel` unless explicitly overridden for safety!).
- **Messages**:
  - `OpenModalMsg{Modal}` / `CloseModalMsg{ID, Reason}` (`Confirmed | Cancelled | Dismissed`)

## Focus & Keybind Integration
- **Open**: `focus-manager.PushScope("modal:"+id, initialButtonOrFieldID)`.
- **Active**: `event-loop` Tier 2 routes all key/mouse input to the topmost modal.
  - `Tab` / `Shift+Tab` cycles modal buttons/inputs.
  - `←/→` optionally moves between horizontal footer buttons when not inside a text input.
  - `Esc` closes if `Dismissible == true`.
- **Close**: `focus-manager.PopScope()` restores focus to the exact widget active before the modal opened.

## Lip Gloss Styling & Layout Rules
- Built atop `box-panel` with `SurfaceElevated` background, `BorderFocused` (or `Danger`/`Warning` accent border for alerts), and `[1, 2]` generous padding.
- Optional **Backdrop Dimming**: Base screen text behind the modal can be rendered with `Faint(true)` / `TextMuted` so the elevated modal pops immediately even on 16-color terminals.
- **Responsive Sizing**: Clamps width to `min(PreferredWidth, terminalWidth - 4)` and height to `min(ContentHeight, terminalHeight - 4)` so borders are always visible.

## Cross-Element Compatibility Notes
- **Focus Manager (`focus-manager`)**: Mandatory `PushScope`/`PopScope` lifecycle.
- **Focus Ring (`focus-ring`)**: Background widgets behind the modal render `Unfocused` so only the modal's active control shows a focus ring.
- **Button (`button`)**: Footer actions use standard `Button` primitives (`Primary`, `Secondary`, `Danger` variants).
- **Toast / Notification (`toast-notification`)**: Toasts render at z-layer *above* or clear of modals so validation errors triggered inside a modal remain visible.
- **Command Palette (`command-palette`)**: Shares overlay stack mechanics with `Modal / Dialog`; only one primary modal/palette should occupy center screen at a time.

## Edge Cases & Acceptance Criteria
1. **Destructive confirmation safety**: `Danger` confirmation modals focus `Cancel` by default so an accidental `Enter` press doesn't delete data.
2. **Tiny terminal (`40x12`)**: Modal shrinks within bounds and delegates excess body lines to `scrollable-area` while keeping header and action buttons pinned and visible.
3. **Stacked modals**: Opening a second confirmation modal pushes a nested scope; closing it returns focus cleanly to the first modal.
4. **Outside mouse click**: Clicking outside modal bounds dismisses only when `Dismissible == true`; otherwise click is absorbed without interacting with background widgets.

## Implementation Decisions (as built)
These win where they differ from the draft above. Code: `internal/ui/modal.go`.

1. **Three strengths**, chosen by what a mistake would cost:
   - *Plain* (connect, apply, switch account, serve, share, certificate, exit node): starts on the Confirm button, so `enter` confirms. Amber title.
   - *Danger* (disconnect, remove account, unshare, an offline exit node, the SSH risk prompt, quit with unapplied changes): starts on the Cancel button, so `enter` cancels. Red title.
   - *Typed* (funnel, serve reset, log out): the user types an exact word, then `enter`. Funnel asks for the port number, the others for `reset` and `logout`. A wrong word keeps the dialog open and says so. `esc` cancels. There are no buttons.
2. `y` confirms and `n` or `esc` cancels from either button. `←`/`→` or `tab` move between Cancel and Confirm. The last line lists the keys.
3. The dialog names the exact address, path, or account affected.
4. It is centred over the whole screen, which is redrawn without color in the muted tone. The box is as wide as its text, up to 72 columns and the window. When the lines do not fit, the last ones become `… N more lines`; the title and the keys always show.
5. A modal takes every key until answered. `ctrl+c` still quits.
