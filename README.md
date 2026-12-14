# terminal-user-interface

A terminal UI starter built with the [Charm](https://charm.land) stack.

| Library | Role |
|---|---|
| [Bubble Tea](https://github.com/charmbracelet/bubbletea) | Event loop and Elm-style model (`Init` / `Update` / `View`) |
| [Bubbles](https://github.com/charmbracelet/bubbles) | Components: keybindings (`key`), help footer (`help`) |
| [Lip Gloss](https://github.com/charmbracelet/lipgloss) | Layout, borders, colors (adaptive for light/dark) |
| [Log](https://github.com/charmbracelet/log) | Structured logging to a file (keeps stdout clean for the TUI) |

## Run

```sh
make run        # or: go run .
make build      # binary at bin/tui
```

Logs are written to `$XDG_CACHE_HOME/terminal-user-interface/app.log`
(usually `~/.cache/terminal-user-interface/app.log`).

## Layout

```
main.go                      entry point: program options, logging, client
internal/tailscale/          CLI wrapper (no UI imports): runner, client, types, errors
internal/ui/
  model.go                   root Model: tabs, global keys, View
  tab.go                     the tab interface
  dashboard.go               Dashboard tab: status summary
  peers.go                   Peers tab: table, detail pane, ping
  exitnodes.go               Exit nodes tab: machines offering exit
  diagnostics.go             Diagnostics tab: netcheck, DNS status
  commands.go                Commands tab: read-only command palette
  prefs.go                   Preferences tab: staged edits, apply, connect/disconnect
  files.go                   Files tab: send to a peer, receive from inbox
  accounts.go                Accounts tab: list, switch, remove
  serve.go                   Serve tab: serve, funnel, certificates
  drive.go                   Drive tab: share folders
  input.go                   text fields (static cursor)
  modal.go                   confirmation dialog
  layout.go                  fit, overlay, split panes, table columns
  scroll.go                  scrollable text with a scrollbar
  toast.go                   short outcome messages
  statusbar.go               connection state strip
  palette.go                 ctrl+p action search
  focus.go                   which control has focus
  list.go                    selectable list
  button.go                  buttons
  picker.go                  file and folder browser
  keys.go                    keybindings (also feed the help footer)
  styles.go                  palette and Lip Gloss styles
```

## UX conventions used

- Alt-screen, so the terminal is restored on exit.
- `tab` / `shift+tab` switch tabs (wrapping, and also from inside text fields); `1`–`9` and `0` jump to a tab; `r` refreshes; `?` toggles the full help; `q` or `ctrl+c` quits.
- `ctrl+p` (or `:`) searches every action in the app.
- Peers: `/` filters, `p` pings the selected peer. Diagnostics: `n` runs netcheck, `d` reads DNS status.
- Commands: `/` filters the read-only list, `enter` runs the selected command.
- Peers: `s` opens an SSH session; `c` connects to a port with `tailscale nc` (both hand the terminal to the CLI until they end).
- Serve: `s` shares a port on the tailnet, `f` publishes it on the internet, `c` fetches a certificate, `X` resets. Drive: `s` shares a folder, `U` stops sharing, `l` reloads.
- Exit nodes: `enter` starts or stops using the selected node.
- Files: `←`/`→` pick a peer, `b` browses for files or the folder, `enter` edits a path, `s` sends, `g` receives into the folder.
- Accounts: `enter` switches to the selected account, `R` removes it from this machine (both confirmed).
- Preferences: `enter` changes a value, `a` reviews and applies staged changes, `esc` discards them. `u` connects, `x` disconnects, `L` logs out, all after confirmation.
- Dialogs: `y` confirms, `n` or `esc` cancels, `←`/`→` choose a button. Destructive ones start on Cancel; funnel, serve reset, and log out ask for a typed word.
- Errors show the failure kind and a hint for the next step.
- `pgup`/`pgdn` and the mouse wheel scroll long text; `esc` dismisses messages.
- Layout is re-centred on every `WindowSizeMsg`, so resizing works.
- Colors adapt to light and dark terminals.

## Adding a tab

1. Create a type that implements `tab` (see `tab.go`) in its own file under `internal/ui/`.
2. Add it to the slice in `ui.New`.
3. Add any new bindings to `keyMap` so they appear in the help.
4. Put CLI calls in `internal/tailscale` and test them with `FakeRunner`.
