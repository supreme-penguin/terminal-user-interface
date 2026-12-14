# Changelog

All notable changes to this project are documented here.
The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [v0.13.0] - 2026-12-14

Shared focus, list, and button pieces, completing the checklist's starting options.

### Added
- The Dashboard has a Connect or Disconnect button, whichever fits the current state (`enter`, or `u` / `x`).
- Dialogs have Cancel and Confirm buttons: `←`/`→` choose, `enter` presses. Destructive dialogs start on Cancel.
- Drive: shares can be selected. `U` stops sharing the selected one and the dialog names its folder; `enter` copies it into the form.
- Lists show a scrollbar when rows are hidden.

### Changed
- Logging out needs the word `logout` typed.
- `↑`/`↓` wrap around in forms, and the focused field's label is highlighted.

## [v0.12.0] - 2026-12-14

Find things faster: action search, file browser, and a better Peers view.

### Added
- Action search: `ctrl+p` (or `:` outside text fields) lists every tab, action, and read-only command. Choosing one does exactly what its key does, including the confirmation.
- File browser: `b` in Files picks files to send (`space` marks several) or the receive folder; `b` in Drive picks the folder to share. Typing filters, `←` goes to the parent folder.
- Peers: `/` filters by name, address, or OS.
- Exit nodes: `enter` starts or stops using the selected node, after confirmation. It warns when the node is offline.
- Files: `←`/`→` step through the peers, with a "1 of 3" count.

### Changed
- Peers shows the details beside the table in wide windows and below it in narrow ones. Ping results and the port prompt come first in the details.

### Fixed
- File paths with spaces work, quoted (`"my photo.jpg"`) or escaped (`my\ photo.jpg`). Folders with spaces can be shared in Drive.
- The selected peer, and the peer that files go to, stay the same when machines join or leave. Before, a status update could move the choice to a different machine.
- Applying a preference from one tab keeps other staged changes.

## [v0.11.0] - 2026-12-14

Shared pieces: status bar, toasts, scrolling, and real dialogs.

### Added
- Status bar on every tab: connection state, machine name, exit node in use, unapplied changes, and the time of the last update.
- Toasts: the outcome of an action shows in the bottom-right corner from any tab. `esc` dismisses them. Errors stay longer and also remain in their tab.
- Scroll area with a scrollbar for command output, diagnostics, serve entries, and shares. `pgup`/`pgdn`, `home`/`end`, and the mouse wheel scroll. Nothing is cut at 8 or 12 lines any more.
- Number keys `1`–`9` and `0` jump to a tab; the tab bar shows the numbers.
- `esc` cancels a running command in the Commands tab.

### Changed
- Dialogs are drawn over the dimmed screen instead of replacing the body.
- The Commands tab shows output beside the list (below it in a narrow window). In a 24-row window the output used to be off-screen.
- The footer lists the active tab's keys before the less urgent global ones, and only the keys that work while a field takes text.
- Tables adapt to the window width. The name column takes the spare space, and columns drop from the right when there is no room.

### Fixed
- An unrecognised CLI failure shows what the CLI printed instead of "unknown".
- A table that was empty for a moment keeps a selected row when its rows come back.
- Tabs in CLI output keep their columns aligned.

## [v0.10.0] - 2026-12-14

Safer actions and clearer feedback.

### Added
- Quitting with unapplied preference changes asks first. The Preferences tab title counts them, so they are visible from every tab.
- Publishing a port with funnel needs the port number typed; resetting serve needs the word `reset`. The reset dialog lists every address that will stop working.
- Preferences explains the selected row in one line.
- Netcheck shows relay names ("New York City") instead of region numbers. Netcheck, DNS status, and ping results show when they were read.
- `r` also re-reads preferences, accounts, serve settings, and shares. The same happens when the daemon comes back after failing.

### Changed
- `enter` cancels destructive dialogs (disconnect, log out, remove account, unshare, the SSH risk prompt, quit with changes). Only `y` confirms them.
- Connect asks for confirmation, like every other action that changes the tailnet.
- In the Commands filter, the first `esc` stops typing and the second clears the text.
- The account-switch dialog says that switching is an alpha feature.

