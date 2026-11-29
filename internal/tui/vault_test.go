package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/eberlful/Termidian/internal/vault"
)

func TestOpenAndStaleResults(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "Grüße.md"), []byte("# Hallo\n\nText"), 0644); err != nil {
		t.Fatal(err)
	}
	v, err := vault.Open(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	m := New(v)
	m = update(m, tea.WindowSizeMsg{Width: 80, Height: 15})
	m = update(m, m.Init()())
	if len(m.files) != 1 {
		t.Fatalf("files %v", m.files)
	}
	var cmd tea.Cmd
	var model tea.Model
	model, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = model.(Model)
	if cmd == nil {
		t.Fatal("no load command")
	}
	loaded := cmd()
	m = update(m, loaded)
	if m.active != "Grüße.md" || !strings.Contains(m.viewport.View(), "Hallo") {
		t.Fatalf("active %q view %q", m.active, m.viewport.View())
	}
	m = update(m, loadMsg{id: m.loadID - 1, path: "old", content: "obsolete"})
	if m.active != "Grüße.md" {
		t.Fatal("stale load accepted")
	}
	model, cmd = m.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
	m = model.(Model)
	_ = cmd
	m = update(m, searchMsg{id: m.searchID - 1, files: []string{"old"}})
	if len(m.results) != 0 {
		t.Fatal("stale search accepted")
	}
	m = update(m, searchMsg{id: m.searchID, files: []string{"Grüße.md"}})
	if len(m.results) != 1 {
		t.Fatal("search not applied")
	}
	m = update(m, key("x"))
	if len(m.results) != 0 {
		t.Fatal("old search results selectable")
	}
}
func TestFuzzy(t *testing.T) {
	for _, tc := range []struct {
		s, q string
		want bool
	}{{"Wissen/Grüße.md", "wgü", true}, {"abc", "acb", false}, {"Äpfel.md", "äf", true}, {"abc", "", true}} {
		if fuzzy(tc.s, tc.q) != tc.want {
			t.Errorf("fuzzy(%q,%q)", tc.s, tc.q)
		}
	}
}
