package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/eberlful/Termidian/internal/config"
	"github.com/eberlful/Termidian/internal/tui"
	"github.com/eberlful/Termidian/internal/vault"
	"github.com/eberlful/Termidian/internal/watcher"
)

func run() error {
	if len(os.Args) > 1 && os.Args[1] == "capture" {
		return capture(os.Args[2:], os.Stdin, os.Stdout)
	}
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
func capture(args []string, in *os.File, out io.Writer) error {
	path := "."
	var text string
	var hasText bool
	for i := 0; i < len(args); i++ {
		if args[i] == "--vault" {
			if i+1 >= len(args) {
				return fmt.Errorf("--vault benötigt einen Pfad")
			}
			i++
			path = args[i]
		} else if hasText || strings.HasPrefix(args[i], "--") {
			return fmt.Errorf("Aufruf: termidian capture [--vault pfad] [text]")
		} else {
			text = args[i]
			hasText = true
		}
	}
	info, err := in.Stat()
	if err != nil {
		return err
	}
	if info.Mode()&os.ModeCharDevice == 0 {
		data, err := io.ReadAll(in)
		if err != nil {
			return err
		}
		if hasText && len(data) > 0 {
			return fmt.Errorf("Text und stdin können nicht kombiniert werden")
		}
		if !hasText {
			text = string(data)
		}
	}
	if strings.TrimSpace(text) == "" {
		return fmt.Errorf("leere Eingabe")
	}
	configPath, err := config.DefaultPath()
	if err != nil {
		return err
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
	name, err := v.Capture([]byte(text))
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(out, name)
	return err
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Termidian:", err)
		os.Exit(1)
	}
}