### Fixed
- The Peers and Exit nodes tables lost the State text and the start of the Path text on color terminals.
- Funnel ingress nodes no longer appear as peers, in the peer count, or as file targets. `tailscale status` hides them too.
- The Commands list columns line up.
- A tab whose first load failed shows the error and recovers, instead of staying on "Loading…" or on the old error.
- Old results are cleared when they no longer apply: file results on editing an input, session results on selecting another peer.

## [v0.9.2] - 2026-12-14

### Added
- `[` and `]` switch to the previous and next tab when no text field has focus. They are a fallback for terminals that do not send `shift+tab`. In a text field they are typed as normal characters.

## [v0.9.1] - 2026-12-14

Fixes from first use: full-screen layout and tab navigation.

### Fixed
- The app fills the whole terminal. The title and tab bar span the width, and the body box takes the remaining rows and columns. Previously the layout was centred with a margin on every side.
- `shift+tab` (and `tab`) switch tabs even while a text field has focus. Previously text fields captured them, so the user could get stuck in a field.
- The footer is cut to the window width, so the keybind line no longer overflows narrow terminals.
- The tab bar counts the separator spaces, so it no longer overflows its budget.

### Docs
- `definition/tabs.md`: navigation and tab-bar decisions, as built.
- `definition/keybind-hints.md` and `definition/box-panel.md`: as-built decisions for the footer and the full-screen box.

## [v0.9.0] - 2026-12-14

Completes the command palette so it covers the CLI's read-only surface.

### Added
- Palette commands: `lock log`, `exit-node suggest`, `serve status`, `funnel status`, `drive list`, `switch --list`, `licenses`, and two lookups that take a value: `whois <ip>` and `dns query <name>`.
- Argument prompt: a command that needs a value asks for it. The value must pass `ValidTarget`, so one starting with a dash never reaches the CLI.
- Tests: the read-only guard now lists each verb's allowed sub-commands and flags; argument commands run with the typed value; flag-like values are refused.

### Notes
- Lock management and service management are still not in the app. They change security state and need their own confirmations.
- The palette cannot run state-changing commands; the guard test enforces this.

## [v0.8.0] - 2026-12-14

Phase 8: command palette, tailnet lock, and services (read-only).

### Added
- Commands tab: a filterable list of read-only commands (`status`, `version`, `whoami`, `ip`, `netcheck`, `dns status`, `metrics print`, `exit-node list`, `lock status`, `service list`). `/` filters, `enter` runs the selected one. Output is shown with its exit status, so `exit-node list` reporting "no exit nodes" with status 1 is shown as output, not as an error.
- Tailnet lock state and the Tailscale Services this node can reach are available through the palette.
- `CHECKLIST.md`: built elements are checked off, and an implementation-status section names where each one lives and what is still partial.

### Notes
- The palette cannot run state-changing commands. `tailscale.ReadOnlyCommands` is the only list it uses, and a test fails if a write command is added.
- Lock management (init, add, sign, disable) and services management are not in the app yet; they change tailnet security state and need their own confirmations.

## [v0.7.0] - 2026-12-14

Phase 7: serve, funnel, drive, and certificates.

### Added
- Serve tab: lists what this node shares (`serve status --json`), with public Funnel entries flagged `PUBLIC`. `s` shares a port on the tailnet, `f` publishes a port on the internet, `c` writes a TLS certificate and key, and `X` resets serve settings. Each one asks first; `f` names the public URL.
- Drive tab: lists shares (`drive list`), `s` shares a folder under a checked name, `U` stops sharing a name, `l` reloads. Share names and folders are checked before the CLI runs.
- Tab bar scrolls around the active tab on narrow terminals, so all tabs stay reachable.
- `tailscale` package: `ServeStatus`, `ServeStart`, `ServeReset`, `CertFiles`, `DriveList`, `DriveShare`, `DriveUnshare`, `ValidShareName`, with tests.

### Changed
- Text fields use a static cursor (`newInput`). The blink timer made tests slow and redraws the screen for no benefit in a form.

### Notes
- Drive depends on the tailnet's `drive:share` ACL attribute. Without it, the tab shows the CLI's message with the operator hint.
- Certificates are written to `~/tailscale-certs/`, and the key file is written with the same permissions as the other files there.

