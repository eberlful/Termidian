package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestExternalCopyAndConflict(t *testing.T) {
	t.Setenv("EDITOR", "editor --flag 'quoted argument'")
	m, _, path := loadedEditor(t, "original")
	cmd := m.externalEditor()
	if cmd == nil || !m.external {
		t.Fatal("external prep not started")
	}
	prepared := cmd().(externalPreparedMsg)
	if prepared.err != nil {
		t.Fatal(prepared.err)
	}
	defer os.RemoveAll(prepared.dir)
	if len(prepared.argv) != 3 || prepared.argv[2] != "quoted argument" {
		t.Fatalf("args: %v", prepared.argv)
	}
	if err := os.WriteFile(prepared.path, []byte("local copy"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("external change"), 0644); err != nil {
		t.Fatal(err)
	}
	model, cleanup := m.Update(readExternal(prepared)())
	m = model.(Model)
	if !m.editing || !m.dirty() || m.editor.Value() != "local copy" {
		t.Fatal("copy not loaded")
	}
	if cleanup == nil {
		t.Fatal("no cleanup")
	}
	model, save := m.Update(tea.KeyMsg{Type: tea.KeyCtrlS})
	m = model.(Model)
	m = update(m, save())
	if !m.dirty() {
		t.Fatal("conflict lost editor")
	}
	data, _ := os.ReadFile(path)
	if string(data) != "external change" {
		t.Fatal("external content overwritten")
	}
}
func TestExternalErrorRetainsCopyAndLocalText(t *testing.T) {
	t.Setenv("EDITOR", "editor")
	m, _, _ := loadedEditor(t, "original")
	m = update(m, key("X"))
	original := m.editor.Value()
	cmd := m.externalEditor()
	prepared := cmd().(externalPreparedMsg)
	if prepared.err != nil {
		t.Fatal(prepared.err)
	}
	defer os.RemoveAll(prepared.dir)
	model, _ := m.Update(externalExitedMsg{prepared: prepared, err: os.ErrPermission})
	m = model.(Model)
	if m.editor.Value() != original || !strings.Contains(m.status, prepared.path) {
		t.Fatalf("lost recovery: %q", m.status)
	}
	if _, err := os.Stat(prepared.path); err != nil {
		t.Fatal(err)
	}
}
func TestRenameRequiresDecisionAndPreservesDestination(t *testing.T) {
	m, _, original := loadedEditor(t, "before")
	m = update(m, key("!"))
	m.request("rename")
	if m.dialog != "rename" {
		t.Fatal("rename must ask about edits")
	}
	m = update(m, key("a"))
	if !m.dirty() {
		t.Fatal("cancel discarded edits")
	}
	m.request("rename")
	model, _ := m.Update(key("v"))
	m = model.(Model)
	if m.create != "rename" || m.dirty() {
		t.Fatal("discard did not prepare rename")
	}
	m.input.SetValue("renamed.md")
	cmd := m.createPath()
	model, _ = m.Update(cmd())
	m = model.(Model)
	if m.active != "renamed.md" {
		t.Fatalf("active: %q, %s", m.active, m.status)
	}
	if _, err := os.Stat(original); !os.IsNotExist(err) {
		t.Fatalf("old file remains: %v", err)
	}
	if !strings.Contains(m.status, "Links") {
		t.Fatal("missing link warning")
	}
}
func TestSaveAsKeepsConflictCopy(t *testing.T) {
	m, _, original := loadedEditor(t, "before")
	m = update(m, key("!"))
	content := m.editor.Value()
	if err := os.WriteFile(original, []byte("outside"), 0644); err != nil {
		t.Fatal(err)
	}
	m.beginCreate("saveas")
	m.input.SetValue("copy.md")
	cmd := m.createPath()
	model, _ := m.Update(cmd())
	m = model.(Model)
	if m.active != "copy.md" || m.dirty() {
		t.Fatal("copy not active or still dirty")
	}
	b, err := os.ReadFile(filepath.Join(filepath.Dir(original), "copy.md"))
	if err != nil || string(b) != content {
		t.Fatalf("copy: %q %v", b, err)
	}
	b, _ = os.ReadFile(original)
	if string(b) != "outside" {
		t.Fatal("original changed")
	}
}
