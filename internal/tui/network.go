package tui

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/eberlful/Termidian/internal/index"
	"github.com/eberlful/Termidian/internal/markdown"
	"github.com/eberlful/Termidian/internal/vault"
	"github.com/eberlful/Termidian/internal/watcher"
)

type item struct{ label, target string }
type fullMsg struct {
	id   uint64
	hits []index.Hit
}
type navMsg struct {
	id    uint64
	panel string
	items []item
}
type resolveMsg struct {
	id      uint64
	target  string
	matches []string
}
type watchMsg struct {
	batch watcher.Batch
	ok    bool
}
type refreshMsg struct {
	docs          []index.Document
	files         []string
	err           error
	active        string
	base, version vault.Version
	data          []byte
	activeErr     error
	activeChecked bool
	scanOK        bool
}

func waitWatcher(w *watcher.Watcher) tea.Cmd {
	return func() tea.Msg { batch, ok := <-w.Events(); return watchMsg{batch, ok} }
}
func indexed(name string, data []byte) index.Document {
	p := markdown.Parse(data)
	return index.Document{Path: filepath.ToSlash(name), Content: string(data), Links: p.Links, Tags: p.Tags}
}
func initialDocs(v *vault.Vault, files []string) ([]index.Document, error) {
	var docs []index.Document
	var errors []string
	for _, f := range files {
		data, err := v.Read(f)
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", f, err))
			continue
		}
		docs = append(docs, indexed(f, data))
	}
	if len(errors) > 0 {
		return docs, fmt.Errorf("Notizen nicht lesbar: %s", strings.Join(errors, "; "))
	}
	return docs, nil
}
func (m *Model) queueRefresh(paths []string) tea.Cmd {
	if m.changes == nil {
		m.changes = map[string]bool{}
	}
	for _, p := range paths {
		m.changes[filepath.ToSlash(p)] = true
	}
	if len(m.changes) == 0 || m.refreshBusy || m.saving || m.creating || m.external || m.pending != "" || m.vault == nil {
		return nil
	}
	changed := m.changes
	m.changes = map[string]bool{}
	m.refreshBusy = true
	v, old, active, base := m.vault, m.docs, m.active, m.version
	return func() tea.Msg {
		files, err := v.List()
		result := refreshMsg{files: files, err: err, active: active, base: base}
		// A failed directory scan is incomplete and must not remove indexed documents.
		if err != nil {
			return result
		}
		result.scanOK = true
		previous := make(map[string]index.Document, len(old))
		for _, doc := range old {
			previous[doc.Path] = doc
		}
		touched := func(name string) bool {
			for p := range changed {
				if p == "." || name == p || strings.HasPrefix(name, p+"/") {
					return true
				}
			}
			return false
		}
		for _, name := range files {
			slash := filepath.ToSlash(name)
			doc, exists := previous[slash]
			if !exists || touched(slash) {
				data, e := v.Read(name)
				if e != nil {
					if result.err == nil {
						result.err = fmt.Errorf("%s: %w", name, e)
					}
					if exists {
						result.docs = append(result.docs, doc)
					}
					continue
				}
				if !exists || doc.Content != string(data) {
					doc = indexed(slash, data)
				}
			}
			result.docs = append(result.docs, doc)
		}
		if active != "" && touched(filepath.ToSlash(active)) {
			result.activeChecked = true
			result.data, result.version, result.activeErr = v.ReadVersion(active)
		}
		return result
	}
}
func (m *Model) fullSearch() tea.Cmd {
	m.searchID++
	id := m.searchID
	q := strings.Fields(m.input.Value())
	var words []string
	tag := ""
	for _, word := range q {
		if strings.HasPrefix(word, "#") && tag == "" {
			tag = word
		} else {
			words = append(words, word)
		}
	}
	docs := m.docs
	query := strings.Join(words, " ")
	m.items = nil
	return func() tea.Msg { return fullMsg{id: id, hits: index.Search(docs, query, tag)} }
}
func (m *Model) beginFullSearch() tea.Cmd {
	m.panel = "full"
	m.search = false
	m.palette = false
	m.help = false
	m.selected = 0
	m.input.SetValue("")
	m.input.Placeholder = "Text und optional #tag"
	return tea.Batch(m.input.Focus(), m.fullSearch())
}
func (m *Model) beginOutline() tea.Cmd {
	if m.active == "" || m.pending != "" || m.editing {
		m.status = "Gliederung nur für eine geladene Notiz in der Leseansicht verfügbar"
		return nil
	}
	m.panel = "outline"
	m.outline = markdown.Headings([]byte(m.raw))
	m.input.SetValue("")
	m.input.Placeholder = "Überschrift filtern"
	m.filterOutline()
	return m.input.Focus()
}