## [v0.6.0] - 2026-12-14

Phase 6: remote sessions (ssh and nc).

### Added
- Peers tab: `s` opens an interactive `tailscale ssh` session to the selected peer. The terminal is handed to the session and the TUI resumes when it ends.
- Peers tab: `c` asks for a port, then runs `tailscale nc <peer> <port>` interactively (same handoff).
- Input checks: a host with a leading dash or whitespace is refused, and a port must be a number from 1 to 65535. Both are refused before any process starts.
- `tailscale` package: `SSHCommand` and `NCCommand` build the commands; `ValidTarget` and `ValidPort` check input.

### Notes
- Sessions use the local default user. Choosing another user is not supported yet.
- The UI tests can't exercise a real session. They check that the handoff command is created, that bad input is refused, and that the session end is reported.

## [v0.5.0] - 2026-12-14

Phase 5: file transfers and accounts.

### Added
- Files tab: pick an online peer, list the files to send, and `s` to send them (`tailscale file cp`). Paths are checked before the CLI runs. `g` moves inbox files into a folder (`tailscale file get --conflict=rename`). A spinner shows work in progress.
- Accounts tab: lists logged-in accounts from `tailscale switch --list --json`; `enter` switches (confirmed), `R` removes an account from this machine (confirmed).
- `tailscale` package: `SendFiles`, `ReceiveFiles`, `Accounts`, `SwitchAccount`, `RemoveAccount`, and `ParseAccounts`.

### Notes
- No progress bar yet. `file cp` prints progress on stderr, but its format was not captured (no second device to test with), so the copy runs with progress off and reports the result.
- Account switching is alpha in the CLI. The tab shows the CLI error and a note when it is unavailable.
- The tab bar now has seven tabs and needs about 80 columns; narrower terminals will clip it.

## [v0.4.0] - 2026-12-14

Phase 4: preferences and connection control.

### Added
- Preferences tab: toggles (accept DNS, accept routes, shields up, SSH server, auto update), exit node (cycles through the machines offering to be one), netfilter mode, and hostname (text edit).
- Changes are staged. `a` shows a before→after diff in a confirmation before anything runs.
- Risk handling: if the CLI refuses a change without `--accept-risk`, the app asks before retrying with `--accept-risk=lose-ssh`.
- Connection controls: `u` connects (`tailscale up`); `x` disconnects and `L` logs out, both behind a confirmation.
- Confirmation modal, which takes every key until answered.
- Tab-level text capture: while a text field is focused, global keys such as `q` are typed, not handled.
- `tailscale` package: `Set` (with `--accept-risk`), `Up`, `Down`, `Logout`, and tests for argument building and risk classification.

### Notes
- Exit node is a cycle, not a dropdown list; a list picker is a later refinement.
- Tests cover the full flow on a fake runner, including the case where a declined confirmation runs nothing.

## [v0.3.0] - 2026-12-14

Phase 3: read-only diagnostics.

### Added
- Peers tab: table of the other machines (name, address, OS, state, path) with a detail pane for the selected one (DNS name, addresses, traffic, last seen, key expiry). `p` pings the selected peer and shows the result (replies, average latency, direct or relayed).
- Exit nodes tab: machines that offer to be exit nodes, with the one in use marked. Read-only; choosing one comes with Preferences.
- Diagnostics tab: `n` runs `netcheck` (UDP, IPv4/IPv6, captive portal, preferred DERP region, fastest regions); `d` shows `dns status`.
- `tailscale` package: `Netcheck`, `DNSStatus`, `Ping` with a parser for `pong from … via …` replies, and `RunTimeout` for slow commands.
- Tests for ping parsing (including relayed and no-reply cases), netcheck parsing with its warning line, and the UI flows.

### Changed
- One status poll now serves every tab. Polling moved from the dashboard to the root model, so the CLI is not queried once per tab.
- Key messages go to the active tab; the footer shows the global keys plus the active tab's keys.

### Notes
- `ping` output is parsed after the command finishes, not streamed. Streaming needs a runner that reads output incrementally; this is planned with the remote-session work.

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
