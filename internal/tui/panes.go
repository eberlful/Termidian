package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Width and height describe the interior; borders occupy two additional cells.
func (m Model) framedPane(content string, width int, active bool) string {
	height := max(1, m.height-5)
	lines := strings.Split(content, "\n")
	if len(lines) > height {
		lines = lines[:height]
	}
	for i := range lines {
		lines[i] = ansi.Truncate(lines[i], width, "")
	}
	style := lipgloss.NewStyle().
		Width(width).
		Height(height).
		Border(lipgloss.RoundedBorder())
	if m.theme != "notty" {
		color := "8"
		if active {
			color = "12"
			if m.theme == "light" {
				color = "4"
			}
		}
		style = style.BorderForeground(lipgloss.Color(color))
	}
	return style.Render(strings.Join(lines, "\n"))
}
