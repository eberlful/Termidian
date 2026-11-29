package tui

import (
	"fmt"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/eberlful/Termidian/internal/markdown"
)

type boardTask struct {
	path, text, content string
	line                int
	state               byte
}
type boardSaveMsg struct {
	path string
	err  error
}

func (m *Model) boardColumns() [3][]boardTask {
	var columns [3][]boardTask
	for _, doc := range m.docs {
		for _, task := range markdown.AllTasks([]byte(doc.Content)) {
			col := 0
			if task.Status == '/' {
				col = 1
			}
			if task.Status == 'x' || task.Status == 'X' {
				col = 2
			}
			columns[col] = append(columns[col], boardTask{doc.Path, task.Text, doc.Content, task.Line, task.Status})
		}
	}
	return columns
}

func (m *Model) beginBoard() {
	m.panel = "kanban"
	m.palette, m.search, m.help = false, false, false
	m.boardColumn, m.selected = 0, 0
}

func (m *Model) moveBoardTask(direction int) tea.Cmd {
	cols := m.boardColumns()
	dest := m.boardColumn + direction
	if dest < 0 || dest > 2 || m.selected >= len(cols[m.boardColumn]) {
		return nil
	}
	task := cols[m.boardColumn][m.selected]
	if m.vault == nil {
		m.status = "Kein Vault geöffnet"
		return nil
	}
	if task.path == m.active && (m.dirty() || m.pending != "" || m.conflict != "") {
		m.status = "Aufgabe nicht verschoben: Notiz hat lokale Änderungen oder einen Konflikt"
		return nil
	}
	v := m.vault
	m.saving = true
	return func() tea.Msg {
		data, version, err := v.ReadVersion(task.path)
		if err != nil {
			return boardSaveMsg{task.path, err}
		}
		if string(data) != task.content {
			return boardSaveMsg{task.path, fmt.Errorf("Notiz wurde geändert; Board wird aktualisiert")}
		}
		lines := strings.Split(string(data), "\n")
		line := lines[task.line-1]
		marker := "[" + string(task.state) + "]"
		pos := strings.Index(line, marker)
		if pos < 0 {
			return boardSaveMsg{task.path, fmt.Errorf("Aufgabe nicht mehr gefunden")}
		}
		states := []byte{' ', '/', 'x'}
		lines[task.line-1] = line[:pos+1] + string(states[dest]) + line[pos+2:]
		_, err = v.Save(task.path, version, []byte(strings.Join(lines, "\n")))
		return boardSaveMsg{task.path, err}
	}
}

func (m *Model) boardView() string {
	cols := m.boardColumns()
	names := []string{"Offen", "In Arbeit", "Erledigt"}
	height := max(1, m.height-5)
	// Narrow terminals show the selected column instead of unreadable slivers.
	if m.width < 48 {
		lines := []string{fmt.Sprintf("Kanban · %s (%d/3)", names[m.boardColumn], m.boardColumn+1)}
		col := cols[m.boardColumn]
		start := max(0, m.selected-height+1)
		for i := start; i < len(col) && len(lines) <= height; i++ {
			marker := "  "
			if i == m.selected {
				marker = "› "
			}
			lines = append(lines, ansi.Truncate(marker+col[i].text+" · "+col[i].path+fmt.Sprintf(":%d", col[i].line), m.width, ""))
		}
		if len(col) == 0 {
			lines = append(lines, "Keine Aufgaben")
		}
		return strings.Join(lines, "\n")
	}
	width := max(1, (m.width-4)/3)
	rows := []string{"Kanban"}
	headers := make([]string, 3)
	for c := range headers {
		label := names[c]
		if c == m.boardColumn {
			label = "› " + label
		}
		headers[c] = padBoard(label, width)
	}
	rows = append(rows, strings.Join(headers, " │ "))
	for row := 0; row < height-1; row++ {
		cells := make([]string, 3)
		for c, col := range cols {
			start := 0
			if c == m.boardColumn {
				start = max(0, m.selected-(height-2))
			}
			i := start + row
			label := ""
			if i < len(col) {
				marker := "  "
				if c == m.boardColumn && i == m.selected {
					marker = "› "
				}
				label = marker + col[i].text + " · " + col[i].path + fmt.Sprintf(":%d", col[i].line)
			}
			cells[c] = padBoard(label, width)
		}
		rows = append(rows, strings.Join(cells, " │ "))
	}
	return strings.Join(rows, "\n")
}
func padBoard(s string, width int) string {
	s = ansi.Truncate(s, width, "")
	return s + strings.Repeat(" ", max(0, width-ansi.StringWidth(s)))
}
