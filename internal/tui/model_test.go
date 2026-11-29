package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

func key(s string) tea.KeyMsg           { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
func update(m Model, msg tea.Msg) Model { result, _ := m.Update(msg); return result.(Model) }

func TestPaletteAndFocus(t *testing.T) {
	m := New()
	m = update(m, tea.KeyMsg{Type: tea.KeyCtrlP})
	m = update(m, key("Fokus"))
	if len(m.matches()) != 1 {
		t.Fatalf("matches: %v", m.matches())
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.focus != 1 || m.palette {
		t.Fatal("command not executed")
	}
	m = update(m, key("?"))
	if !m.help {
		t.Fatal("help not opened")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.help {
		t.Fatal("help not closed")
	}
}

func TestLayoutBounds(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 1, Height: 1}, {Width: 20, Height: 5}, {Width: 80, Height: 24}} {
		m := update(New(), size)
		for _, state := range []Model{m, update(m, tea.KeyMsg{Type: tea.KeyCtrlP}), update(m, key("?"))} {
			view := state.View()
			if len(strings.Split(view, "\n")) > size.Height || lipgloss.Width(view) > size.Width {
				t.Fatalf("%dx%d: %q", size.Width, size.Height, view)
			}
		}
	}
}