func (m *Model) filterOutline() {
	query := strings.ToLower(strings.TrimSpace(m.input.Value()))
	m.items = nil
	m.selected = 0
	for _, heading := range m.outline {
		if strings.Contains(strings.ToLower(heading.Text), query) {
			label := fmt.Sprintf("%s%s  ·  Zeile %d", strings.Repeat("  ", heading.Level-1), heading.Text, heading.Line)
			m.items = append(m.items, item{label, fmt.Sprint(heading.Line)})
		}
	}
}

func (m *Model) beginTasks() tea.Cmd {
	m.panel = "tasks"
	m.palette, m.search, m.help = false, false, false
	m.input.SetValue("")
	m.input.Placeholder = "Optional: #tag"
	return tea.Batch(m.input.Focus(), m.findTasks())
}

func (m *Model) findTasks() tea.Cmd {
	m.navID++
	id, docs, tag := m.navID, m.docs, strings.TrimSpace(m.input.Value())
	m.items = nil
	return func() tea.Msg {
		var items []item
		for _, hit := range index.OpenTasks(docs, tag) {
			items = append(items, item{fmt.Sprintf("%s:%d: %s", hit.Path, hit.Line, hit.Text), fmt.Sprintf("%d:%s", hit.Line, hit.Path)})
		}
		return navMsg{id, "tasks", items}
	}
}

func (m *Model) checkLinks() tea.Cmd {
	m.panel = "linkcheck"
	m.selected = 0
	m.items = nil
	m.navID++
	id, docs := m.navID, m.docs
	return func() tea.Msg {
		var items []item
		for _, issue := range index.LinkIssues(docs) {
			items = append(items, item{fmt.Sprintf("%s:%d: [[%s]] · %s", issue.Path, issue.Line, issue.Target, issue.Status), fmt.Sprintf("%d:%s", issue.Line, issue.Path)})
		}
		return navMsg{id, "linkcheck", items}
	}
}

func (m *Model) showTags() {
	counts := make(map[string]int)
	for _, doc := range m.docs {
		seen := make(map[string]bool)
		for _, tag := range doc.Tags {
			if !seen[tag] {
				counts[tag]++
				seen[tag] = true
			}
		}
	}
	var tags []string
	for tag := range counts {
		tags = append(tags, tag)
	}
	sort.Strings(tags)
	m.panel = "tags"
	m.items = nil
	m.selected = 0
	for _, tag := range tags {
		m.items = append(m.items, item{fmt.Sprintf("%s  ·  %d Notizen", tag, counts[tag]), tag})
	}
}

func (m *Model) showTagFiles(tag string) {
	m.tagFilter = tag
	m.panel = "tagfiles"
	m.items = nil
	m.selected = 0
	for _, hit := range index.Search(m.docs, "", tag) {
		m.items = append(m.items, item{hit.Path, hit.Path})
	}
}

