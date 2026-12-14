# Changelog

All notable changes to this project are documented here.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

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
