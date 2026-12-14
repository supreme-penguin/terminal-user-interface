---
id: log-stream-viewer
name: Log / Stream Viewer
category: Data Display
priority: 2
status: draft
charm_mapping: custom_tea_model
charm_packages:
  - github.com/charmbracelet/bubbletea
  - github.com/charmbracelet/bubbles/viewport
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/x/ansi
dependencies:
  - event-loop
  - diff-renderer
  - theme-style-engine
  - focus-manager
  - focus-ring
  - box-panel
  - scrollable-area
dependents: []
ux_role: High-throughput real-time log tailing with smart auto-scroll pause and level filtering
---

# Log / Stream Viewer

## Purpose & UX Intent
Displays real-time streaming output (command stdout, build logs, structured events) inside a bounded pane without flickering or losing the user's reading place. Automatically follows new lines at the bottom (`tail` mode), **automatically pauses auto-follow the instant the user scrolls up** to inspect an earlier error, and provides a one-key jump back to live tailing.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `scrollable-area` (`bubbles/viewport`) for clipped rendering, `lipgloss` severity badges/colors, and `charmbracelet/log`-style structured level formatting.
- **Framework Layer Adds**:
  - **Ring Buffer / Bounded History**: Caps stored lines (e.g., max `5,000`–`10,000` entries) so long-running streams never exhaust memory or slow down `View()`.
  - **Smart Follow (`AutoFollow`) State Machine**:
    - Starts `Following = true`.
    - Any manual scroll-up (`↑`, `k`, `pgup`, mouse wheel up) sets `Following = false` and displays a clear `"PAUSED (G to resume)"` indicator.
    - Scrolling back to the bottom (`G`, `end`, or manual scroll to bottom) re-engages `Following = true`.
  - **Severity Filtering & Line Wrapping Toggle**: Filter by level (`ALL | INFO | WARN | ERROR`) and toggle soft-wrap vs. horizontal pan (`w`).

## Behavioral & Message Contract
- **State**:
  - `ID`: string (`FocusID`)
  - `Entries`: Ring buffer of `{ Timestamp, Level, Source, Message }` (or raw ANSI lines)
  - `MaxEntries`: `int`
  - `Following`: `bool`
  - `WrapLines`: `bool`
  - `MinLevel`: `LogLevel`
  - `Scroll`: `scrollable-area`
- **Messages**:
  - `AppendLogMsg{ StreamID, Entry }` / `AppendLogBatchMsg{ StreamID, Entries }` (batching prevents per-line render thrashing under heavy output!)
  - `ClearLogsMsg{ StreamID }`

## Focus & Keybind Integration
- Registers with `focus-manager` (`CapturesText = false`).
- When focused:
  - `↑`/`↓`/`pgup`/`pgdn`/mouse wheel → delegates to `scrollable-area` and updates `Following`.
  - `f` or `G`/`end` → jump to bottom and enable `Following = true`.
  - `w` → toggle line wrap vs. horizontal pan.
  - `1`–`4` or `l` → cycle severity filter.
  - `c` → clear view (with optional confirmation if destructive).

## Lip Gloss Styling & Layout Rules
- Level badges use `Theme` semantic colors + fixed-width tags so message columns align cleanly:
  - `INF` (`Info`), `WRN` (`Warning`), `ERR` (`Danger` bold), `DBG` (`TextMuted`).
- Timestamps rendered in `TextMuted`.
- When wrapped in `box-panel`, surfaces `"LIVE ●"` (`Success`) or `"PAUSED"` (`Warning`) in the panel's top/bottom border badge.

## Cross-Element Compatibility Notes
- **Terminal Backend (`terminal-backend`)**: Internal app diagnostics continue going to `$XDG_CACHE_HOME/terminal-user-interface/app.log`; `Log / Stream Viewer` renders *application-domain* streams safely inside Bubble Tea without touching raw stdout.
- **Scrollable Area (`scrollable-area`)**: Inherits vertical/horizontal scroll and scrollbar indicator.
- **Diff Renderer (`diff-renderer`)**: Batching rapid log arrivals (or throttling re-layout) keeps fixed frame height and smooth 60 FPS diffs.

## Edge Cases & Acceptance Criteria
1. **High-volume burst**: Appending 1,000 lines in a burst respects `MaxEntries` cap and does not freeze `Update()`/`View()`.
2. **Reading history during live stream**: Scrolling up immediately pauses auto-scroll so new incoming lines do not yank the viewport back to the bottom.
3. **Resuming live tail**: Scrolling all the way to the bottom or pressing `G` seamlessly resumes `Following = true`.
4. **ANSI sequences in raw logs**: Uses `x/ansi` safe truncation/wrapping so incomplete ANSI sequences in streamed output never corrupt terminal state.
