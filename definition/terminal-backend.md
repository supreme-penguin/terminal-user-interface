---
id: terminal-backend
name: Terminal Backend
category: Core Architecture & Utilities
priority: 4
status: draft
charm_mapping: runtime_native
charm_packages:
  - github.com/charmbracelet/bubbletea
  - github.com/charmbracelet/lipgloss
  - github.com/charmbracelet/colorprofile
  - github.com/charmbracelet/log
  - github.com/muesli/termenv
dependencies: []
dependents:
  - event-loop
  - diff-renderer
  - theme-style-engine
ux_role: Reliable terminal setup, clean exit restoration, and adaptive color capability detection
---

# Terminal Backend

## Purpose & UX Intent
Ensures the application behaves like a polished, respectful terminal citizen: it enters alternate screen cleanly, restores the user's terminal state on exit or panic, detects light/dark background and color capabilities accurately, and keeps diagnostic output out of stdout/stderr so the UI never tears or glitches.

## Charm Capabilities & Extension Boundary
- **Provided by Charm**: `tea.NewProgram` options (`tea.WithAltScreen()`, `tea.WithMouseCellMotion()`), terminal raw-mode management, `SIGWINCH` resize detection, `termenv` / `colorprofile` background & color-depth detection (supporting `lipgloss.AdaptiveColor`), and `charmbracelet/log` for structured logging.
- **Framework Layer Adds**:
  - Standardized startup options contract (alt-screen, mouse cell motion, bracketed paste, optional TTY fallback behavior).
  - Guaranteed file-backed logging setup (`$XDG_CACHE_HOME/terminal-user-interface/app.log` per `main.go`) so components never write directly to `stdout`/`stderr`.
  - Normalized capability profile (`TrueColor | ANSI256 | ANSI16 | Ascii` + `HasDarkBackground`) exposed to `theme-style-engine` and `diff-renderer`.

## Behavioral & Message Contract
- **Startup Initialization**:
  1. Configure `charmbracelet/log` output to a rotating/append log file before initializing the Bubble Tea program.
  2. Detect terminal capabilities (color profile, dark/light background, Unicode/box-drawing safety) before first render.
  3. Launch `tea.Program` with `WithAltScreen` and `WithMouseCellMotion`.
- **Runtime Signals**:
  - Emits initial and subsequent `tea.WindowSizeMsg` into `event-loop` on start and terminal resize.
  - Translates raw terminal input into `tea.KeyMsg` and `tea.MouseMsg` (including wheel scroll and click coordinates).
- **Shutdown / Cleanup**:
  - Always restores cooked terminal mode, cursor visibility, mouse tracking off, and primary screen buffer on normal quit (`tea.Quit`), `ctrl+c`, or error exit.

## Focus & Keybind Integration
- Does not participate in `focus-manager` directly.
- Preserves raw key distinctions (e.g., `esc`, `tab`, `shift+tab`, `ctrl+c`, modifier keys) and mouse wheel/click events needed by `event-loop` and `scrollable-area`.

## Lip Gloss Styling & Layout Rules
- Supplies the active `termenv.Profile` / `colorprofile` and background polarity (`Light` vs. `Dark`) used by `lipgloss.AdaptiveColor` inside `theme-style-engine`.
- Must never emit raw ANSI escape sequences from components directly; all ANSI styling flows through Lip Gloss and `x/ansi`.

## Cross-Element Compatibility Notes
- **Event Loop (`event-loop`)**: Feeds `tea.WindowSizeMsg`, `tea.KeyMsg`, `tea.MouseMsg` into `Update` and executes returned `tea.Cmd` side effects.
- **Diff Renderer (`diff-renderer`)**: Owns the underlying TTY output writer and cursor hiding/showing during frames.
- **Theme / Style Engine (`theme-style-engine`)**: Queries capability profile to choose adaptive colors and ASCII/Unicode border fallbacks.
- **Log / Stream Viewer (`log-stream-viewer`)**: Internal debug logs go to file via `charmbracelet/log`; `log-stream-viewer` displays in-app structured streams/logs without colliding with `stdout`.

## Edge Cases & Acceptance Criteria
1. **Non-TTY / piped output**: Fails gracefully with a clear error message rather than hanging or corrupting raw mode.
2. **No-color (`NO_COLOR=1`) or 16-color terminals**: Reports degraded color profile to `theme-style-engine` so styles remain readable via bold/reverse/borders.
3. **Zero stdout/stderr pollution**: Components have zero direct `fmt.Print*` calls; all debug diagnostics route to the log file.
4. **Clean terminal restoration**: Exiting via `q`, `ctrl+c`, or error leaves the shell prompt clean with cursor visible and mouse reporting disabled.
