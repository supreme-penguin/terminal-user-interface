---
id: scrollable-area
name: Scrollable Area
category: Layout & Containers
priority: 5
status: draft
charm_mapping: wraps_bubbles
charm_packages:
  - github.com/charmbracelet/bubbles/viewport
  - github.com/charmbracelet/bubbles/key
  - github.com/charmbracelet/lipgloss
dependencies:
  - event-loop
  - theme-style-engine
  - focus-manager
  - diff-renderer
  - box-panel
dependents:
  - log-stream-viewer
  - markdown-rich-text
  - modal-dialog
  - split-pane
ux_role: Smooth, clipped vertical/horizontal panning with clear scroll position feedback
---

# Scrollable Area

## Purpose & UX Intent
Allows arbitrarily tall or wide content (long documentation, forms, logs, details panes) to live comfortably inside fixed terminal bounds without overflowing or distorting surrounding layout. Gives clear visual feedback of scroll position (scrollbar track or percentage badge) and supports both keyboard and mouse wheel scrolling seamlessly.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `bubbles/viewport.Model` (`SetContent`, `SetYOffset`, `GotoTop`, `GotoBottom`, `ScrollPercent`, `HighPerformanceRendering` / standard rendering, keyboard & mouse wheel scrolling in `Update`).
- **Framework Layer Adds**:
  - **Horizontal Scroll / Wrap Mode Toggle**: `bubbles/viewport` handles vertical scrolling natively; framework wrapper adds explicit `WrapLines` vs. horizontal offset panning (`XOffset`) via `x/ansi` slicing for wide logs/tables.
  - **Visual Scrollbar Indicator**: Optional 1-column right-edge proportional scrollbar (`┃` thumb over `│` track) + `ScrollPercent()` metadata exposed to a parent `box-panel` footer badge.
  - **Focus-Gated Input**: Only processes arrow/`j`/`k`/`pgup`/`pgdn`/`g`/`G` keys when focused (or hovered for mouse wheel events).

## Behavioral & Message Contract
- **State**:
  - `Viewport`: `bubbles/viewport.Model`
  - `FocusID`: string
  - `Wrap`: `bool` (word-wrap to `contentWidth` vs. horizontal pan)
  - `ShowScrollbar`: `bool`
  - `XOffset`: `int` (when `Wrap == false`)
- **Operations**:
  - `SetSize(w, h int)`: Reserves `1` column for scrollbar when `ShowScrollbar && contentHeight > h`, sizing inner `viewport.Model` accurately.
  - `SetContent(s string)` / `EnsureVisible(lineIndex int)` (critical when wrapping tall forms so `Tab`-focusing an off-screen widget scrolls it into view!).
  - `Update(msg) (Model, tea.Cmd)`: Handles scroll keys (when focused) and `tea.MouseMsg` wheel events (when pointer lies inside viewport screen bounds).
  - `ScrollMeta() { AtTop, AtBottom, Percent float64 }`

## Focus & Keybind Integration
- Registers with `focus-manager` when directly scrollable (e.g., reading pane), or cooperates with child widgets inside it (auto-scrolling when `FocusChangedMsg` moves focus to an out-of-view child).
- Standard bindings (`bubbles/key`): `↑/k` up, `↓/j` down, `pgup`/`b` page up, `pgdn`/`f` page down, `g`/`home` top, `G`/`end` bottom; `←/h` & `→/l` horizontal pan when `Wrap == false`.
- **Compatibility guard**: If a focused child widget *inside* `Scrollable Area` owns arrow keys (e.g., `slider`, `text-area`, `list-menu`), the child handles keys first; `Scrollable Area` still responds to `pgup`/`pgdn` and mouse wheel.

## Lip Gloss Styling & Layout Rules
- Scrollbar track uses `BorderSubtle` (`│`) and thumb uses `Primary` or `BorderFocused` (`┃`) when focused, keeping total width strictly equal to `allocatedWidth`.
- When wrapped inside `box-panel`, uses `box-panel.InnerSize()` directly so double-padding never occurs.

## Cross-Element Compatibility Notes
- **Box / Panel (`box-panel`)**: Supplies inner dimensions and optionally renders `ScrollMeta().Percent` in its bottom border.
- **Focus Manager (`focus-manager`)**: Listens to `FocusChangedMsg` for scrollable forms so newly focused inputs scroll into the visible window automatically.
- **Log / Stream Viewer (`log-stream-viewer`)**: Built directly atop `Scrollable Area` with auto-follow (`tail`) behavior when `AtBottom == true`.
- **Markdown / Rich Text (`markdown-rich-text`)**: Renders wrapped rich text into `Scrollable Area` for long documents.
- **Modal / Dialog (`modal-dialog`)**: Uses `Scrollable Area` internally whenever modal body height exceeds max terminal height threshold.

## Edge Cases & Acceptance Criteria
1. **Content shorter than viewport**: Scrollbar hides (or shows inactive track without thumb), `ScrollPercent` reads `100%` or hides badge cleanly, and `Up`/`Down` are no-ops.
2. **Resize while scrolled**: Preserves valid `YOffset` clamped to `[0, maxOffset]` so content never scrolls past blank space at the bottom.
3. **Mouse wheel over unfocused panel**: Scrolling wheel over an unfocused `Scrollable Area` scrolls it without stealing keyboard focus (unless clicked).
4. **Wide lines with ANSI codes**: Truncating/slicing horizontal viewport offset uses `x/ansi` so ANSI colors don't break mid-escape.

## Implementation Decisions (as built)
These win where they differ from the draft above. Code: `internal/ui/scroll.go`.

1. Text wraps to the pane; there is no horizontal scrolling. Tabs become spaces at 8-column stops before wrapping.
2. The last column is always reserved for the scrollbar, so text does not re-wrap when it appears. The bar (`│` track, `┃` thumb) shows only when the text is taller than the pane.
3. Keys: `pgup`, `pgdn`, `home`/`g`, `end`/`G`; the wheel moves 3 lines. Arrow keys stay with the list or form on the same tab. Diagnostics has neither, so there the arrows scroll too.
4. The position is kept when the text or the size changes, and clamped to the new length. New command output starts at the top.
5. Tabs learn their size through `resize`, so scrolling in `update` and drawing in `view` use the same numbers.
