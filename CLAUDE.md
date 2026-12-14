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

There are currently no `_test.go` files. To run a single test once one exists:
`go test -run TestName ./internal/ui` (or `-run TestName/subtest` for subtests).

Logs go to `$XDG_CACHE_HOME/terminal-user-interface/app.log` (usually `~/.cache/...`). Because the TUI owns stdout/stderr, use `log` calls for debugging and `tail -f` that file. Do not `fmt.Print` from inside the app.

## Architecture

The app is a single Bubble Tea program. Understanding it means reading three files together:

- **`main.go`** builds the program: `tea.NewProgram(ui.New(), tea.WithAltScreen(), tea.WithMouseCellMotion())`, and sets up file-based logging before the program starts. Anything that touches the terminal must go through Bubble Tea, not around it.
- **`internal/ui/model.go`** is the whole Elm loop. `Model` holds all state; `Update` dispatches `tea.WindowSizeMsg` and `tea.KeyMsg`; `handleKey` runs global keys first (ctrl+c always quits, `q` quits only on the menu, `?` toggles full help), then delegates to `handleMenuKey` or per-screen handling by the `screen` enum. `View` picks a body by screen, wraps it in a header/box/footer, and centers it with `lipgloss.Place` over the full window size.
- **`internal/ui/keys.go`** is the single source of truth for keybindings. The footer and the `?` expanded help are both generated from `keyMap` via `ShortHelp`/`FullHelp`. Any new key handling must add a binding there, or it will not appear in help.
- **`internal/ui/styles.go`** holds the palette and Lip Gloss styles (adaptive for light/dark terminals). Views reference `styles.X`; do not hard-code colors in views.

Things that span the files and are easy to break:

- Menu selection is by **title string** (`switch menuItems[m.cursor].title`), not by index. Renaming a menu item silently breaks its action.
- The status line is cleared at the top of every key press in `Update`, so a status message lasts one keystroke.
- The main menu's `q` quit and the About screen's `esc`/`backspace`/`enter` back behavior are intentionally different by screen; keep that guard when adding screens.

`README.md` has the step-by-step for adding a screen.

## CHECKLIST.md

`CHECKLIST.md` is the working record of the UI elements we are designing and building (boxes, tables, modals, etc.; unchecked items are not yet implemented). For each element it holds the definition, the constraints considered, the requirements established, and the rules that apply. Entries must be written clearly enough that a system can read the description alone and accurately recreate the element. When implementing or discussing an element, update its entry in `CHECKLIST.md` to match, and check it off once it is built.

Each element we study and define also gets its own file in the `definition/` folder (e.g. `definition/box.md`), holding the full definition described above. `CHECKLIST.md` links to these files rather than repeating their contents.
