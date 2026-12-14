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
main.go              entry point: program options, logging setup
internal/ui/
  model.go           Model: state, Update, View
  keys.go            keybindings (also feed the help footer)
  styles.go          palette and Lip Gloss styles
```

## UX conventions used

- Alt-screen, so the terminal is restored on exit.
- `?` toggles the full help; the footer always shows the essentials.
- `esc` backs out of sub-screens; `q` quits from the menu; `ctrl+c` always quits.
- Layout is re-centred on every `WindowSizeMsg`, so resizing works.
- Colors adapt to light and dark terminals.

## Adding a screen

1. Add a constant to `screen` in `model.go`.
2. Add a `xxxView()` method and a case in `View` and `handleKey`.
3. Add any new bindings to `keyMap` so they appear in the help.
