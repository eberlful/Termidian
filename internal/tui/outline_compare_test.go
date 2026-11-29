package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/eberlful/Termidian/internal/vault"
)

func TestOutlineJumpAndEscape(t *testing.T) {
	source := strings.Repeat("Text\n", 12) + "## Gleich\n" + strings.Repeat("Text\n", 10) + "## Gleich\n" + strings.Repeat("Text\n", 10)
	m := update(New(), tea.WindowSizeMsg{Width: 80, Height: 8})
	m.active = "a.md"
	m.raw = source
	m.viewport.SetContent(source)
	m.viewport.SetYOffset(4)
	m.beginOutline()
	if len(m.items) != 2 || m.items[0].target == m.items[1].target {
		t.Fatalf("headings %#v", m.items)
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.viewport.YOffset != 4 {
		t.Fatal("escape changed position")
	}
	m.beginOutline()
	m.selected = 1
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.viewport.YOffset != 23 || !strings.Contains(m.viewport.View(), "## Gleich") {
		t.Fatalf("offset %d view %q", m.viewport.YOffset, m.viewport.View())
	}
}

func TestComparePreservesBufferAndFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "a.md")
	original := "eins\nalt\n"
	disk := "eins\nextern\n"
	local := "eins\nlokal\n"
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := vault.Open(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	m := update(New(v), tea.WindowSizeMsg{Width: 80, Height: 12})
	m = update(m, m.open("a.md")())
	m.beginEdit()
	m.editor.SetValue(local)
	if err := os.WriteFile(path, []byte(disk), 0600); err != nil {
		t.Fatal(err)
	}
	cmd := m.beginCompare()
	m = update(m, cmd())
	view := m.compareViewport.View()
	if !strings.Contains(view, "- extern") || !strings.Contains(view, "+ lokal") || !strings.Contains(view, "Dateisystem") || !strings.Contains(view, "Editor") {
		t.Fatalf("diff %q", view)
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.editor.Value() != local || !m.editing {
		t.Fatal("buffer changed")
	}
	b, err := os.ReadFile(path)
	if err != nil || string(b) != disk {
		t.Fatal("file changed")
	}
	result := m.save()().(saveMsg)
	if result.err == nil {
		t.Fatal("conflict not detected")
	}
	m.saving = false
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	m = update(m, m.beginCompare()())
	if !strings.Contains(m.compareViewport.View(), "extern gelöscht") || m.editor.Value() != local {
		t.Fatal("deleted state not shown")
	}
}

func TestLineDiffLargeAndFinalNewline(t *testing.T) {
	if got := lineDiff("a\n", "a"); !strings.Contains(got, "Kein Zeilenumbruch") {
		t.Fatal(got)
	}
	got := lineDiff(strings.Repeat("a\n", 1001), strings.Repeat("b\n", 1001))
	if !strings.Contains(got, "Große Änderung") || !strings.Contains(got, "- a") || !strings.Contains(got, "+ b") {
		t.Fatal("large diff")
	}
}
