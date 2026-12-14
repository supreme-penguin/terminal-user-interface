---
id: spinner
name: Spinner
category: Data Display
priority: 4
status: draft
charm_mapping: wraps_bubbles
charm_packages:
  - github.com/charmbracelet/bubbles/spinner
  - github.com/charmbracelet/bubbletea
  - github.com/charmbracelet/lipgloss
dependencies:
  - event-loop
  - diff-renderer
  - theme-style-engine
dependents:
  - button
ux_role: Lightweight, non-distracting motion cue for ongoing indeterminate background work
---

# Spinner

## Purpose & UX Intent
Reassures the user that work of unknown duration is actively progressing (network request, search indexing, loading state) without freezing the interface. Uses subtle, steady animation paired with a concise action verb (`"Loading config…"`) and stops ticking immediately when work finishes.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `bubbles/spinner.Model` (built-in frame sets like `Dot`, `MiniDot`, `Line`, `Pulse`, `Points`, tick lifecycle via `spinner.Tick` / `spinner.TickMsg`).
- **Framework Layer Adds**:
  - **Lifecycle Guard (`Active bool`)**: Only emits/continues `spinner.Tick` while `Active == true`, preventing background tick leaks when a view is hidden or task completes.
  - **Multi-Instance ID Tagging**: Uses `spinner.Model.ID()` (or wrapper `ID`) so multiple concurrent spinners (`header-title-bar` sync + `button` loading) don't cross-update at double speed!
  - **Unicode / ASCII Preset Selection**: Defaults to crisp Unicode (`Dot` / `MiniDot`) and automatically switches to `Line` (`| / - \`) on ASCII-only terminals.

## Behavioral & Message Contract
- **State**:
  - `ID`: int / string
  - `Model`: `bubbles/spinner.Model`
  - `Label`: string (optional status text)
  - `Active`: `bool`
- **Operations**:
  - `Start(label) tea.Cmd` → sets `Active = true`, returns `Model.Tick`.
  - `Stop()` → sets `Active = false`, clears/updates label.
  - `Update(msg)`: Processes `spinner.TickMsg` **only if `Active && msg.ID == Model.ID()`**.

## Focus & Keybind Integration
- Non-focusable visual indicator.
- If placed inside a loading `Button`, the `Button` stays registered (disabled/loading) in `focus-manager` while the `Spinner` renders inline in its label.

## Lip Gloss Styling & Layout Rules
- Spinner glyph rendered in `Theme.Colors.Primary` or `Accent`; accompanying label in `TextMuted` or `Text`.
- Fixed 1–2 cell glyph slot so frame updates (`⠋` → `⠙`) never shift the accompanying label horizontally.

## Cross-Element Compatibility Notes
- **Header / Title Bar (`header-title-bar`)**: Hosts global background sync spinner in `RightSlot`.
- **Status Bar (`status-bar`)**: Hosts inline spinner in Zone A for non-blocking background jobs.
- **Button (`button`)**: Embeds spinner prefix while `Loading == true`.
- **Progress Bar (`progress-bar`)**: Complements `Spinner` for indeterminate vs. determinate tasks.
- **Diff Renderer (`diff-renderer`)**: Fixed-width frames ensure only the spinner cell(s) redraw per tick.

## Edge Cases & Acceptance Criteria
1. **Multiple concurrent spinners**: Each spinner checks its own `ID` on `TickMsg` so two spinners on screen animate at normal 1x speed, not 2x.
2. **Stopped spinner**: Calling `Stop()` immediately drops subsequent `TickMsg` loops (zero idle CPU/redraws).
3. **Fixed glyph width**: Every frame in the chosen `spinner.Spinner` has identical display cell width.
4. **ASCII fallback**: Degrades smoothly to `| / - \` when terminal lacks Unicode support.
