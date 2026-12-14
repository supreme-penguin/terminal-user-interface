---
id: tabs
name: Tabs
category: Layout & Containers
priority: 6
status: draft
charm_mapping: lipgloss_layout
charm_packages:
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/bubbles/key
dependencies:
  - event-loop
  - theme-style-engine
  - focus-manager
  - focus-ring
dependents: []
ux_role: Clean view switching within a shared region without losing per-tab state
---

# Tabs

## Purpose & UX Intent
Lets the user switch smoothly between multiple related sub-views or categories inside a single bounded region (e.g., `"Overview | Logs | Settings"`), keeping each tab's state preserved in memory while showing only one active view at a time.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss.Style` border customization (`lipgloss.Border` with bottom-open active tab attachment), `lipgloss.JoinHorizontal`, and `bubbles/key` matching.
- **Framework Layer Adds**:
  - **Tab Strip + Panel Integration**: Renders a crisp tab bar (attached-border style or underline/pill style) connected cleanly to the content area below it.
  - **Overflow Handling**: When tab labels exceed `availableWidth`, scrolls the tab strip horizontally with subtle `‹` / `›` overflow indicators instead of wrapping onto messy multi-line rows.
  - **State Preservation & Focus Memory**: Switching tabs remembers scroll/cursor state inside each tab and cleanly activates/deactivates focusable children in `focus-manager` (`SetVisible` on inactive tab children so `Tab` never jumps into hidden tabs!).

## Behavioral & Message Contract
- **State**:
  - `Tabs`: `[]TabItem{ ID, Label, Badge, Disabled, ContentModel }`
  - `ActiveIndex`: `int`
  - `TabStripFocusID`: string (for focusing the tab bar directly)
  - `StyleVariant`: `AttachedBorder | Underline | Pill`
- **Messages**:
  - `TabChangedMsg{ PrevID, NextID, Index }`
- **Operations**:
  - `SelectTab(index)` / `NextTab()` / `PrevTab()` (skipping `Disabled` tabs)
  - `SetSize(w, h int)`: Reserves tab bar height (`1–3` rows depending on variant), allocates `(w, h - tabBarHeight)` to the active tab's content model.
  - `Update(msg)` / `View() string`: Routes keys to active tab content; handles tab-switching shortcuts.

## Focus & Keybind Integration
- **Two complementary navigation paths**:
  1. **Focused Tab Strip**: When `TabStripFocusID` has focus (`focus-manager`), `←/→` or `h/l` moves between tabs (and `enter`/`space` activates, or activates immediately on arrow move). `Tab` moves focus down into the active tab's body controls.
  2. **Quick Tab Shortcuts**: Optional `ctrl+1..9` or `[` / `]` (when not inside a text-capturing input) switches tabs from anywhere inside the tabbed container.
- **Critical Compatibility Rule**: Hidden tabs **must mark their child focus IDs `Visible=false`** in `focus-manager` so `Tab` cycling stays strictly inside the visible tab.

## Lip Gloss Styling & Layout Rules
- **Active Tab**: `Primary` / `Accent` bold text, connected bottom edge (for `AttachedBorder`) or thick underline (`━`) / elevated pill (`SurfaceElevated`).
- **Inactive Tab**: `TextMuted` label, subtle separator or bottom border line spanning remaining width.
- **Focused Tab Bar (`focus-ring`)**: Highlights the active tab's indicator/border with `BorderFocused` so the user knows `←/→` will switch tabs right now.
- **Disabled Tab**: `TextMuted` + `Faint`, skipped by keyboard and mouse click.

## Cross-Element Compatibility Notes
- **Focus Manager (`focus-manager`)**: Toggles child `Visible` state on `TabChangedMsg` so hidden tab inputs cannot receive phantom focus.
- **Scrollable Area (`scrollable-area`)**: Commonly serves as the body of each tab.
- **Header / Title Bar (`header-title-bar`)**: Can host compact `Pill` or `Underline` tabs immediately beneath the header without double borders.
- **Mouse Support (`event-loop`)**: Clicking a tab header hit-rect switches `ActiveIndex` immediately.

## Edge Cases & Acceptance Criteria
1. **Hidden tab focus isolation**: Pressing `Tab` inside Tab 1 never moves focus to an input inside hidden Tab 2.
2. **State retention**: Switching from Tab 1 → Tab 2 → Tab 1 preserves Tab 1's scroll offset, text input value, and list cursor.
3. **Many tabs on narrow screen**: Tab strip stays single-row (or fixed height) using `‹` / `›` horizontal scroll indicators rather than wrapping and breaking vertical layout.
4. **Badge updates**: Optional count/dot badges (e.g., `"Errors (3)"`) truncate gracefully if space is tight.

## Implementation Decisions (as built)

These decisions were made while building the Tailscale client. Where they differ from the draft above, these win.

### Navigation
1. **`tab` goes to the next tab and `shift+tab` to the previous one**, from anywhere, including while a text field has focus. Leaving a field never traps the user. A field that was being edited keeps its text and resumes when the user returns to its tab.
2. **Tabs wrap**: next from the last tab goes to the first, and previous from the first goes to the last.
3. **Only the active tab gets keys**, apart from the global keys (`q`, `?`, `r`). Non-key messages go to every tab, so each tab can update its own state in the background.
4. **Global keys are skipped while the active tab is capturing text** (`capturing()` is true). `q`, `?` and `r` are typed into the field instead. `ctrl+c` always quits.
5. **A modal takes every key until it is answered.** Which keys confirm depends on the dialog (see `modal-dialog.md`); `ctrl+c` still quits.
6. **No hidden focus.** There's no focus manager yet. Focus is the active tab plus a `›` marker on the row or field in that tab. Keys go only to the active tab, so an inactive tab can't receive input.
7. **No mouse navigation** yet. The tab bar is keyboard only.
8. **Bracket alternates**: `[` goes to the previous tab and `]` to the next, as a fallback for terminals that do not send `shift+tab`. They work only when no text field has focus, so brackets can still be typed in a field. `tab` and `shift+tab` work everywhere.

9. **Number keys** `1` to `9` and `0` jump to the first ten tabs when no text field has focus. Each label starts with its number.

### Tab bar
- The bar is drawn on one row and centred on the active tab. When tabs are off-screen, `‹` (left) and `›` (right) show which way they are. The budget is the window width minus 4 cells for those markers, and each extra tab costs its width plus one separator.
- Tab order: Dashboard, Peers, Exit nodes, Diagnostics, Preferences, Files, Accounts, Serve, Drive, Commands.

### Layout
- The app fills the whole terminal. The title and tab bar span the width, the body box takes every remaining row and column, and the footer is the last row.
- The footer is cut to the window width, so nothing wraps and pushes the layout.
- Long text scrolls (see `scrollable-area.md`). Anything else taller than the box is clipped.
- The row above the footer is the status bar (see `status-bar.md`).
- Below about 20 rows the box keeps a minimum height and the window clips the rest.

### Keys shown in the footer
- The footer starts with the tab keys and `?`, then the active tab's own keys, then the remaining global keys, so a narrow window cuts the least useful ones. `tab` and `shift+tab` are always shown.
