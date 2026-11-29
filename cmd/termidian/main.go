package main

import (
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/eberlful/Termidian/internal/tui"
)

func main() {
	if len(os.Args) != 1 {
		fmt.Fprintln(os.Stderr, "Termidian: Vault-Pfade werden noch nicht unterstützt")
		os.Exit(2)
	}
	if _, err := tea.NewProgram(tui.New(), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "Termidian:", err)
		os.Exit(1)
	}
}
