package tui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestTreeFolderNavigation(t *testing.T) {
	m := update(New(), tea.WindowSizeMsg{Width: 120, Height: 20})
	m.files = []string{"A/B/note.md", "A/other.md", "root.md"}
	if got := len(m.treeEntries()); got != 5 {
		t.Fatalf("visible rows: %d", got)
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyLeft})
	if len(m.treeEntries()) != 2 || !strings.Contains(m.tree(), "▸ A") {
		t.Fatalf("folder not collapsed: %s", m.tree())
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyDown})
	if m.treeEntries()[m.treeSelected].path != "root.md" {
		t.Fatal("navigation did not skip hidden children")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyUp})
	m = update(m, tea.KeyMsg{Type: tea.KeyRight})
	if len(m.treeEntries()) != 5 {
		t.Fatal("right did not expand folder")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyDown})
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if !m.collapsed["A/B"] || len(m.treeEntries()) != 4 {
		t.Fatal("enter did not collapse nested folder")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyLeft})
	if m.treeSelected != 0 || !m.collapsed["A"] {
		t.Fatal("left did not collapse parent of closed folder")
	}
	m = update(m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.collapsed["A"] || !m.collapsed["A/B"] {
		t.Fatal("nested collapse state was not preserved")
	}
}

func TestTreeLeftFromNote(t *testing.T) {
	m := New()
	m.files = []string{"A/note.md", "root.md"}
	m.treeSelected = 1
	m.treeArrow(true)
	if m.treeSelected != 0 || !m.collapsed["A"] {
		t.Fatal("left from note should select and collapse its parent")
	}
	m.treeSelected = 1
	m.treeArrow(true)
	if m.treeSelected != 1 {
		t.Fatal("left from root note should do nothing")
	}
}
