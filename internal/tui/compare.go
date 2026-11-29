package tui

import (
	"errors"
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

type compareMsg struct {
	id            uint64
	path, content string
	err           error
	deleted       bool
}

// lineDiff uses a bounded LCS table; large comparisons fall back to showing
// both complete versions rather than risking unbounded memory or CPU use.
func lineDiff(disk, local string) string {
	if disk == local {
		return "Keine Unterschiede zwischen Dateisystem und Editor."
	}
	split := func(s string) []string {
		if s == "" {
			return nil
		}
		lines := strings.SplitAfter(s, "\n")
		if strings.HasSuffix(s, "\n") {
			lines = lines[:len(lines)-1]
		}
		return lines
	}
	a, b := split(disk), split(local)
	var out strings.Builder
	out.WriteString("--- Dateisystem (−)\n+++ Editor (+)\n")
	emit := func(prefix string, s string) {
		out.WriteString(prefix)
		out.WriteString(strings.TrimSuffix(s, "\n"))
		out.WriteByte('\n')
		if !strings.HasSuffix(s, "\n") {
			out.WriteString("\\ Kein Zeilenumbruch am Dateiende\n")
		}
	}
	if len(a) == 0 || len(b) == 0 {
		for _, s := range a {
			emit("- ", s)
		}
		for _, s := range b {
			emit("+ ", s)
		}
	} else if len(a) <= 1000000/len(b) {
		cols := len(b) + 1
		table := make([]uint32, (len(a)+1)*cols)
		for i := len(a) - 1; i >= 0; i-- {
			for j := len(b) - 1; j >= 0; j-- {
				if a[i] == b[j] {
					table[i*cols+j] = table[(i+1)*cols+j+1] + 1
				} else {
					table[i*cols+j] = max(table[(i+1)*cols+j], table[i*cols+j+1])
				}
			}
		}
		i, j := 0, 0
		for i < len(a) || j < len(b) {
			if i < len(a) && j < len(b) && a[i] == b[j] {
				emit("  ", a[i])
				i++
				j++
			} else if i < len(a) && (j == len(b) || table[(i+1)*cols+j] >= table[i*cols+j+1]) {
				emit("- ", a[i])
				i++
			} else {
				emit("+ ", b[j])
				j++
			}
		}
	} else {
		out.WriteString("(Große Änderung: vollständige Fassungen statt zeilenweiser Zuordnung)\n")
		for _, s := range a {
			emit("- ", s)
		}
		for _, s := range b {
			emit("+ ", s)
		}
	}
	return out.String()
}
func (m *Model) beginCompare() tea.Cmd {
	if !m.editing || m.active == "" || m.pending != "" || m.vault == nil {
		m.status = "Vergleich nur für eine geladene Editorfassung verfügbar"
		return nil
	}
	m.panel = "compare"
	m.compareID++
	id, path, local, v := m.compareID, m.active, m.editor.Value(), m.vault
	m.compareViewport.SetContent("Lade externe Fassung …")
	m.compareViewport.GotoTop()
	return func() tea.Msg {
		data, err := v.Read(path)
		if errors.Is(err, os.ErrNotExist) {
			return compareMsg{id: id, path: path, deleted: true}
		}
		if err != nil {
			return compareMsg{id: id, path: path, err: err}
		}
		return compareMsg{id: id, path: path, content: lineDiff(string(data), local)}
	}
}

func compareResult(msg compareMsg) string {
	if msg.deleted {
		return "Dateisystem: Datei extern gelöscht.\nEditor: lokale Fassung bleibt erhalten."
	}
	if msg.err != nil {
		return fmt.Sprintf("Externe Fassung nicht lesbar: %v\nEditorfassung bleibt erhalten.", msg.err)
	}
	return msg.content
}
