package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/eberlful/Termidian/internal/index"
	"github.com/eberlful/Termidian/internal/vault"
)

func TestDiagnosticNavigation(t *testing.T) {
	root := t.TempDir()
	source := strings.Repeat("Zeile\n", 12) + "- [ ] Fundstelle\n[[fehlt]]\n" + strings.Repeat("Ende\n", 12)
	if err := os.WriteFile(filepath.Join(root, "a.md"), []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := vault.Open(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	m := update(New(v), tea.WindowSizeMsg{Width: 80, Height: 8})
	m.docs = []index.Document{indexed("a.md", []byte(source))}
	m.panel = "tasks"
	m = update(m, m.findTasks()())
	if len(m.items) != 1 {
		t.Fatalf("tasks %#v", m.items)
	}
	model, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = model.(Model)
	if cmd == nil {
		t.Fatal("no open command")
	}
	m = update(m, cmd())
	if m.active != "a.md" || m.viewport.YOffset != 12 || !strings.Contains(m.viewport.View(), "- [ ] Fundstelle") {
		t.Fatalf("source %s offset %d view %q", m.active, m.viewport.YOffset, m.viewport.View())
	}
	m = update(m, m.checkLinks()())
	if len(m.items) != 1 {
		t.Fatalf("issues %#v", m.items)
	}
	model, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = model.(Model)
	m = update(m, cmd())
	if m.viewport.YOffset != 13 || !strings.Contains(m.viewport.View(), "[[fehlt]]") {
		t.Fatalf("link source %d %q", m.viewport.YOffset, m.viewport.View())
	}
	after, err := os.ReadFile(filepath.Join(root, "a.md"))
	if err != nil || string(after) != source {
		t.Fatal("file changed")
	}
}
