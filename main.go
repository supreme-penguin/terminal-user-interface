// Command terminal-user-interface is a terminal app built with the Charm stack
// (Bubble Tea, Bubbles, Lip Gloss, and Log).
package main

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/log"

	"terminal-user-interface/internal/tailscale"
	"terminal-user-interface/internal/ui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run() error {
	// Logs go to a file: writing to stdout/stderr would corrupt the TUI.
	closeLog, err := setupLogging()
	if err != nil {
		return err
	}
	defer closeLog()

	p := tea.NewProgram(
		ui.New(tailscale.NewClient()),
		tea.WithAltScreen(),       // full-screen, restores terminal on exit
		tea.WithMouseCellMotion(), // mouse wheel support
	)
	_, err = p.Run()
	return err
}

func setupLogging() (func(), error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		dir = os.TempDir()
	}
	dir = filepath.Join(dir, "terminal-user-interface")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	f, err := os.OpenFile(filepath.Join(dir, "app.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	log.SetOutput(f)
	log.SetReportTimestamp(true)
	log.Info("starting")
	return func() { _ = f.Close() }, nil
}
