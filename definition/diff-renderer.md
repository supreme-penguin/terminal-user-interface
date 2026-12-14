---
id: diff-renderer
name: Diff Renderer
category: Core Architecture & Utilities
priority: 5
status: draft
charm_mapping: runtime_native
charm_packages:
  - github.com/charmbracelet/bubbletea
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/x/ansi
  - github.com/charmbracelet/x/cellbuf
dependencies:
  - terminal-backend
  - event-loop
dependents:
  - box-panel
  - modal-dialog
  - scrollable-area
  - toast-notification
  - command-palette
  - tooltip
  - dropdown-select
  - spinner
  - progress-bar
  - log-stream-viewer
  - sparkline-chart
ux_role: Flicker-free screen updates, crisp borders, and stable frame geometry across transitions
---

# Diff Renderer

## Purpose & UX Intent
Guarantees that every state change—whether typing a character, spinning an indicator, scrolling a log, or popping a toast—redraws smoothly with zero flicker, no trailing ghost characters, and no jarring layout jumps.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: Bubble Tea's built-in renderer (line-diff / cell-buffered rendering in alt-screen, synchronized output / framerate throttling, ANSI-aware width handling via `charmbracelet/x/ansi` and `x/cellbuf`).
- **Framework Layer Adds**:
  - **View Purity & Geometry Contract** that all components must obey so Bubble Tea's renderer diffs cleanly:
    1. Every component `View()` must be a **pure function** of current model state (no side effects or random unseeded output).
    2. Output lines must never exceed the component's allocated `width` or `height` (enforced via `x/ansi.Truncate`, `lipgloss.MaxWidth`/`MaxHeight`, or `Scrollable Area` clipping).
    3. State transitions (focus change, selection change, hover, validation error) must preserve **exact outer dimensions** (`width` x `height`) so surrounding widgets never shift by 1 cell.
  - **Overlay Compositing Helper Contract**: Defines how floating layers (`modal-dialog`, `toast-notification`, `tooltip`, `dropdown-select` popup, `command-palette`) splice ANSI-styled lines onto the base `View()` frame safely while preserving background cells outside the overlay rectangle.

## Behavioral & Message Contract
- Triggered automatically by `event-loop` (`tea.Program`) after every `Update()` cycle that returns, capped at Bubble Tea's configured FPS (default 60 FPS).
- **Static vs. Animated Components**:
  - Animated components (`spinner`, smooth `progress-bar`) emit periodic tick commands only while active/visible, keeping idle CPU and redraw traffic at zero.
- **Line & Cell Safety**:
  - All horizontal measurements use **display cell width** (`lipgloss.Width` / `x/ansi.StringWidth`), never `len(str)` byte length, so CJK, emoji, and ANSI escapes align accurately.

## Focus & Keybind Integration
- Focus state changes (`Unfocused` ↔ `Focused`) must alter only cell attributes/colors/glyphs (e.g., `│` vs `┃` or color change in `focus-ring`), never border thickness in cells (`1` cell remains `1` cell), ensuring zero layout reflow during `Tab` cycling.

## Lip Gloss Styling & Layout Rules
- When compositing overlays onto a base canvas string:
  - Split base `View()` into exact `height` lines padded to `width` display cells.
  - Splice overlay lines at `(overlayX, overlayY)` using ANSI-aware left-slice + overlay + right-slice truncation (`x/ansi.Cut` / `Truncate`) so ANSI colors from the base layer don't bleed into or corrupt the overlay, and vice versa (always emit ANSI reset around spliced segments).
- Enforce `lipgloss.Place(width, height, ...)` at the root only once so the full frame size matches `tea.WindowSizeMsg`.

## Cross-Element Compatibility Notes
- **Terminal Backend (`terminal-backend`)**: Supplies the alt-screen buffer and terminal writer.
- **Box / Panel (`box-panel`)**: Must guarantee `outerRect` matches exact `lipgloss.Width`/`Height` without overflowing parent bounds.
- **Modal / Dialog, Toast / Notification, Tooltip, Command Palette, Dropdown**: Rely on the ANSI-safe overlay compositing rule to float cleanly over underlying content without erasing neighboring columns.
- **Log / Stream Viewer & Spinner**: High-frequency updates must keep fixed viewport height so diff updates remain localized to changed lines.

## Edge Cases & Acceptance Criteria
1. **Wide Unicode & Emoji (`👋`, CJK)**: Columns and borders remain vertically aligned without jagged right edges.
2. **Overlay over colored text**: Splicing a modal or toast resets ANSI attributes at overlay boundaries so background styles do not bleed into overlay text or trailing columns.
3. **Focus cycling**: Pressing `Tab` across any sequence of panels or inputs produces zero layout shift in adjacent widgets.
4. **Terminal shrink**: Shrinking terminal below component preferred width truncates cleanly without wrapping lines across row boundaries and corrupting frame height.
