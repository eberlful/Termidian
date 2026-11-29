package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func TestNavigationAppearance(t *testing.T) {
	m := update(New().WithTheme("notty"), tea.WindowSizeMsg{Width: 100, Height: 20})
	m.files = []string{"Projekte/Termidian.MD", "andere.md"}
	m.active = m.files[0]
	m.treeSelected = 1
	m.focus = 0
	view := ansi.Strip(m.View())
	for _, want := range []string{"Projekte › Termidian", "›▌", "LESEN ·"} {
		if !strings.Contains(view, want) {
			t.Fatalf("missing %q in %q", want, view)
		}
	}
	m.focus = 1
	view = ansi.Strip(m.View())
	if !strings.Contains(view, "▌   Termidian.MD") || strings.Contains(view, "›▌") {
		t.Fatalf("active note and focus not distinguished: %q", view)
	}
}
