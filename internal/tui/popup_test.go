package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

func TestSearchPopups(t *testing.T) {
	for _, size := range []tea.WindowSizeMsg{{Width: 100, Height: 24}, {Width: 30, Height: 8}, {Width: 1, Height: 1}} {
		for _, kind := range []string{"search", "full", "palette"} {
			m := update(New().WithTheme("notty"), size)
			m.files = []string{"background.md"}
			m.active = "background.md"
			m.selected = 19
			for i := 0; i < 20; i++ {
				label := fmt.Sprintf("result-%02d", i)
				m.results = append(m.results, label)
				m.items = append(m.items, item{label: label})
			}
			switch kind {
			case "search":
				m.search = true
			case "full":
				m.panel = "full"
			case "palette":
				m.palette = true
				m.selected = 0
			}
			view := m.View()
			plain := ansi.Strip(view)
			if len(strings.Split(view, "\n")) > size.Height || lipgloss.Width(view) > size.Width {
				t.Fatalf("%s %dx%d: exceeds terminal: %q", kind, size.Width, size.Height, view)
			}
			if size.Width == 100 {
				if !strings.Contains(plain, "╭") || !strings.Contains(plain, "background") {
					t.Fatalf("%s: missing popup or workspace: %q", kind, plain)
				}
				if kind != "palette" && !strings.Contains(plain, "› result-19") {
					t.Fatalf("%s: selected result not visible: %q", kind, plain)
				}
			} else if strings.Contains(plain, "╭") {
				t.Fatalf("%s: unexpected frame on small terminal", kind)
			}
		}
	}
}
