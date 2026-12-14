---
id: sparkline-chart
name: Sparkline / Chart
category: Data Display
priority: 8
status: draft
charm_mapping: custom_tea_model
charm_packages:
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/bubbletea
dependencies:
  - theme-style-engine
  - diff-renderer
  - grid
dependents: []
ux_role: Instant visual trend comprehension for metrics, latency, and resource usage in minimal space
---

# Sparkline / Chart

## Purpose & UX Intent
Turns raw numeric time-series or metric streams (CPU, latency, throughput, queue depth) into compact, high-clarity Unicode visualizations (`▁▂▃▅▇▆▄`) or scaled bar/line charts inside dashboard cards (`grid` / `box-panel`), letting users spot spikes and trends in milliseconds.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `lipgloss` color gradients/thresholds and `JoinHorizontal`/`JoinVertical` layout helpers. *(Charm's core `bubbles` does not ship a dedicated sparkline/chart primitive, so this is a lightweight custom Lip Gloss–styled component.)*
- **Framework Layer Adds**:
  - **Sub-Row Unicode Block Sparklines**: Maps values onto 8 vertical levels (`▁▂▃▄▅▆▇█`, with ASCII fallback `._-=+*#%`) for crisp 1-row inline trends, plus optional multi-row Braille/bar chart mode (`Height >= 3`).
  - **Auto-Scaling & Fixed Baseline Modes**: Supports both relative min-max auto-scaling (to highlight subtle variation) and fixed `[0, Max]` scaling (for percentages) plus optional threshold coloring (`Success` → `Warning` → `Danger`).

## Behavioral & Message Contract
- **State**:
  - `Title`: string
  - `Series`: `[]float64` (rolling window buffer)
  - `Min`, `Max`: optional explicit bounds (`nil` = auto-scale from visible window)
  - `Unit`: string (e.g., `"ms"`, `"%"`, `"req/s"`)
  - `ShowSummary`: `bool` (current / min / max readout)
  - `Width`, `Height`: `int` (`Height == 1` → sparkline; `Height >= 3` → multi-row bar/area chart with Y-axis min/max labels)
- **Operations**:
  - `Push(value float64)` (appends to rolling window, evicting oldest beyond `maxPoints`)
  - `SetSeries(values []float64)`
  - `SetSize(w, h int)`
  - `View() string`

## Focus & Keybind Integration
- Read-only metric visualization (`non-focusable` by default).
- If embedded inside an interactive `box-panel` or `grid` card that *is* focusable for drill-down, the parent card owns focus and `focus-ring` styling.

## Lip Gloss Styling & Layout Rules
- Default series color: `Theme.Colors.Primary` or `Info`; optional threshold mode tints high values `Warning`/`Danger` and flat/zero baseline `TextMuted`.
- **Resampling**: If `len(Series) > chartWidth`, slices most recent `chartWidth` samples (tail window) or downsamples cleanly so output never overflows `Width`.
- **ASCII Fallback**: Uses `._-=+*#%` when Unicode block characters are unavailable.

## Cross-Element Compatibility Notes
- **Grid (`grid`) & Box / Panel (`box-panel`)**: Designed to sit cleanly inside dashboard metric cards with aligned labels and summary numbers.
- **Diff Renderer (`diff-renderer`)**: Fixed dimensions (`Width` × `Height`) and fixed-width summary numbers prevent card border jitter as live numbers fluctuate.

## Edge Cases & Acceptance Criteria
1. **Constant / all-zero series**: Does not divide by zero (`max == min`); renders flat baseline (`▁▁▁` for zero or mid-bar `▄▄▄` for constant non-zero).
2. **Negative values / NaN**: Filters or clamps `NaN`/`Inf` safely without crashing; handles negative ranges cleanly when auto-scaling.
3. **Empty series**: Renders muted empty baseline (`───`) and `"—"` readout.
4. **Width < 4**: Renders numeric summary only without attempting a malformed 1-cell graph.
