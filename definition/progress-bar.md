---
id: progress-bar
name: Progress Bar
category: Data Display
priority: 3
status: draft
charm_mapping: wraps_bubbles
charm_packages:
  - github.com/charmbracelet/bubbles/progress
  - github.com/charmbracelet/bubbletea
  - github.com/charmbracelet/lipgloss
dependencies:
  - event-loop
  - diff-renderer
  - theme-style-engine
dependents: []
ux_role: Calm, accurate determinate task progress with smooth animation and ETA/label context
---

# Progress Bar

## Purpose & UX Intent
Visualizes completion percentage (`0%`–`100%`) of a known-length task (downloads, batch processing, file indexing) using smooth spring-interpolated fills and clear supporting context (task label, item count, or ETA) without shifting neighboring elements as percentage digits grow from `0%` to `100%`.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `bubbles/progress.Model` (smooth `harmonica` spring animation via `SetPercent` + `progress.FrameMsg`, solid or gradient fills, `ViewAs(float64)` static render, configurable `Width` and `ShowPercentage`).
- **Framework Layer Adds**:
  - **Semantic Theme Binding**: Maps `progress.WithGradient` / `progress.WithSolidFill` to `Theme` tokens (`Primary` → `Accent`, or `Success` on completion, `Danger` on failure/abort) with clean 16-color/ASCII fallback (`█` / `░` or `#` / `-`).
  - **Fixed-Width Readout & Label Layout**: Pairs `[Label] [Bar] [ 64% (32/50)]` with fixed-width numeric formatting (`%3d%%`) so the bar length never jitters between `9%` and `100%`.
  - **Determinate vs. Indeterminate Handoff**: Cleanly pairs with `spinner` while total size is still unknown, transitioning smoothly once total count is known.

## Behavioral & Message Contract
- **State**:
  - `ID`: string
  - `Model`: `bubbles/progress.Model`
  - `Label`: string
  - `Percent`: `float64` (`0.0` to `1.0`)
  - `Status`: `Running | Complete | Failed`
  - `Width`: int (outer allocated width)
- **Messages**:
  - `ProgressUpdateMsg{ ID, Percent, Detail }` → calls `Model.SetPercent(Percent)` and returns animation `tea.Cmd`.
  - Routes `progress.FrameMsg` in `Update()` until spring settles.

## Focus & Keybind Integration
- Read-only indicator: **non-focusable** (not registered in `focus-manager`).
- If embedded inside a cancellable task panel/modal, cancellation is triggered via an explicit `Button` (`Cancel`) or `Esc`, not by focusing the progress bar itself.

## Lip Gloss Styling & Layout Rules
- Bar track and fill respect `Theme` tokens and `terminal-backend` color profile (`WithColorProfile`).
- Reserves exact width for `Label` + percentage (`"100%"` = 4 chars) before computing `Model.Width = max(4, totalWidth - reservedWidth)`.

## Cross-Element Compatibility Notes
- **Status Bar (`status-bar`)**: Can embed a compact inline `Progress Bar` (`Width ~ 12–20`, no multi-line wrapper) for background jobs.
- **Grid (`grid`) / Box / Panel (`box-panel`)**: Standard full-width bar inside task cards or modals.
- **Spinner (`spinner`)**: Use `Spinner` when total duration/work is unknown; use `Progress Bar` when fractional completion (`0.0–1.0`) is known.
- **Diff Renderer (`diff-renderer`)**: Spring ticks stop automatically once `IsAnimating()` becomes false, keeping idle redraws at zero.

## Edge Cases & Acceptance Criteria
1. **Out-of-range values**: Inputs `< 0.0` or `> 1.0` are clamped safely to `[0.0, 1.0]`.
2. **Zero layout jitter**: Bar track width stays constant as percentage transitions `0% → 9% → 10% → 100%`.
3. **Tiny terminal width (`< 16` cols)**: Drops bar track gracefully and falls back to compact text (`"64%"`) without wrapping.
4. **Idle CPU zero**: Once `SetPercent(1.0)` animation settles, no further `progress.FrameMsg` ticks are scheduled.
