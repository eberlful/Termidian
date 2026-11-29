package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eberlful/Termidian/internal/index"
)

func TestExternalChangeDoesNotReplaceDirtyEditor(t *testing.T) {
	m, _, name := loadedEditor(t, "original")
	m = update(m, key("!"))
	local := m.editor.Value()
	temp := name + ".tmp"
	if err := os.WriteFile(temp, []byte("external"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(temp, name); err != nil {
		t.Fatal(err)
	}
	cmd := m.queueRefresh([]string{"note.md"})
	if cmd == nil {
		t.Fatal("refresh not scheduled")
	}
	model, _ := m.Update(cmd())
	m = model.(Model)
	if m.editor.Value() != local || !m.dirty() || !strings.Contains(m.conflict, "Extern geändert") {
		t.Fatalf("lost local content: %q conflict=%q", m.editor.Value(), m.conflict)
	}
	if err := os.Remove(name); err != nil {
		t.Fatal(err)
	}
	cmd = m.queueRefresh([]string{"note.md"})
	model, _ = m.Update(cmd())
	m = model.(Model)
	if !strings.Contains(m.conflict, "gelöscht") || m.editor.Value() != local {
		t.Fatal("deletion lost local content")
	}
}
func TestExternalChangeReloadsCleanEditor(t *testing.T) {
	m, _, name := loadedEditor(t, "original")
	if err := os.WriteFile(name, []byte("new version"), 0644); err != nil {
		t.Fatal(err)
	}
	cmd := m.queueRefresh([]string{"note.md"})
	model, _ := m.Update(cmd())
	m = model.(Model)
	if m.editor.Value() != "new version" || m.dirty() || m.conflict != "" {
		t.Fatalf("editor=%q conflict=%q", m.editor.Value(), m.conflict)
	}
}
func TestQueuedRefreshesAndStaleSearch(t *testing.T) {
	m, _, name := loadedEditor(t, "original")
	first := m.queueRefresh([]string{"note.md"})
	if first == nil {
		t.Fatal("missing refresh")
	}
	if m.queueRefresh([]string{"other.md"}) != nil {
		t.Fatal("parallel refresh")
	}
	if err := os.WriteFile(name, []byte("changed"), 0644); err != nil {
		t.Fatal(err)
	}
	model, next := m.Update(first())
	m = model.(Model)
	if next == nil || !m.refreshBusy {
		t.Fatal("pending event not scheduled")
	}
	model, _ = m.Update(next())
	m = model.(Model)
	if m.refreshBusy {
		t.Fatal("refresh did not finish")
	}
	m.panel = "full"
	m.searchID = 9
	m.items = []item{{"keep", "note.md"}}
	m = update(m, fullMsg{id: 8, hits: []index.Hit{{Path: "stale"}}})
	if m.items[0].target != "note.md" {
		t.Fatal("stale search accepted")
	}
}
func TestRefreshDeferredWhileLoadPending(t *testing.T) {
	m, _, name := loadedEditor(t, "original")
	m.editing = false
	load := m.open("note.md")
	oldResult := load()
	if err := os.WriteFile(name, []byte("newer"), 0644); err != nil {
		t.Fatal(err)
	}
	if cmd := m.queueRefresh([]string{"note.md"}); cmd != nil {
		t.Fatal("refresh started during pending load")
	}
	model, cmd := m.Update(oldResult)
	m = model.(Model)
	if cmd == nil || !m.refreshBusy {
		t.Fatal("deferred refresh not scheduled")
	}
	model, next := m.Update(cmd())
	m = model.(Model)
	if next == nil || m.pending == "" {
		t.Fatal("newer version not scheduled for reload")
	}
	_ = next
}
func TestLinkResolutionAmbiguityAndMissing(t *testing.T) {
	m := New()
	m.docs = []index.Document{{Path: "a/X.md"}, {Path: "b/X.md"}}
	m.panel = "links"
	cmd := m.follow("X")
	m = update(m, cmd())
	if m.panel != "choices" || len(m.items) != 2 {
		t.Fatalf("choices: %#v", m.items)
	}
	m.panel = "links"
	cmd = m.follow("missing")
	m = update(m, cmd())
	if m.missing != "missing.md" {
		t.Fatal("missing target not confirmed")
	}
	m.missing = ""
	m.follow("X#Heading")
	if m.missing != "" || !strings.Contains(m.status, "Überschriften") {
		t.Fatal("heading treated as filename")
	}
	m.panel = "links"
	cmd = m.follow("../outside")
	m = update(m, cmd())
	if m.missing != "" {
		t.Fatal("traversal target allowed")
	}
}
func TestMissingLinkRequiresConfirmation(t *testing.T) {
	m, _, original := loadedEditor(t, "original")
	m.editing = false
	m.panel = "links"
	follow := m.follow("Created")
	m = update(m, follow())
	if m.missing != "Created.md" {
		t.Fatal("no confirmation")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(original), "Created.md")); !os.IsNotExist(err) {
		t.Fatal("created without confirmation")
	}
	model, cmd := m.Update(key("j"))
	m = model.(Model)
	if cmd == nil || !m.creating {
		t.Fatal("creation not scheduled")
	}
	model, _ = m.Update(cmd())
	m = model.(Model)
	if _, err := os.Stat(filepath.Join(filepath.Dir(original), "Created.md")); err != nil {
		t.Fatal(err)
	}
}
func TestStaleLinkResolutionDiscarded(t *testing.T) {
	m := New()
	m.panel = "links"
	m.docs = []index.Document{{Path: "A.md"}}
	old := m.follow("A")
	m.navID++
	model, cmd := m.Update(old())
	m = model.(Model)
	if cmd != nil || m.missing != "" || m.panel != "links" {
		t.Fatal("stale link resolution applied")
	}
}
func TestFullTextSearchResults(t *testing.T) {
	m := New()
	m.docs = []index.Document{{Path: "a.md", Content: "first\nHallo Welt", Tags: []string{"#tag"}}}
	m.panel = "full"
	m.input.SetValue("Hallo #tag")
	cmd := m.fullSearch()
	model, _ := m.Update(cmd())
	m = model.(Model)
	if len(m.items) != 1 || !strings.Contains(m.items[0].label, "a.md:2:") {
		t.Fatalf("results: %#v", m.items)
	}
}
