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
