package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/eberlful/Termidian/internal/vault"
)

func TestHistoryNavigation(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"a.md", "b.md", "c.md"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(strings.Repeat("Zeile\n\n", 80)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	v, err := vault.Open(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	m := update(New(v), tea.WindowSizeMsg{Width: 80, Height: 10})
	open := func(action string) {
		t.Helper()
		cmd := m.request(action)
		if cmd == nil {
			t.Fatal("missing command", action)
		}
		m = update(m, cmd())
	}
	open("open:a.md")
	m.viewport.SetYOffset(10)
	open("open:b.md")
	open("open:c.md")
	open("history-back")
	open("history-back")
	if m.active != "a.md" || m.viewport.YOffset != 10 {
		t.Fatalf("%s offset %d", m.active, m.viewport.YOffset)
	}
	open("open:c.md")
	if len(m.history) != 2 || m.history[1].path != "c.md" {
		t.Fatalf("history: %#v", m.history)
	}
	m.editing = true
	m.editor.SetValue("ungespeichert")
	if m.request("history-back") != nil || m.dialog != "history-back" {
		t.Fatal("dirty transition not deferred")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.historyPos != 1 || m.active != "c.md" {
		t.Fatal("cancel changed history")
	}
}
