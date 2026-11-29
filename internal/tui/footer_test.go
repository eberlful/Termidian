package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestFooterRemainsVisibleWithStatus(t *testing.T) {
	m := update(New(), tea.WindowSizeMsg{Width: 120, Height: 12})
	m.status = "Notiz gespeichert"
	m.files = []string{"Notiz.md"}
	for _, tc := range []struct {
		name  string
		setup func(*Model)
		hint  string
	}{
		{"tree", func(m *Model) {}, "Enter: Öffnen"},
		{"reader", func(m *Model) { m.focus = 1 }, "e: Bearbeiten"},
		{"editor", func(m *Model) { m.editing = true }, "Ctrl+S: Speichern"},
		{"search", func(m *Model) { m.search = true }, "Esc: Schließen"},
		{"dialog", func(m *Model) { m.dialog = "quit" }, "V: Verwerfen"},
		{"help", func(m *Model) { m.help = true }, "Hilfe schließen"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			state := m
			tc.setup(&state)
			lines := strings.Split(ansi.Strip(state.View()), "\n")
			if len(lines) != state.height {
				t.Fatalf("got %d lines, want %d", len(lines), state.height)
			}
			if !strings.Contains(lines[len(lines)-1], tc.hint) {
				t.Fatalf("missing shortcut %q in footer %q", tc.hint, lines[len(lines)-1])
			}
			if !strings.Contains(lines[len(lines)-2], m.status) {
				t.Fatalf("status missing above footer: %q", lines[len(lines)-2])
			}
		})
	}
}
