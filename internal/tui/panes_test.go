package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestSidebarLayout(t *testing.T) {
	for _, width := range []int{59, 60, 80, 120} {
		m := update(New(), tea.WindowSizeMsg{Width: width, Height: 20})
		m.files = []string{"Projects/note.md"}
		m.active = "note.md"
		m.viewport.SetContent(strings.Repeat("Long note content\n", 40))
		for _, focus := range []int{0, 1} {
			m.focus = focus
			view := ansi.Strip(m.View())
			lines := strings.Split(view, "\n")
			if len(lines) != m.height || lipgloss.Width(view) > width {
				t.Fatalf("%d: frame exceeds terminal size", width)
			}
			if width >= 60 {
				if !strings.Contains(lines[1], "│") || !strings.Contains(lines[17], "│") || strings.Contains(view, "╭") {
					t.Fatalf("%d: expected a separator without frames: %q", width, view)
				}
				if m.viewport.Width != width-min(30, width/3)-3 || m.viewport.Height != 16 {
					t.Fatalf("incorrect reader dimensions: %dx%d", m.viewport.Width, m.viewport.Height)
				}
			} else if strings.Contains(view, "│") {
				t.Fatal("narrow layout should not show a separator")
			}
		}
	}
}
