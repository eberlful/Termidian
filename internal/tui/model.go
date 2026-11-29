package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/eberlful/Termidian/internal/vault"
)

type command struct{ label, action string }

var commands = []command{{"Datei öffnen", "open"}, {"Hilfe anzeigen", "help"}, {"Fokus wechseln", "focus"}, {"Beenden", "quit"}}

type listMsg struct {
	files []string
	err   error
}
type loadMsg struct {
	id            uint64
	path, content string
	err           error
}
type searchMsg struct {
	id    uint64
	files []string
}
type Model struct {
	vault                                        *vault.Vault
	width, height, focus, selected, treeSelected int
	help, palette, search                        bool
	input                                        textinput.Model
	viewport                                     viewport.Model
	files, results                               []string
	active, pending, status                      string
	loadID, searchID                             uint64
}

func New(v ...*vault.Vault) Model {
	input := textinput.New()
	input.Placeholder = "Befehl suchen"
	input.Prompt = "> "
	m := Model{input: input, viewport: viewport.New(1, 1)}
	if len(v) > 0 {
		m.vault = v[0]
	}
	return m
}
func (m Model) Init() tea.Cmd {
	if m.vault == nil {
		return nil
	}
	v := m.vault
	return func() tea.Msg { files, err := v.List(); return listMsg{files, err} }
}
func (m Model) matches() []command {
	var r []command
	q := strings.ToLower(strings.TrimSpace(m.input.Value()))
	for _, c := range commands {
		if strings.Contains(strings.ToLower(c.label), q) {
			r = append(r, c)
		}
	}
	return r
}
func fuzzy(s, q string) bool {
	q = strings.ToLower(q)
	s = strings.ToLower(s)
	qr := []rune(q)
	i := 0
	for _, r := range s {
		if i < len(qr) && r == qr[i] {
			i++
		}
	}
	return i == len(qr)
}
func (m *Model) startSearch() tea.Cmd {
	m.searchID++
	m.results = nil
	id := m.searchID
	q := strings.TrimSpace(m.input.Value())
	files := m.files
	return func() tea.Msg {
		var results []string
		for _, f := range files {
			if fuzzy(filepath.ToSlash(f), q) {
				results = append(results, f)
			}
		}
		return searchMsg{id, results}
	}
}
func (m *Model) open(path string) tea.Cmd {
	if m.vault == nil {
		return nil
	}
	m.loadID++
	id := m.loadID
	v := m.vault
	width := m.readerWidth()
	m.pending = path
	m.status = "Lade " + path + " …"
	return func() tea.Msg {
		data, err := v.Read(path)
		if err != nil {
			return loadMsg{id: id, path: path, err: err}
		}
		renderer, err := glamour.NewTermRenderer(glamour.WithStandardStyle("dark"), glamour.WithWordWrap(max(1, width)))
		if err != nil {
			return loadMsg{id: id, path: path, err: err}
		}
		content, err := renderer.Render(string(data))
		return loadMsg{id, path, content, err}
	}
}
func (m Model) readerWidth() int {
	if m.width >= 60 {
		return max(1, m.width-m.width/3)
	}
	return max(1, m.width)
}
func (m *Model) beginSearch() tea.Cmd {
	m.search = true
	m.palette = false
	m.help = false
	m.selected = 0
	m.input.SetValue("")
	m.input.Placeholder = "Datei suchen"
	return tea.Batch(m.input.Focus(), m.startSearch())
}
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case listMsg:
		m.files = msg.files
		if msg.err != nil {
			m.status = msg.err.Error()
		} else if len(m.files) == 0 {
			m.status = "Keine Markdown-Dateien gefunden"
		} else {
			m.status = fmt.Sprintf("%d Notizen", len(m.files))
		}
		if m.search {
			return m, m.startSearch()
		}
	case loadMsg:
		if msg.id != m.loadID {
			return m, nil
		}
		m.pending = ""
		if msg.err != nil {
			m.status = fmt.Sprintf("%s: %v", msg.path, msg.err)
			return m, nil
		}
		m.active = msg.path
		m.viewport.SetContent(msg.content)
		m.viewport.GotoTop()
		m.status = "Geöffnet: " + msg.path
	case searchMsg:
		if msg.id == m.searchID && m.search {
			m.results = msg.files
			m.selected = 0
		}
	case tea.WindowSizeMsg:
		old := m.readerWidth()
		m.width, m.height = msg.Width, msg.Height
		m.input.Width = max(1, msg.Width-4)
		m.viewport.Width = m.readerWidth()
		m.viewport.Height = max(1, msg.Height-3)
		if old != m.readerWidth() {
			path := m.pending
			if path == "" {
				path = m.active
			}
			if path != "" {
				return m, m.open(path)
			}
		}
	case tea.KeyMsg:
		if msg.String() == "ctrl+q" {
			return m, tea.Quit
		}
		if m.palette || m.search {
			switch msg.String() {
			case "esc":
				m.palette = false
				m.search = false
				m.searchID++
				m.input.Blur()
				return m, nil
			case "up":
				if m.selected > 0 {
					m.selected--
				}
				return m, nil
			case "down":
				n := len(m.matches())
				if m.search {
					n = len(m.results)
				}
				if m.selected+1 < n {
					m.selected++
				}
				return m, nil
			case "enter":
				if m.search {
					if m.selected < len(m.results) {
						path := m.results[m.selected]
						m.search = false
						m.searchID++
						m.input.Blur()
						m.focus = 1
						return m, m.open(path)
					}
					return m, nil
				}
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
					case "open":
						return m, m.beginSearch()
					}
				}
				return m, nil
			}
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			m.selected = 0
			if m.search {
				return m, tea.Batch(cmd, m.startSearch())
			}
			return m, cmd
		}
		switch msg.String() {
		case "ctrl+p":
			m.palette = true
			m.help = false
			m.selected = 0
			m.input.SetValue("")
			m.input.Placeholder = "Befehl suchen"
			return m, m.input.Focus()
		case "ctrl+o":
			return m, m.beginSearch()
		case "?":
			m.help = !m.help
		case "esc":
			m.help = false
		case "tab", "shift+tab":
			m.focus = 1 - m.focus
		case "j", "down":
			if !m.help {
				if m.focus == 0 && m.treeSelected+1 < len(m.files) {
					m.treeSelected++
				} else if m.focus == 1 {
					m.viewport.LineDown(1)
				}
			}
		case "k", "up":
			if !m.help {
				if m.focus == 0 && m.treeSelected > 0 {
					m.treeSelected--
				} else if m.focus == 1 {
					m.viewport.LineUp(1)
				}
			}
		case "pgdown":
			if m.focus == 1 {
				m.viewport.PageDown()
			}
		case "pgup":
			if m.focus == 1 {
				m.viewport.PageUp()
			}
		case "enter":
			if !m.help && m.focus == 0 && m.treeSelected < len(m.files) {
				m.focus = 1
				return m, m.open(m.files[m.treeSelected])
			}
		}
	}
	return m, nil
}
func (m Model) tree() string {
	lines := []string{"Dateien"}
	if len(m.files) == 0 {
		return "Dateien\n\nKeine Notizen"
	}
	var rows []string
	var previous []string
	selectedRow := 0
	for i, file := range m.files {
		parts := strings.Split(filepath.ToSlash(file), "/")
		dirs := parts[:len(parts)-1]
		common := 0
		for common < len(dirs) && common < len(previous) && dirs[common] == previous[common] {
			common++
		}
		for depth := common; depth < len(dirs); depth++ {
			rows = append(rows, "  "+strings.Repeat("  ", depth)+"▾ "+dirs[depth])
		}
		marker := "  "
		if i == m.treeSelected {
			marker = "› "
			selectedRow = len(rows)
		}
		rows = append(rows, marker+strings.Repeat("  ", len(dirs))+parts[len(parts)-1])
		previous = dirs
	}
	capacity := max(1, m.height-3)
	start := max(0, selectedRow-capacity+1)
	end := min(len(rows), start+capacity)
	lines = append(lines, rows[start:end]...)
	return strings.Join(lines, "\n")
}
func (m Model) View() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	name := ""
	if m.vault != nil {
		name = " · " + m.vault.Name()
	}
	title := lipgloss.NewStyle().Bold(true).Render("Termidian" + name)
	status := m.status
	if status == "" {
		status = "Ctrl+O: Datei · Ctrl+P: Befehle · ?: Hilfe · Ctrl+Q: Beenden"
	}
	body := ""
	switch {
	case m.palette || m.search:
		heading := "Befehlspalette"
		if m.search {
			heading = "Datei öffnen"
		}
		lines := []string{heading, m.input.View()}
		var entries []string
		if m.search {
			entries = m.results
		} else {
			for _, c := range m.matches() {
				entries = append(entries, c.label)
			}
		}
		if len(entries) == 0 {
			lines = append(lines, "Keine Treffer")
		}
		start := max(0, m.selected-max(0, m.height-6))
		end := min(len(entries), start+max(1, m.height-5))
		for i := start; i < end; i++ {
			marker := "  "
			if i == m.selected {
				marker = "› "
			}
			lines = append(lines, marker+entries[i])
		}
		body = strings.Join(lines, "\n")
	case m.help:
		body = "Hilfe\n\nCtrl+O  Datei suchen\nCtrl+P  Befehlspalette\nTab     Fokus wechseln\nj/k     Navigieren / scrollen\nEnter   Notiz öffnen\nPgUp/PgDn  Seitenweise scrollen\n? / Esc Hilfe schließen\nCtrl+Q  Beenden"
	default:
		left := m.tree()
		leftWidth := m.width
		if m.width >= 60 {
			leftWidth = m.width / 3
		}
		leftLines := strings.Split(left, "\n")
		for i := range leftLines {
			leftLines[i] = ansi.Truncate(leftLines[i], leftWidth, "")
		}
		left = strings.Join(leftLines, "\n")
		right := m.active
		if right == "" {
			right = "Notiz auswählen"
		}
		right = ansi.Truncate(right, m.readerWidth(), "") + "\n" + m.viewport.View()
		if m.width >= 60 {
			leftWidth := m.width / 3
			body = lipgloss.JoinHorizontal(lipgloss.Top, lipgloss.NewStyle().Width(leftWidth).Render(left), lipgloss.NewStyle().Width(m.width-leftWidth).Render(right))
		} else if m.focus == 0 {
			body = left
		} else {
			body = right
		}
	}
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
