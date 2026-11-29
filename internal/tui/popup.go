package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// searchPopup overlays the regular workspace without changing its state. Small
// terminals use the available body area instead of a bordered dialog.
func (m Model) searchPopup() string {
	background := m
	background.search = false
	background.palette = false
	if background.panel == "full" || background.panel == "tasks" || background.panel == "outline" {
		background.panel = ""
	}
	lines := strings.Split(background.View(), "\n")
	bodyHeight := max(0, m.height-3)
	if bodyHeight == 0 {
		return strings.Join(lines, "\n")
	}

	heading := "Befehlspalette"
	var entries []string
	switch {
	case m.panel == "outline":
		heading = "Gliederung · Überschrift filtern"
		for _, item := range m.items {
			entries = append(entries, item.label)
		}
	case m.panel == "tasks":
		heading = "Offene Aufgaben · optional #tag"
		for _, item := range m.items {
			entries = append(entries, item.label)
		}
	case m.panel == "full":
		heading = "Volltextsuche · optional #tag"
		for _, item := range m.items {
			entries = append(entries, item.label)
		}
	case m.search:
		heading = "Datei öffnen"
		entries = m.results
	default:
		for _, command := range m.matches() {
			entries = append(entries, command.label)
		}
	}

	bordered := m.width >= 50 && bodyHeight >= 7
	width, height := m.width, bodyHeight
	if bordered {
		width = min(72, m.width-4)
		height = min(14, bodyHeight)
	}
	innerWidth, innerHeight := width, height
	if bordered {
		innerWidth -= 4 // border and one cell of padding on each side
		innerHeight -= 2
	}

	headingStyle := lipgloss.NewStyle().Bold(true)
	selectedStyle := lipgloss.NewStyle().Bold(true)
	borderStyle := lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).Padding(0, 1)
	if m.theme != "notty" {
		color := lipgloss.Color("12")
		if m.theme == "light" {
			color = lipgloss.Color("4")
		}
		headingStyle = headingStyle.Foreground(color)
		selectedStyle = selectedStyle.Foreground(color)
		borderStyle = borderStyle.BorderForeground(color)
	}
	content := []string{headingStyle.Render(ansi.Truncate(heading, innerWidth, ""))}
	if innerHeight > 1 {
		input := m.input
		input.Width = max(1, innerWidth-ansi.StringWidth(input.Prompt))
		input.SetCursor(input.Position())
		content = append(content, ansi.Truncate(input.View(), innerWidth, ""))
	}
	capacity := max(0, innerHeight-len(content))
	if len(entries) == 0 && capacity > 0 {
		content = append(content, ansi.Truncate("Keine Treffer", innerWidth, ""))
	} else if capacity > 0 {
		start := max(0, min(m.selected-capacity+1, len(entries)-capacity))
		end := min(len(entries), start+capacity)
		for i := start; i < end; i++ {
			label := "  " + entries[i]
			if i == m.selected {
				label = "› " + entries[i]
			}
			label = ansi.Truncate(label, innerWidth, "")
			if i == m.selected {
				label = selectedStyle.Render(label)
			}
			content = append(content, label)
		}
	}
	for len(content) < innerHeight {
		content = append(content, "")
	}
	for i := range content {
		content[i] += strings.Repeat(" ", max(0, innerWidth-ansi.StringWidth(content[i])))
	}
	popup := strings.Join(content, "\n")
	if bordered {
		popup = borderStyle.Render(popup)
	}
	popupLines := strings.Split(popup, "\n")
	x := (m.width - width) / 2
	y := 1 + (bodyHeight-height)/2
	for i, row := range popupLines {
		if y+i >= len(lines) || y+i >= m.height-2 {
			break
		}
		base := lines[y+i]
		base += strings.Repeat(" ", max(0, m.width-ansi.StringWidth(base)))
		lines[y+i] = ansi.Truncate(ansi.Cut(base, 0, x)+row+ansi.Cut(base, x+width, m.width), m.width, "")
	}
	if m.height > 1 && len(lines) >= m.height {
		lines[m.height-1] = lipgloss.NewStyle().Faint(true).Render(ansi.Truncate(m.shortcuts(), m.width, ""))
	}
	return strings.Join(lines, "\n")
}
