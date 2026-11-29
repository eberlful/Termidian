package tui

import (
	"path"
	"path/filepath"
	"strings"
)

type treeEntry struct {
	path  string
	depth int
	dir   bool
}

// treeEntries includes only visible rows, so folders participate in navigation.
func (m Model) treeEntries() []treeEntry {
	var entries []treeEntry
	seen := make(map[string]bool)
	for _, file := range m.files {
		parts := strings.Split(filepath.ToSlash(file), "/")
		hidden := false
		for depth := 0; depth < len(parts)-1; depth++ {
			dir := strings.Join(parts[:depth+1], "/")
			if !seen[dir] {
				entries = append(entries, treeEntry{path: dir, depth: depth, dir: true})
				seen[dir] = true
			}
			if m.collapsed[dir] {
				hidden = true
				break
			}
		}
		if !hidden {
			entries = append(entries, treeEntry{path: filepath.ToSlash(file), depth: len(parts) - 1})
		}
	}
	return entries
}

func (m *Model) setFolderClosed(folder string, closed bool) {
	// Copy before changing: Bubble Tea models and test snapshots may share maps.
	collapsed := make(map[string]bool, len(m.collapsed)+1)
	for key, value := range m.collapsed {
		collapsed[key] = value
	}
	if closed {
		collapsed[folder] = true
	} else {
		delete(collapsed, folder)
	}
	m.collapsed = collapsed
}

func (m *Model) treeArrow(close bool) {
	entries := m.treeEntries()
	if m.treeSelected < 0 || m.treeSelected >= len(entries) {
		return
	}
	entry := entries[m.treeSelected]
	if entry.dir && (!close || !m.collapsed[entry.path]) {
		m.setFolderClosed(entry.path, close)
		return
	}
	if close {
		parent := path.Dir(entry.path)
		for i := m.treeSelected - 1; i >= 0; i-- {
			if entries[i].dir && entries[i].path == parent {
				m.treeSelected = i
				m.setFolderClosed(parent, true)
				return
			}
		}
	}
}

func breadcrumb(name string) string {
	name = filepath.ToSlash(name)
	if strings.EqualFold(path.Ext(name), ".md") {
		name = name[:len(name)-len(path.Ext(name))]
	}
	return strings.ReplaceAll(name, "/", " › ")
}

func (m Model) tree() string {
	entries := m.treeEntries()
	if len(entries) == 0 {
		return "Dateien\n\nKeine Notizen"
	}
	heading := "Dateien"
	if m.focus == 0 {
		heading = "Dateien ‹"
	}
	lines := []string{heading}
	capacity := m.readerHeight()
	start := max(0, m.treeSelected-capacity+1)
	end := min(len(entries), start+capacity)
	for i := start; i < end; i++ {
		entry := entries[i]
		marker := "  "
		if !entry.dir && entry.path == filepath.ToSlash(m.active) {
			marker = "▌ "
		}
		if i == m.treeSelected && m.focus == 0 {
			if marker == "▌ " {
				marker = "›▌"
			} else {
				marker = "› "
			}
		}
		icon := ""
		if entry.dir {
			icon = "▾ "
			if m.collapsed[entry.path] {
				icon = "▸ "
			}
		}
		lines = append(lines, marker+strings.Repeat("  ", entry.depth)+icon+path.Base(entry.path))
	}
	return strings.Join(lines, "\n")
}