func (m *Model) showLinks() tea.Cmd {
	m.panel = "links"
	m.selected = 0
	m.items = nil
	m.navID++
	id, raw := m.navID, m.raw
	return func() tea.Msg {
		var items []item
		for _, l := range markdown.Parse([]byte(raw)).Links {
			label := l.Label
			if l.Embed {
				label = "! " + label
			}
			items = append(items, item{label + " → " + l.Target, l.Target})
		}
		return navMsg{id, "links", items}
	}
}
func (m *Model) showBacklinks() tea.Cmd {
	m.panel = "backlinks"
	m.selected = 0
	m.items = nil
	m.navID++
	id, active, docs := m.navID, filepath.ToSlash(m.active), m.docs
	return func() tea.Msg {
		var items []item
		for _, p := range index.Backlinks(active, docs) {
			items = append(items, item{p, p})
		}
		return navMsg{id, "backlinks", items}
	}
}
func (m *Model) follow(target string) tea.Cmd {
	if strings.Contains(target, "#") {
		m.status = "Überschriftenlinks werden noch nicht unterstützt"
		return nil
	}
	m.navID++
	id, docs := m.navID, m.docs
	return func() tea.Msg { return resolveMsg{id: id, target: target, matches: index.Resolve(target, docs)} }
}
func (m *Model) resolved(target string, matches []string) tea.Cmd {
	switch len(matches) {
	case 0:
		if target == "" || strings.Contains(target, "\\") || strings.HasPrefix(target, "/") || path.Clean(target) != target || target == ".." || strings.HasPrefix(target, "../") {
			m.status = "Ungültiges Linkziel"
			return nil
		}
		if !strings.EqualFold(path.Ext(target), ".md") {
			target += ".md"
		}
		m.missing = target
		m.panel = ""
		return nil
	case 1:
		m.panel = ""
		return m.request("open:" + matches[0])
	default:
		m.panel = "choices"
		m.selected = 0
		m.items = nil
		for _, p := range matches {
			m.items = append(m.items, item{p, p})
		}
		return nil
	}
}
func (m *Model) onRefresh(msg refreshMsg) tea.Cmd {
	m.refreshBusy = false
	if !msg.scanOK {
		m.status = "Vault-Aktualisierung: " + msg.err.Error()
	} else {
		m.docs = msg.docs
		m.files = msg.files
		if count := len(m.treeEntries()); m.treeSelected >= count {
			m.treeSelected = max(0, count-1)
		}
		if msg.err != nil {
			m.status = "Index: " + msg.err.Error()
		}
	}
	if msg.activeChecked && msg.active != "" && msg.active == m.active && msg.base.Equal(m.version) {
		if msg.activeErr != nil {
			if errors.Is(msg.activeErr, os.ErrNotExist) {
				m.conflict = "Extern gelöscht"
			} else {
				m.conflict = "Extern nicht lesbar: " + msg.activeErr.Error()
			}
		} else if msg.version.Equal(m.version) {
			m.conflict = ""
		} else if m.dirty() || m.saving || m.external || m.creating {
			m.conflict = "Extern geändert · lokale Änderungen erhalten"
		} else if m.editing {
			// Never replace a dirty buffer or silently normalize unsupported text.
			old := m.editor.Value()
			m.editor.SetValue(string(msg.data))
			if m.editor.Value() != string(msg.data) {
				m.editor.SetValue(old)
				m.conflict = "Externe Fassung nicht verlustfrei darstellbar"
			} else {
				m.raw = string(msg.data)
				m.activeTags = markdown.Parse(msg.data).Tags
				m.version = msg.version
				m.conflict = ""
				m.status = "Externe Änderung neu geladen"
			}
		} else if m.pending == "" {
			m.conflict = ""
			return tea.Batch(m.open(m.active), m.queueRefresh(nil))
		} else {
			m.changes[filepath.ToSlash(msg.active)] = true
		}
	}
	if msg.activeChecked && msg.active != "" && msg.active == m.active && !msg.base.Equal(m.version) {
		m.changes[filepath.ToSlash(msg.active)] = true
	}
	if msg.scanOK && m.panel == "kanban" {
		cols := m.boardColumns()
		m.selected = min(m.selected, max(0, len(cols[m.boardColumn])-1))
	}
	if msg.scanOK && (m.panel == "tags" || m.panel == "tagfiles") {
		selected := m.selected
		if m.panel == "tags" {
			m.showTags()
		} else {
			m.showTagFiles(m.tagFilter)
		}
		m.selected = min(selected, max(0, len(m.items)-1))
	}
	if m.panel == "tasks" {
		return tea.Batch(m.findTasks(), m.queueRefresh(nil))
	}
	if m.panel == "linkcheck" {
		return tea.Batch(m.checkLinks(), m.queueRefresh(nil))
	}
	if m.panel == "backlinks" {
		return tea.Batch(m.showBacklinks(), m.queueRefresh(nil))
	}
	if m.panel == "links" {
		return tea.Batch(m.showLinks(), m.queueRefresh(nil))
	}
	if m.panel == "full" {
		return tea.Batch(m.fullSearch(), m.queueRefresh(nil))
	}
	return m.queueRefresh(nil)
}
