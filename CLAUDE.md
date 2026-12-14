# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Commands

Go 1.25 module `terminal-user-interface`. Common tasks are `Makefile` targets.

```sh
make run      # go run .
make build    # binary at bin/tui
make test     # go test ./...
make vet      # go vet ./...
make fmt      # gofmt -s -w .
make tidy     # go mod tidy
```

Run a single test with `go test -run TestName ./internal/ui` (or `-run TestName/subtest`).
Tests never touch a real tailnet: `internal/tailscale` tests use `FakeRunner` and fixtures in `testdata/`.

## Versioning and releases

Semantic versioning, tagged `vX.Y.Z` on the commit that ships. `CHANGELOG.md` (Keep a Changelog format) gets an entry per release; `v0.0.0` is the starter baseline. Work happens on `feat/tailscale-tui`, pushed to `origin` after each phase.

Logs go to `$XDG_CACHE_HOME/terminal-user-interface/app.log` (usually `~/.cache/...`). Because the TUI owns stdout/stderr, use `log` calls for debugging and `tail -f` that file. Do not `fmt.Print` from inside the app.

## Architecture

The app is a Bubble Tea program that is a Tailscale client. It has two layers with a hard boundary between them:

- **`internal/tailscale/`** wraps the `tailscale` CLI and imports nothing from the UI. `Runner` executes commands (`ExecRunner` for the real binary, `FakeRunner` for tests). `Client` returns typed results and gives every call a deadline, because a stopped `tailscaled` hangs rather than failing. `Classify` turns failures into `*Error` values with a `Kind` and a `Hint`. Shell out to the CLI; do not talk to the daemon socket directly.
- **`internal/ui/`** is the Elm loop. `main.go` builds the program with `ui.New(tailscale.NewClient())`. `Model` (in `model.go`) owns the single status poll (`status --json` every 3 s), the top-level tabs, and the global keys. It passes each poll result to every tab as a `statusMsg`, and renders tabs with a shared `snapshot`. Each tab implements the `tab` interface in `tab.go` (`title`, `update`, `resize`, `view`, `help`, `capturing`). Non-key messages go to every tab, and each tab ignores messages it does not own. Key messages that are not global go to the active tab only. On-demand work (ping, netcheck, DNS status) is a `tea.Cmd` that returns its own message type to the tab that asked.
- **`internal/ui/keys.go`** is the single source of truth for keybindings. The footer and `?` help come from `keyMap`, so new keys must be added there.
- **`internal/ui/styles.go`** holds the palette and Lip Gloss styles. Views reference `styles.X`; do not hard-code colors in views.

- **Shared pieces** in `internal/ui`: `layout.go` (`fit`, `overlay`, `split`, `fitColumns`), `scroll.go` (`scrollArea`), `toast.go` (`notify`, `notifyError`), `statusbar.go`, `focus.go` (`focusGroup`, `fieldRow`), `list.go` (`listMenu`), `button.go`, `picker.go` (file browser). Use these before writing new layout code. Report the outcome of background work with a toast, so it is seen from any tab.

Things that are easy to break:

- Sizes come from `resize`, never from constants. `TestEveryTabFitsTheWindow` checks every tab at three window sizes.
- A command that returns a message no tab handles fails silently. Tab-owned messages (`pingMsg`, `netcheckMsg`, `dnsMsg`) must be matched in the owning tab's `update`.
- Tab-specific keys go in `keyMap` in `keys.go` and are listed by the tab's `help()`, so the footer shows only the keys that work on the current tab.
- A tab that takes typed text returns `true` from `capturing()`. While it does, the root model skips global keys (`q`, `?`, `tab`, `r`) and sends them to the tab; only `ctrl+c` still quits. A modal (`modal.go`) takes every key until answered, with `ctrl+c` still quitting.
- Anything that changes the tailnet goes through a confirmation modal. Preferences stage changes and show a before→after diff first; `--accept-risk` is only added after the user agrees to the risk prompt. Pick the modal strength by cost: plain, `danger: true` (starts on Cancel, so `enter` cancels), or `confirmWord` (the user types a word) for public or wipe-everything actions.
- Table cells must be plain text. `bubbles/table` cuts cells without understanding ANSI codes, so a styled cell loses its text on color terminals (tests run without color and will not show it).
- Iterate peers with `Status.Machines()`, not `Status.Peer`, which includes funnel ingress nodes.
- A tab that fetches its own data must handle `refreshMsg` (sent on `r`, and when the daemon recovers).

`README.md` has the step-by-step for adding a tab. Peers and exit nodes are sorted by host name, so the table cursor starts on the first name alphabetically, not on the first peer the CLI printed.
Transfers: `file cp` is run with `--update-interval=0`, so the UI shows a spinner and the outcome, not a progress bar. Progress needs the CLI's stderr progress format captured from a real transfer first.
Interactive commands (`ssh`, `nc`) run through `tea.ExecProcess`, which releases the terminal; their inputs are checked by `ValidTarget`/`ValidPort` first, because a value starting with `-` would be read as a flag.
The Commands tab runs only `tailscale.ReadOnlyCommands`; `palette_test.go` fails if a state-changing verb is added. Keep it that way: writes belong in a tab with confirmations.
The `ctrl+p` palette (`palette.go`) is different: it offers every action by replaying the tab's own key, built from `help()`. Never call a client method from it, or the confirmation is skipped.
Lists that a poll refreshes must keep the same item selected (see `showPeers`, `setHosts`), so an action never hits a different machine than the one the user picked.
Text fields are built with `newInput()` (static cursor), not `textinput.New()`; the blinking cursor's timer slowed the UI tests by seconds.
Public or destructive actions (funnel, reset, cert, unshare, remove) must name the exact URL or path in their confirmation.
Tests that send commands must not run the polling tick (`tea.Tick` sleeps); drive `Update` directly, as `prefs_test.go` does.

## CHECKLIST.md

`CHECKLIST.md` is the working record of the UI elements we are designing and building (boxes, tables, modals, etc.; unchecked items are not yet implemented). For each element it holds the definition, the constraints considered, the requirements established, and the rules that apply. Entries must be written clearly enough that a system can read the description alone and accurately recreate the element. When implementing or discussing an element, update its entry in `CHECKLIST.md` to match, and check it off once it is built.

Each element we study and define also gets its own file in the `definition/` folder (e.g. `definition/box.md`), holding the full definition described above. `CHECKLIST.md` links to these files rather than repeating their contents.
