# Changelog

All notable changes to this project are documented here.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v0.2.0] - 2026-12-14

Phase 2: UI shell and the read-only dashboard.

### Added
- Tab architecture: each screen implements the `tab` interface; the root model routes messages to tabs.
- Dashboard tab: polls `tailscale status --json` every 3 s and shows state, this machine, Tailscale IPs, tailnet, peers online, and version.
- `r` refreshes now; `tab` / `shift+tab` switch tabs.
- Error panel with the failure kind and a hint (daemon down, permission denied, and so on). Keeps the last known state visible when a poll fails.
- Tests for key handling, help toggling, rendering, and error display.

### Changed
- The starter menu (Hello, Settings, About) is replaced by the tab bar. `q` now quits from any screen; this will be guarded once a screen has text input.
- `ui.New` takes a `*tailscale.Client`.

## [v0.1.0] - 2026-12-14

Phase 1: foundation for the Tailscale client. No UI changes yet.

### Added
- `internal/tailscale` package with no UI imports:
  - `Runner` interface, `ExecRunner` (runs the real `tailscale` binary), and `FakeRunner` for tests.
  - `Client` with `Status`, `Prefs`, `Version`, and `IPs`. Every call has a deadline, because a stopped `tailscaled` hangs instead of failing.
  - `Classify` maps failures to kinds (not installed, timeout, daemon down, permission, needs login, risk prompt, unknown), each with a hint.
  - Typed `Status`, `Peer`, and `Prefs` decoders, plus `StripNonJSON` for commands that print log lines before JSON.
- Table-driven and fixture tests with fake names and IPs (`internal/tailscale/testdata`).

## [v0.0.0] - 2026-12-14

Starter baseline (commits `a643720`, `2b150c2`, `a74bcd4`).

### Added
- Bubble Tea app with a menu (Hello, Settings, About, Quit) and an About screen.
- Keybindings, help footer, and Lip Gloss palette with light/dark styles.
- File-based logging to `$XDG_CACHE_HOME/terminal-user-interface/app.log`.
- Makefile targets: `run`, `build`, `test`, `vet`, `fmt`, `tidy`, `clean`.
- UI element definitions in `definition/` and the `CHECKLIST.md` index.
