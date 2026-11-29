package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestTagNavigation(t *testing.T) {
	m := New().WithTheme("notty")
	m.docs = append(m.docs, indexed("a.md", []byte("#titel #Projekt #projekt `#code`\n")), indexed("b.md", []byte("#projekt #zweites")))
	m = update(m, tea.WindowSizeMsg{Width: 80, Height: 20})
	m = update(m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("t")})
	if m.panel != "tags" || len(m.items) != 3 || m.items[0].label != "#projekt  ·  2 Notizen" {
		t.Fatalf("tags: %#v", m.items)
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.panel != "tagfiles" || len(m.items) != 2 || m.items[0].target != "a.md" || m.items[1].target != "b.md" {
		t.Fatalf("files: %#v", m.items)
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.panel != "tags" {
		t.Fatalf("escape: %s", m.panel)
	}
}

func TestActiveTagBadges(t *testing.T) {
	m := update(New().WithTheme("notty"), tea.WindowSizeMsg{Width: 100, Height: 20})
	m.active = "Notiz.md"
	m.activeTags = []string{"#projekt", "#wissen"}
	m.focus = 1
	if view := ansi.Strip(m.View()); !strings.Contains(view, "Notiz  #projekt  #wissen") {
		t.Fatalf("missing tags: %q", view)
	}
}
