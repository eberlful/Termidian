package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/eberlful/Termidian/internal/config"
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
	configPath, err := config.DefaultPath()
	if err != nil {
		return fmt.Errorf("Konfigurationsverzeichnis: %w", err)
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		return err
	}
	v, err := vault.Open(path, cfg.IgnoreDirs)
	if err != nil {
		return err
	}
	defer v.Close()
	w, err := watcher.Open(v.Path(), cfg.IgnoreDirs...)
	if err != nil {
		return fmt.Errorf("Dateiüberwachung: %w", err)
	}
	defer w.Close()
	_, err = tea.NewProgram(tui.New(v).WithTheme(cfg.Theme).WithWatcher(w), tea.WithAltScreen()).Run()
	return err
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Termidian:", err)
		os.Exit(1)
	}
}
