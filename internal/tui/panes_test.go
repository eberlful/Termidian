package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestFramedPanes(t *testing.T) {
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
				if strings.Count(lines[1], "╭") != 2 || strings.Count(lines[17], "╰") != 2 {
					t.Fatalf("%d: missing complete pane borders: %q", width, view)
				}
				if m.viewport.Width != width-width/3-3 || m.viewport.Height != 14 {
					t.Fatalf("incorrect reader dimensions: %dx%d", m.viewport.Width, m.viewport.Height)
				}
			} else if strings.Contains(view, "╭") {
				t.Fatal("narrow layout should remain unframed")
			}
		}
	}
}
