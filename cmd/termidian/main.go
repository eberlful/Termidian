package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/eberlful/Termidian/internal/tui"
	"github.com/eberlful/Termidian/internal/vault"
	"github.com/eberlful/Termidian/internal/watcher"
)

func run() error {
	if len(os.Args) > 2 {
		return fmt.Errorf("Aufruf: termidian [vault-pfad]")
	}
	path := "."
	if len(os.Args) == 2 {
		path = os.Args[1]
	}
	v, err := vault.Open(path, nil)
	if err != nil {
		return err
	}
	defer v.Close()
	w, err := watcher.Open(v.Path())
	if err != nil {
		return fmt.Errorf("Dateiüberwachung: %w", err)
	}
	defer w.Close()
	_, err = tea.NewProgram(tui.New(v).WithWatcher(w), tea.WithAltScreen()).Run()
	return err
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Termidian:", err)
		os.Exit(1)
	}
}
