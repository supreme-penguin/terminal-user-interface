---
id: markdown-rich-text
name: Markdown / Rich Text
category: Data Display
priority: 6
status: draft
charm_mapping: lipgloss_layout
charm_packages:
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/x/ansi
dependencies:
  - theme-style-engine
  - box-panel
  - scrollable-area
dependents: []
ux_role: Clean, readable documentation, help pages, and formatted prose inside terminal bounds
---

# Markdown / Rich Text

## Purpose & UX Intent
Renders structured prose—documentation, release notes, about pages, AI/assistant responses, and rich descriptions—with clear typographic hierarchy (headings, blockquotes, lists, inline emphasis, and code blocks) wrapped accurately to the container's inner width.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss` text styling, borders (for blockquotes and code fences), `x/ansi` word wrapping, and optional compatibility with Charm's `glamour` renderer if added later (note: `glamour` is not currently in `go.mod`, so the definition specifies a Lip Gloss–backed renderer contract that can either use lightweight block styling or wrap `glamour` cleanly).
- **Framework Layer Adds**:
  - **Width-Aware Re-Wrap Cache**: Caches rendered output keyed by `(rawContentHash, wrapWidth, themeID)` so `View()` remains instantaneous on 60 FPS ticks and only re-renders when content, theme, or width changes!
  - **Theme-Matched Typography**: Maps headings (`H1`–`H3`), inline code, fenced code blocks, blockquotes, links, and bullet lists directly to `theme-style-engine` `AdaptiveColor` tokens so light and dark terminals both read effortlessly.

## Behavioral & Message Contract
- **State**:
  - `Source`: `string` (Markdown or structured rich blocks)
  - `WrapWidth`: `int`
  - `CachedWidth`: `int`
  - `Rendered`: `string`
  - `Scroll`: optional embedded `scrollable-area` when content exceeds available height.
- **Operations**:
  - `SetContent(md string)`
  - `SetWidth(w int)` (triggers lazy re-wrap on next render if `w != CachedWidth`)
  - `View() string`

## Focus & Keybind Integration
- Purely presentational by default (`non-focusable`).
- When wrapped inside `scrollable-area` (e.g., an About/Docs screen or `modal-dialog`), scrolling is owned by `scrollable-area` (`↑`/`↓`/`pgup`/`pgdn`/mouse wheel).
- Optional link navigation (if interactive links are enabled later) registers link targets explicitly without interfering with normal reading scroll.

## Lip Gloss Styling & Layout Rules
- **H1 / H2**: `Primary` / `Accent` bold with subtle bottom rule or spacing; **H3**: `Text` bold.
- **Blockquotes**: Left border (`ThickBorder` left edge only) in `Primary`/`BorderSubtle` + `PaddingLeft(1)` + `TextMuted` italic.
- **Code Blocks**: `SurfaceSubtle` background + `RoundedBorder` or left bar + horizontal clipping/wrapping safe for long code lines.
- **Inline Code**: Subtle pill (`SurfaceSubtle` bg + `Accent`/`Primary` fg).
- **Lists**: Consistent `•` / `1.` hanging indent so wrapped continuation lines align beneath text, not under the bullet!

## Cross-Element Compatibility Notes
- **Theme / Style Engine (`theme-style-engine`)**: Ensures code blocks, links, and headings adapt automatically across light/dark terminals without external hardcoded Glamour themes clashing with app palette.
- **Box / Panel (`box-panel`) & Scrollable Area (`scrollable-area`)**: `WrapWidth` must be set to `scrollable-area`'s inner content width (accounting for box padding and scrollbar column) so lines never double-wrap awkwardly.

## Edge Cases & Acceptance Criteria
1. **Resize re-wrap**: Resizing terminal width re-wraps paragraphs and hanging list indents cleanly to the new `WrapWidth`.
2. **Long unbroken URL / code line**: Wraps or truncates within `WrapWidth` instead of overflowing `box-panel` right borders.
3. **Cache performance**: Scrolling through a 1,000-line document does not re-parse Markdown on every frame.
4. **Light & dark readability**: Code blocks and blockquotes remain clearly legible on both light and dark terminal backgrounds.
