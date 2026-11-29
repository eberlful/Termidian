package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

type command struct {
	label  string
	action string
}

var commands = []command{{"Hilfe anzeigen", "help"}, {"Fokus wechseln", "focus"}, {"Beenden", "quit"}}

type Model struct {
	width, height int
	focus         int
	help, palette bool
	selected      int
	input         textinput.Model
}

func New() Model {
	input := textinput.New()
	input.Placeholder = "Befehl suchen"
	input.Prompt = "> "
	return Model{input: input}
}

func (m Model) Init() tea.Cmd { return nil }

func (m Model) matches() []command {
	var results []command
	query := strings.ToLower(strings.TrimSpace(m.input.Value()))
	for _, c := range commands {
		if strings.Contains(strings.ToLower(c.label), query) {
			results = append(results, c)
		}
	}
	return results
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.input.Width = max(1, msg.Width-4)
	case tea.KeyMsg:
		if msg.String() == "ctrl+q" {
			return m, tea.Quit
		}
		if m.palette {
			switch msg.String() {
			case "esc":
				m.palette = false
				m.input.Blur()
				return m, nil
			case "up":
				if m.selected > 0 {
					m.selected--
				}
				return m, nil
			case "down":
				if m.selected+1 < len(m.matches()) {
					m.selected++
				}
				return m, nil
			case "enter":
				matches := m.matches()
				if m.selected < len(matches) {
					action := matches[m.selected].action
					m.palette = false
					m.input.Blur()
					switch action {
					case "quit":
						return m, tea.Quit
					case "help":
						m.help = true
					case "focus":
						m.focus = 1 - m.focus
					}
				}
				return m, nil
			}
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			m.selected = 0
			return m, cmd
		}
		switch msg.String() {
		case "ctrl+p":
			m.palette = true
			m.selected = 0
			m.input.SetValue("")
			return m, m.input.Focus()
		case "?":
			m.help = !m.help
		case "esc":
			m.help = false
		case "tab", "shift+tab":
			m.focus = 1 - m.focus
		}
	}
	return m, nil
}

func (m Model) View() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	title := lipgloss.NewStyle().Bold(true).Render("Termidian")
	status := "Tab: Fokus · Ctrl+P: Befehle · ?: Hilfe · Ctrl+Q: Beenden"
	body := ""
	switch {
	case m.palette:
		lines := []string{"Befehlspalette", m.input.View()}
		matches := m.matches()
		if len(matches) == 0 {
			lines = append(lines, "Keine Befehle gefunden")
		}
		for i, c := range matches {
			marker := "  "
			if i == m.selected {
				marker = "› "
			}
			lines = append(lines, marker+c.label)
		}
		lines = append(lines, "↑/↓: Auswahl · Enter: Ausführen · Esc: Schließen")
		body = strings.Join(lines, "\n")
	case m.help:
		body = "Hilfe\n\nCtrl+P  Befehlspalette\nTab     Fokus wechseln\n?       Hilfe ein-/ausblenden\nEsc     Hilfe schließen\nCtrl+Q  Beenden"
	default:
		left := "Dateien\n\nVault-Ansicht folgt in Etappe 2."
		right := "Willkommen\n\nTermidian befindet sich im Aufbau."
		if m.focus == 0 {
			left = "● " + left
		} else {
			right = "● " + right
		}
		if m.width >= 60 {
			leftWidth := m.width / 3
			body = lipgloss.JoinHorizontal(lipgloss.Top, lipgloss.NewStyle().Width(leftWidth).Render(left), lipgloss.NewStyle().Width(m.width-leftWidth).Render(right))
		} else if m.focus == 0 {
			body = left
		} else {
			body = right
		}
	}
	// Crop by terminal cells (including ANSI-aware clipping), never by bytes.
	lines := append([]string{title}, strings.Split(body, "\n")...)
	if len(lines) > m.height-1 {
		lines = lines[:max(0, m.height-1)]
	}
	for len(lines) < m.height-1 {
		lines = append(lines, "")
	}
	lines = append(lines, status)
	for i := range lines {
		lines[i] = ansi.Truncate(lines[i], m.width, "")
	}
	return strings.Join(lines, "\n")
}
