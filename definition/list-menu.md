---
id: list-menu
name: List / Menu
category: Data Display
priority: 1
status: draft
charm_mapping: wraps_bubbles
charm_packages:
  - github.com/charmbracelet/bubbles/list
  - github.com/charmbracelet/bubbles/key
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/x/ansi
dependencies:
  - event-loop
  - theme-style-engine
  - focus-manager
  - focus-ring
dependents:
  - command-palette
  - dropdown-select
ux_role: Smooth, scrollable selection of actions or items with optional inline filtering
---

# List / Menu

## Purpose & UX Intent
Displays a scrollable, keyboard- and mouse-navigable list of actions, navigation entries, or selectable records (formalizing and extending the starter menu in `internal/ui/model.go`). Provides crisp active-item highlighting, optional secondary descriptions, disabled items, empty-state messaging, and optional `/` fuzzy filtering—without hijacking global keys unless actively filtering.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `bubbles/list.Model` (pagination, filtering, item delegates, title, empty state, spinner integration) and `lipgloss` item styling.
- **Framework Layer Adds**:
  - **Unified Focus & Filter Guard**: When `bubbles/list` enters interactive filter mode (`/`), `List / Menu` notifies `focus-manager` (`CapturesText = true`) so typing `q` or `?` filters the list instead of quitting the app or toggling global help! Exiting filter (`Esc`/`Enter`) restores `CapturesText = false`.
  - **Compact Menu Mode vs. Rich List Mode**: Supports both lightweight menu rendering (no redundant built-in title/help bar when `header-title-bar` and `status-bar` already provide them) and full `bubbles/list` filtering/pagination.
  - **Focused vs. Unfocused Selection Clarity**: Uses `focus-ring.SelectionStyle` so an unfocused sidebar list keeps its selected item clearly marked in muted style without competing visually with the active pane.

## Behavioral & Message Contract
- **State**:
  - `ID`: string (`FocusID`)
  - `Items`: `[]ListItem{ ID, Title, Description, Badge, Disabled }`
  - `SelectedIndex`: `int`
  - `Filterable`: `bool`, `Filtering`: `bool`, `FilterQuery`: `string`
  - `Height`, `Width`: `int`
  - `WrapAround`: `bool` (optional top↔bottom wrap)
- **Messages**:
  - `ListCursorChangedMsg{ ID, ItemID, Index }`
  - `ListItemActivatedMsg{ ID, ItemID, Index }` (on `Enter` or double-click / click)

## Focus & Keybind Integration
- Registers with `focus-manager`.
- **Normal Navigation (`Filtering == false`, `CapturesText = false`)**:
  - `↑`/`k`, `↓`/`j`: move cursor (skipping `Disabled` items).
  - `pgup`/`pgdn`, `g`/`home`, `G`/`end`: jump pages or ends.
  - `enter`: emit `ListItemActivatedMsg`.
  - `/`: enter filter mode (when `Filterable == true`), setting `CapturesText = true`.
- **Filtering (`Filtering == true`, `CapturesText = true`)**:
  - Printable runes filter items; `Esc` clears/exits filter mode; `Enter` confirms filtered selection and exits filter mode.
- **Mouse**: Wheel scrolls viewport; clicking a visible row selects/activates it and focuses the list.

## Lip Gloss Styling & Layout Rules
- Selected + Focused: `› ` marker + `Accent` bold title + `Desc` visible/styled (`internal/ui/styles.go` pattern).
- Selected + Unfocused: `• ` or muted `SurfaceSubtle` highlight so current selection stays readable in multi-pane layouts.
- Disabled item: `TextMuted` + `Faint`, skipped by cursor movement.
- Truncates long titles/descriptions cleanly via `x/ansi.Truncate` to `Width - gutter`.

## Cross-Element Compatibility Notes
- **Focus Manager (`focus-manager`) & Event Loop (`event-loop`)**: Dynamic `CapturesText` toggle during `/` filtering prevents global key collisions.
- **Command Palette (`command-palette`) & Dropdown (`dropdown-select`)**: Share item-row highlight and empty-state rendering conventions.
- **Split Pane (`split-pane`)**: Commonly sits in the left pane as a master navigation list driving a detail pane on the right.
- **Keybind Hints (`keybind-hints`)**: Updates hints dynamically when entering/exiting `/` filter mode.

## Edge Cases & Acceptance Criteria
1. **Disabled items**: Cursor skips disabled items on `↑`/`↓`, and `enter` cannot activate a disabled item.
2. **Empty or zero-match filter**: Renders a calm, centered empty-state message (`"No items found"`) inside allocated bounds.
3. **Filter mode `q` / `?`**: Typing `"query?"` in `/` filter never triggers app quit or help overlay.
4. **Height clamping**: Never overflows allocated `Height`, scrolling smoothly and showing pagination/scroll indicator when clipped.

## Implementation Decisions (as built)
These win where they differ from the draft above. Code: `listMenu` in `internal/ui/list.go`, used by Commands, the action palette, the file browser, and Drive.

1. One line per item: text, and an optional muted hint at the right edge. Long text is cut with `…`.
2. The cursor stops at the ends. The list scrolls to keep it near the middle, and a scrollbar shows when rows are hidden.
3. The owner holds the items and the filter; `listMenu` holds only the cursor. The owner shows the empty message.
4. There are no disabled items.
