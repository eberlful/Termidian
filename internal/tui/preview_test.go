package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/eberlful/Termidian/internal/vault"
)

func TestTreePreview(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{"a.md": "# Alpha", "b.md": "# Beta"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0644); err != nil {
			t.Fatal(err)
		}
	}
	v, err := vault.Open(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	m := New(v)
	m = update(m, tea.WindowSizeMsg{Width: 80, Height: 15})
	model, cmd := m.Update(m.Init()())
	m = model.(Model)
	if cmd == nil {
		t.Fatal("initial selection has no preview")
	}
	m = update(m, cmd())
	if m.active != "a.md" || m.focus != 0 {
		t.Fatalf("initial preview: active=%q focus=%d", m.active, m.focus)
	}

	model, cmd = m.Update(tea.KeyMsg{Type: tea.KeyDown})
	m = model.(Model)
	if cmd == nil {
		t.Fatal("navigation has no preview")
	}
	stale := cmd()
	model, cmd = m.Update(tea.KeyMsg{Type: tea.KeyUp})
	m = model.(Model)
	if cmd == nil {
		t.Fatal("return navigation has no preview")
	}
	m = update(m, stale)
	if m.active != "a.md" {
		t.Fatal("stale preview accepted")
	}
	m = update(m, cmd())
	if m.focus != 0 || !strings.Contains(m.viewport.View(), "Alpha") {
		t.Fatal("preview changed focus or did not render Markdown")
	}
}

func TestTreePreviewSkipsFoldersAndEditing(t *testing.T) {
	m := New()
	m.files = []string{"folder/a.md"}
	if cmd := m.previewTree(); cmd != nil {
		t.Fatal("folder triggered preview")
	}
	m.treeSelected = 1
	m.editing = true
	m.editor.SetValue("unsaved")
	if cmd := m.previewTree(); cmd != nil {
		t.Fatal("preview replaced editor")
	}
	if m.editor.Value() != "unsaved" {
		t.Fatal("editor changed")
	}
}
