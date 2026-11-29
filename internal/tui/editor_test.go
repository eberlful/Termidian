package tui

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/eberlful/Termidian/internal/vault"
)

func loadedEditor(t *testing.T, content string) (Model, *vault.Vault, string) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, "note.md")
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}
	v, err := vault.Open(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { v.Close() })
	m := New(v)
	m = update(m, tea.WindowSizeMsg{Width: 80, Height: 20})
	m = update(m, m.Init()())
	var model tea.Model
	var cmd tea.Cmd
	model, cmd = m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = model.(Model)
	m = update(m, cmd())
	m = update(m, key("e"))
	return m, v, path
}
func TestEditorQuitSaveAndConflict(t *testing.T) {
	m, _, path := loadedEditor(t, "hello\n")
	if !m.editing {
		t.Fatalf("editor: %s", m.status)
	}
	m = update(m, key("x"))
	if !m.dirty() {
		t.Fatal("not dirty")
	}
	// A palette action must not reinitialize a dirty editor.
	before := m.editor.Value()
	m.beginEdit()
	if m.editor.Value() != before {
		t.Fatal("lost editor content")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyCtrlQ})
	if m.dialog != "quit" {
		t.Fatal("missing quit dialog")
	}
	m = update(m, key("a"))
	if m.dialog != "" || !m.dirty() {
		t.Fatal("cancel lost changes")
	}
	if err := os.WriteFile(path, []byte("external"), 0644); err != nil {
		t.Fatal(err)
	}
	model, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = model.(Model)
	m = update(m, cmd())
	if !m.dirty() || m.saving {
		t.Fatal("failed save lost changes")
	}
	data, _ := os.ReadFile(path)
	if string(data) != "external" {
		t.Fatal("external overwritten")
	}
}
func TestEditorSaveThenQuit(t *testing.T) {
	m, _, path := loadedEditor(t, "hello")
	m = update(m, key("!"))
	m = update(m, tea.KeyMsg{Type: tea.KeyCtrlQ})
	model, cmd := m.Update(key("s"))
	m = model.(Model)
	if !m.saving || cmd == nil {
		t.Fatal("save not started")
	}
	msg := cmd()
	model, cmd = m.Update(msg)
	m = model.(Model)
	if cmd == nil || m.dirty() {
		t.Fatal("save did not complete")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("quit not issued")
	}
	data, _ := os.ReadFile(path)
	if string(data) != m.raw {
		t.Fatal("content mismatch")
	}
}
func TestEditorSwitchDialog(t *testing.T) {
	m, _, _ := loadedEditor(t, "hello")
	m = update(m, key("!"))
	model, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = model.(Model)
	if m.dialog != "read" || !m.dirty() {
		t.Fatal("missing read confirmation")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if !m.editing || !m.dirty() {
		t.Fatal("cancel lost content")
	}
}
func TestHelpDoesNotEditDocument(t *testing.T) {
	m, _, _ := loadedEditor(t, "hello")
	m.help = true
	before := m.editor.Value()
	m = update(m, key("x"))
	if m.editor.Value() != before {
		t.Fatal("help modified document")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEsc})
	if m.help || !m.editing {
		t.Fatal("help did not close safely")
	}
}
func TestEditorRefusesLossyText(t *testing.T) {
	m, _, _ := loadedEditor(t, "hello\tworld\r\n")
	if m.editing {
		t.Fatal("lossy note accepted")
	}
}
