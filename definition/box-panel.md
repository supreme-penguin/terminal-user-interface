---
id: box-panel
name: Box / Panel
category: Layout & Containers
priority: 3
status: draft
charm_mapping: lipgloss_layout
charm_packages:
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/x/ansi
dependencies:
  - theme-style-engine
  - focus-ring
  - focus-manager
  - diff-renderer
dependents:
  - modal-dialog
  - scrollable-area
  - split-pane
  - grid
  - log-stream-viewer
  - markdown-rich-text
ux_role: Visual grouping, clear content hierarchy, and safe boundary containment
---

# Box / Panel

## Purpose & UX Intent
Groups related information or controls into a clean, breathable visual region using Lip Gloss borders, generous internal padding, and optional header/footer titles. Establishes calm visual rhythm across screens and ensures child content never bleeds across borders.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss.Style` border rendering (`RoundedBorder`, `NormalBorder`, `ThickBorder`, `HiddenBorder`), `Padding(top, right, bottom, left)`, `Width`/`Height`, `GetFrameSize()`, and `x/ansi.Truncate` for width-safe text.
- **Framework Layer Adds**:
  - **Embedded Border Title & Footer Badges**: Standard Lip Gloss borders do not natively embed a title string *into* the top border line (`╭─ Title ──────────╮`) or a scroll/count badge into the bottom border (`╰────── 12/48 ─────╯`); `Box / Panel` defines this border-chrome composition cleanly.
  - **Exact Inner-Bounds Calculation**: Computes `(innerWidth, innerHeight)` from allocated `(outerWidth, outerHeight)` minus `border` and `padding` frame sizes so child widgets (`scrollable-area`, `list-menu`, `text-area`) know their exact drawable budget.
  - **Focus-Aware Border Styling**: Integrates with `focus-manager` (`Focused` or `FocusWithin`) via `focus-ring`.

## Behavioral & Message Contract
- **Configuration / Props**:
  - `ID`: Optional string (used for `focus-manager` registration if the panel itself is focusable or acts as a `ParentID` for `FocusWithin`).
  - `Title`: Optional string rendered left/center/right in top border.
  - `Subtitle` / `Badge`: Optional right-aligned metadata on top or bottom border (e.g., `"3 items"`, `"42%"`).
  - `BorderKind`: `Rounded | Normal | Thick | None` (defaults to `Theme` rounded border).
  - `Padding`: `[top, right, bottom, left]` (default `[1, 2, 1, 2]` matching `internal/ui/styles.go`, or `[0, 1, 0, 1]` for dense data panels).
  - `Focusable`: `bool` (whether the panel itself can receive focus directly, e.g., wrapping a `scrollable-area` or `log-stream-viewer`).
- **Bounds Operation**:
  - `InnerSize(outerW, outerH) -> (innerW, innerH)`: Subtracts border (`2` cells horizontally, `2` vertically when bordered) + padding (`left+right`, `top+bottom`), clamped to `>= 0`.
  - `Render(content, outerW, outerH, focusState) -> string`: Clamps/pads `content` to `(innerW, innerH)` so child overflow never distorts the box, draws borders + title/badge, and returns exact `(outerW, outerH)` block.

## Focus & Keybind Integration
- If `Focusable == true`: registers with `focus-manager` so `Tab` can focus the panel (typically forwarding directional/scroll keys to its inner `scrollable-area` or `log-stream-viewer`).
- If `Focusable == false` and holds focusable children: registers as a container `ParentID` so `focus-ring` renders `FocusWithin` whenever any child inside the panel is focused.

## Lip Gloss Styling & Layout Rules
- Uses `theme-style-engine` tokens (`Surface`, `Border`, `BorderFocused`, `Primary`, `TextMuted`) passed through `focus-ring.ApplyContainerFocus`.
- **Title Truncation**: If `lipgloss.Width(title) > outerW - 6`, truncate with `x/ansi.Truncate(..., "…")` so border corners and minimum 1-cell horizontal dashes stay intact.
- **Strict Outer Size**: Rendered output must always measure exact `outerW` columns × `outerH` rows (when explicit dimensions are given) to obey `diff-renderer` geometry rules.

## Cross-Element Compatibility Notes
- **Theme / Style Engine (`theme-style-engine`)**: Supplies default padding, border characters, and adaptive colors.
- **Focus Ring (`focus-ring`)**: Styles `Unfocused`, `Focused`, and `FocusWithin` border/title states without changing border cell thickness.
- **Scrollable Area (`scrollable-area`)**: Commonly nested inside `Box / Panel`; `Box / Panel` passes `InnerSize()` to `scrollable-area.SetSize(w, h)` and can display scroll percentage in its bottom-right border badge.
- **Modal / Dialog (`modal-dialog`)**: Built as an elevated variant of `Box / Panel` using `SurfaceElevated` background and centered overlay compositing.
- **Split Pane (`split-pane`) & Grid (`grid`)**: Allocate `(outerW, outerH)` rectangles to child `Box / Panel` instances.

## Edge Cases & Acceptance Criteria
1. **Tiny terminal dimensions (`outerW < 6` or `outerH < 4`)**: Clamps `InnerSize` to `0` safely, omits or abbreviates title without panicking or slicing mid-rune.
2. **Oversized child content**: Child strings wider than `innerW` or taller than `innerH` are clipped/truncated cleanly without breaking right or bottom borders.
3. **Title with Unicode / ANSI styling**: Border width math uses `lipgloss.Width` / `x/ansi` so top border length matches bottom border length exactly.
4. **FocusWithin highlight**: Focusing an input inside a `Box / Panel` visually indicates active panel membership without shifting inner child coordinates.

## Implementation Decisions (as built)
- The body box fills the window: its width is the window width, and its height is the window height minus the header, tab bar, footer and separators (`internal/ui/model.go`, `View`).
- Lip Gloss sizes include padding but not the border, so the box is sized as `width-2` and `height-2` before the border is added. A `MaxHeight` clips content that is too tall rather than pushing the layout down.

