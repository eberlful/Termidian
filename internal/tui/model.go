package tui

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/eberlful/Termidian/internal/index"
	"github.com/eberlful/Termidian/internal/markdown"
	"github.com/eberlful/Termidian/internal/vault"
	"github.com/eberlful/Termidian/internal/watcher"
)

type command struct{ label, action string }

var commands = []command{{"Kanbanboard", "kanban"}, {"Gliederung", "outline"}, {"Änderungen vergleichen", "compare"}, {"Offene Aufgaben", "tasks"}, {"Links prüfen", "linkcheck"}, {"Zurück", "history-back"}, {"Vorwärts", "history-forward"}, {"Tags anzeigen", "tags"}, {"Externe Version laden", "reload"}, {"Volltext suchen", "full"}, {"Links anzeigen", "links"}, {"Backlinks anzeigen", "backlinks"}, {"Datei öffnen", "open"}, {"Neue Notiz", "new"}, {"Neuer Ordner", "mkdir"}, {"Notiz umbenennen", "rename"}, {"Notiz bearbeiten", "edit"}, {"Externer Editor", "external"}, {"Speichern", "save"}, {"Speichern unter anderem Namen", "saveas"}, {"Leseansicht", "read"}, {"Hilfe anzeigen", "help"}, {"Fokus wechseln", "focus"}, {"Beenden", "quit"}}

type listMsg struct {
	id    uint64
	files []string
	docs  []index.Document
	err   error
}
type loadMsg struct {
	id            uint64
	path, content string
	raw           string
	version       vault.Version
	err           error
}
type createMsg struct {
	id                  uint64
	path, kind, content string
	version             vault.Version
	moved               bool
	files               []string
	err, listErr        error
}
type saveMsg struct {
	version vault.Version
	content string
	err     error
}
type searchMsg struct {
	id    uint64
	files []string
}
type historyEntry struct {
	path   string
	offset int
}

type Model struct {
	vault                                        *vault.Vault
	width, height, focus, selected, treeSelected int
	help, palette, search                        bool
	input                                        textinput.Model
	viewport                                     viewport.Model
	compareViewport                              viewport.Model
	editor                                       textarea.Model
	version                                      vault.Version
	raw, dialog, afterSave, create, recovery     string
	editing, saving, creating, external          bool
	files, results, activeTags                   []string
	active, pending, status, theme               string
	loadID, searchID, listID, navID              uint64
	watch                                        *watcher.Watcher
	watchStarted                                 bool
	docs                                         []index.Document
	panel, missing, conflict, tagFilter          string
	items                                        []item
	changes                                      map[string]bool
	collapsed                                    map[string]bool
	refreshBusy                                  bool
	history                                      []historyEntry
	historyPos                                   int
	historyLoadID                                uint64
	historyTarget                                int // -1 means a new navigation
	pendingLine                                  int
	compareID                                    uint64
	outline                                      []markdown.Heading
	boardColumn                                  int
}

func safeSource(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, ansi.Strip(s))
}

func New(v ...*vault.Vault) Model {
	input := textinput.New()
	input.Placeholder = "Befehl suchen"
	input.Prompt = "> "
	editor := textarea.New()
	editor.CharLimit = 0
	editor.ShowLineNumbers = false
	m := Model{input: input, viewport: viewport.New(1, 1), compareViewport: viewport.New(1, 1), editor: editor, theme: "dark"}
	if len(v) > 0 {
		m.vault = v[0]
	}
	return m
}
func (m Model) WithTheme(theme string) Model         { m.theme = theme; return m }
func (m Model) WithWatcher(w *watcher.Watcher) Model { m.watch = w; return m }
func (m Model) Init() tea.Cmd {
	if m.vault == nil {
		return nil
	}
	v := m.vault
	return func() tea.Msg {
		files, err := v.List()
		docs, indexErr := initialDocs(v, files)
		if err == nil {
			err = indexErr
		}
		return listMsg{id: 0, files: files, docs: docs, err: err}
	}
}
func (m Model) matches() []command {
	var r []command
	q := strings.ToLower(strings.TrimSpace(m.input.Value()))
	for _, c := range commands {
		if strings.Contains(strings.ToLower(c.label), q) {
			r = append(r, c)
		}
	}
	return r
}
func fuzzy(s, q string) bool {
	q = strings.ToLower(q)
	s = strings.ToLower(s)
	qr := []rune(q)
	i := 0
	for _, r := range s {
		if i < len(qr) && r == qr[i] {
			i++
		}
	}
	return i == len(qr)
}
func (m *Model) startSearch() tea.Cmd {
	m.searchID++
	m.results = nil
	id := m.searchID
	q := strings.TrimSpace(m.input.Value())
	files := m.files
	return func() tea.Msg {
		var results []string
		for _, f := range files {
			if fuzzy(filepath.ToSlash(f), q) {
				results = append(results, f)
			}
		}
		return searchMsg{id, results}
	}
}
func (m *Model) open(path string) tea.Cmd {
	if m.vault == nil {
		return nil
	}
	m.loadID++
	m.historyLoadID = 0
	m.pendingLine = 0
	id := m.loadID
	v := m.vault
	width := m.readerWidth()
	theme := m.theme
	m.pending = path
	m.status = "Lade " + path + " …"
	return func() tea.Msg {
		data, version, err := v.ReadVersion(path)
		if err != nil {
			return loadMsg{id: id, path: path, err: err}
		}
		renderer, err := glamour.NewTermRenderer(glamour.WithStandardStyle(theme), glamour.WithWordWrap(max(1, width)))
		if err != nil {
			return loadMsg{id: id, path: path, err: err}
		}
		content, err := renderNote(renderer, data)
		return loadMsg{id: id, path: path, content: content, raw: string(data), version: version, err: err}
	}
}

// previewTree loads the highlighted note without moving focus to the reader.
// Never replace an editor buffer or interfere with an operation in progress.
func (m *Model) previewTree() tea.Cmd {
	if m.focus != 0 || m.editing || m.saving || m.creating || m.external {
		return nil
	}
	entries := m.treeEntries()
	if m.treeSelected < 0 || m.treeSelected >= len(entries) {
		return nil
	}
	entry := entries[m.treeSelected]
	if entry.dir || entry.path == m.pending || (m.pending == "" && entry.path == m.active) {
		return nil
	}
	m.rememberPosition()
	return m.open(entry.path)
}

func (m Model) sidebarWidth() int {
	return min(30, m.width/3)
}

func (m Model) readerWidth() int {
	if m.width >= 60 {
		return max(1, m.width-m.sidebarWidth()-3)
	}
	return max(1, m.width)
}
func (m Model) readerHeight() int {
	return max(1, m.height-4)
}

func (m *Model) beginSearch() tea.Cmd {
	m.search = true
	m.palette = false
	m.help = false
	m.selected = 0
	m.input.SetValue("")
	m.input.Placeholder = "Datei suchen"
	return tea.Batch(m.input.Focus(), m.startSearch())
}
func (m Model) dirty() bool { return m.editing && m.editor.Value() != m.raw }

func (m *Model) beginEdit() tea.Cmd {
	if m.editing {
		m.status = "Notiz wird bereits bearbeitet"
		return nil
	}
	if m.active == "" || m.pending != "" {
		m.status = "Keine geladene Notiz zum Bearbeiten"
		return nil
	}
	m.editor.SetValue(m.raw)
	// Textarea sanitizes some inputs (tabs, CRLF, control characters) and has
	// a line limit. Refuse editing unless it can represent the note losslessly.
	if m.editor.Value() != m.raw {
		m.status = "Editor kann diese Datei nicht verlustfrei darstellen; Bearbeitung abgebrochen"
		return nil
	}
	m.editing = true
	m.focus = 1
	m.status = "Bearbeiten · Ctrl+S speichern · Esc lesen"
	return m.editor.Focus()
}
func (m *Model) save() tea.Cmd {
	if !m.editing || m.active == "" || m.saving {
		m.status = "Keine bearbeitete Notiz zum Speichern"
		return nil
	}
	m.saving = true
	v, path, version, content := m.vault, m.active, m.version, m.editor.Value()
	m.status = "Speichere " + path + " …"
	return func() tea.Msg {
		next, err := v.Save(path, version, []byte(content))
		return saveMsg{version: next, content: content, err: err}
	}
}

// request defers destructive transitions until the user resolves local edits.
func (m *Model) request(action string) tea.Cmd {
	if m.dirty() {
		m.dialog = action
		return nil
	}
	return m.transition(action)
}
func (m *Model) rememberPosition() {
	if len(m.history) > 0 && m.historyPos < len(m.history) && m.history[m.historyPos].path == m.active {
		m.history[m.historyPos].offset = m.viewport.YOffset
	}
}

func (m *Model) navigate(path string, target int) tea.Cmd {
	m.rememberPosition()
	cmd := m.open(path)
	if cmd != nil {
		m.historyLoadID = m.loadID
		m.historyTarget = target
	}
	return cmd
}

func (m *Model) transition(action string) tea.Cmd {
	m.dialog = ""
	if action == "quit" {
		return tea.Quit
	}
	if action == "external" {
		return m.externalEditor()
	}
	if action == "rename" {
		if m.active == "" || m.pending != "" {
			m.status = "Keine geladene Notiz zum Umbenennen"
			return nil
		}
		return m.beginCreate("rename")
	}
	if action == "read" {
		m.editing = false
		m.editor.Blur()
		return m.open(m.active)
	}
	if action == "history-back" || action == "history-forward" {
		target := m.historyPos - 1
		if action == "history-forward" {
			target = m.historyPos + 1
		}
		if len(m.history) == 0 || target < 0 || target >= len(m.history) {
			m.status = "Kein weiterer Verlaufseintrag"
			return nil
		}
		m.editing = false
		m.editor.Blur()
		m.focus = 1
		return m.navigate(m.history[target].path, target)
	}
	if strings.HasPrefix(action, "openline:") {
		lineText, path, ok := strings.Cut(strings.TrimPrefix(action, "openline:"), ":")
		line, err := strconv.Atoi(lineText)
		if !ok || err != nil || line < 1 {
			m.status = "Ungültige Fundstelle"
			return nil
		}
		m.editing = false
		m.editor.Blur()
		m.focus = 1
		cmd := m.navigate(path, -1)
		m.pendingLine = line
		return cmd
	}
	if strings.HasPrefix(action, "open:") {
		m.editing = false
		m.editor.Blur()
		m.focus = 1
		return m.navigate(strings.TrimPrefix(action, "open:"), -1)
	}
	return nil
}
func (m *Model) beginCreate(kind string) tea.Cmd {
	m.create = kind
	m.palette = false
	m.search = false
	m.help = false
	m.input.SetValue("")
	switch kind {
	case "new":
		m.input.Placeholder = "Pfad zur Notiz (mit .md)"
	case "mkdir":
		m.input.Placeholder = "Pfad zum neuen Ordner"
	case "rename":
		m.input.Placeholder = "Neuer Pfad (mit .md)"
		m.input.SetValue(m.active)
		m.input.CursorEnd()
	case "saveas":
		m.input.Placeholder = "Neuer Pfad für lokale Fassung (mit .md)"
	}
	return m.input.Focus()
}
func (m *Model) createPath() tea.Cmd {
	path, kind, v := m.input.Value(), m.create, m.vault
	oldPath, version, content := m.active, m.version, m.editor.Value()
	if v == nil {
		m.status = "Kein Vault geöffnet"
		return nil
	}
	m.create = ""
	m.input.Blur()
	m.creating = true
	m.listID++
	id := m.listID
	return func() tea.Msg {
		var err error
		var moved bool
		var next vault.Version
		switch kind {
		case "new", "missing":
			err = v.CreateNote(path)
		case "mkdir":
			err = v.CreateDir(path)
		case "rename":
			moved, err = v.Rename(oldPath, path, version)
		case "saveas":
			next, err = v.SaveAs(path, []byte(content))
		}
		files, listErr := v.List()
		return createMsg{id: id, kind: kind, path: path, content: content, version: next, moved: moved, files: files, err: err, listErr: listErr}
	}
}
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case listMsg:
		var watchCmd tea.Cmd
		if m.watch != nil && !m.watchStarted {
			m.watchStarted = true
			watchCmd = waitWatcher(m.watch)
		}
		if msg.id != m.listID {
			return m, watchCmd
		}
		m.files = msg.files
		m.docs = msg.docs
		if msg.err != nil {
			m.status = msg.err.Error()
		} else if len(m.files) == 0 {
			m.status = "Keine Markdown-Dateien gefunden"
		} else {
			m.status = fmt.Sprintf("%d Notizen", len(m.files))
		}
		if m.search {
			return m, tea.Batch(watchCmd, m.startSearch())
		}
		if m.panel == "tags" {
			m.showTags()
		} else if m.panel == "tagfiles" {
			m.showTagFiles(m.tagFilter)
		}
		if m.panel == "full" {
			return m, tea.Batch(watchCmd, m.fullSearch())
		}
		if m.active == "" && m.pending == "" {
			return m, tea.Batch(watchCmd, m.previewTree())
		}
		return m, watchCmd
	case watchMsg:
		if !msg.ok {
			m.status = "Dateiüberwachung beendet"
			return m, nil
		}
		if msg.batch.Err != nil {
			m.status = "Dateiüberwachung: " + msg.batch.Err.Error()
		}
		return m, tea.Batch(waitWatcher(m.watch), m.queueRefresh(msg.batch.Paths))
	case refreshMsg:
		return m, m.onRefresh(msg)
	case boardSaveMsg:
		m.saving = false
		if msg.err != nil {
			m.status = "Kanban: " + msg.err.Error()
		} else {
			m.status = "Aufgabenstatus gespeichert"
		}
		return m, m.queueRefresh([]string{msg.path})
	case navMsg:
		if msg.id == m.navID && m.panel == msg.panel {
			m.items = msg.items
			m.selected = 0
		}
		return m, nil
	case resolveMsg:
		if msg.id == m.navID && m.panel == "links" {
			return m, m.resolved(msg.target, msg.matches)
		}
		return m, nil
	case fullMsg:
		if msg.id == m.searchID && m.panel == "full" {
			m.items = nil
			for _, h := range msg.hits {
				label := h.Path
				if h.Line > 0 {
					label = fmt.Sprintf("%s:%d: %s", h.Path, h.Line, h.Snippet)
				}
				m.items = append(m.items, item{label, h.Path})
			}
			m.selected = 0
		}
		return m, nil
	case createMsg:
		m.creating = false
		if msg.id != m.listID {
			return m, nil
		}
		if msg.listErr == nil {
			m.files = msg.files
		}
		if count := len(m.treeEntries()); m.treeSelected >= count {
			m.treeSelected = max(0, count-1)
		}
		if msg.kind == "rename" && msg.moved {
			m.active = msg.path
			m.conflict = ""
		}
		if msg.kind == "saveas" && msg.err == nil {
			m.active, m.raw, m.version = msg.path, msg.content, msg.version
			m.activeTags = markdown.Parse([]byte(m.raw)).Tags
			m.conflict = ""
		}
		if msg.err != nil {
			m.status = "Aktion fehlgeschlagen: " + msg.err.Error()
		} else {
			m.status = "Erledigt: " + msg.path
			if msg.kind == "rename" {
				m.status += " · Eingehende Links nicht angepasst"
			}
		}
		if msg.listErr != nil {
			m.status += " · " + msg.listErr.Error()
		}
		if msg.kind == "missing" && msg.err == nil {
			return m, tea.Batch(m.queueRefresh([]string{"."}), m.request("open:"+msg.path))
		}
		return m, m.queueRefresh([]string{"."})
	case compareMsg:
		if m.panel == "compare" && msg.id == m.compareID && msg.path == m.active {
			m.compareViewport.SetContent(safeSource(compareResult(msg)))
			m.compareViewport.GotoTop()
		}
		return m, nil
	case loadMsg:
		if msg.id != m.loadID {
			return m, nil
		}
		m.pending = ""
		if msg.err != nil {
			m.status = fmt.Sprintf("%s: %v", msg.path, msg.err)
			return m, m.queueRefresh(nil)
		}
		m.active = msg.path
		m.conflict = ""
		m.raw, m.version = msg.raw, msg.version
		m.activeTags = markdown.Parse([]byte(m.raw)).Tags
		m.viewport.SetContent(msg.content)
		m.viewport.GotoTop()
		if msg.id == m.historyLoadID {
			if m.historyTarget >= 0 && m.historyTarget < len(m.history) {
				m.historyPos = m.historyTarget
				m.viewport.SetYOffset(m.history[m.historyPos].offset)
			} else if len(m.history) == 0 || m.history[m.historyPos].path != msg.path {
				m.history = append(m.history[:min(len(m.history), m.historyPos+1)], historyEntry{path: msg.path})
				m.historyPos = len(m.history) - 1
			}
			m.historyLoadID = 0
		}
		m.status = "Geöffnet: " + msg.path
		if m.pendingLine > 0 {
			// Source view preserves exact line numbers, independently of Markdown wrapping.
			m.viewport.SetContent(safeSource(msg.raw))
			m.viewport.SetYOffset(m.pendingLine - 1)
			m.status = fmt.Sprintf("Quelle: %s:%d · Markdown-Quelltext", msg.path, m.pendingLine)
			m.pendingLine = 0
		}
		if m.panel == "links" {
			return m, tea.Batch(m.showLinks(), m.queueRefresh(nil))
		}
		return m, m.queueRefresh(nil)
	case externalPreparedMsg:
		if msg.err != nil {
			m.external = false
			m.status = "Externer Editor: " + msg.err.Error()
			if msg.dir != "" {
				m.status += " · Kopie: " + msg.dir
				m.recovery = msg.dir
			}
			return m, m.queueRefresh(nil)
		}
		return m, executeExternal(msg)
	case externalExitedMsg:
		if msg.err != nil {
			m.external = false
			m.status = "Externer Editor fehlgeschlagen: " + msg.err.Error() + " · Kopie: " + msg.prepared.path
			m.recovery = msg.prepared.path
			return m, m.queueRefresh(nil)
		}
		return m, readExternal(msg.prepared)
	case externalReadMsg:
		m.external = false
		if msg.err != nil {
			m.status = "Editor-Datei nicht lesbar: " + msg.err.Error() + " · Kopie: " + msg.prepared.dir
			m.recovery = msg.prepared.dir
			return m, m.queueRefresh(nil)
		}
		// Test using a separate textarea before replacing any existing local text.
		candidate := textarea.New()
		candidate.CharLimit = 0
		candidate.ShowLineNumbers = false
		candidate.SetWidth(m.readerWidth())
		candidate.SetHeight(m.readerHeight())
		candidate.SetValue(msg.content)
		if candidate.Value() != msg.content {
			m.status = "Editor-Ergebnis nicht verlustfrei darstellbar · Kopie: " + msg.prepared.path
			m.recovery = msg.prepared.path
			return m, m.queueRefresh(nil)
		}
		m.editor = candidate
		m.editing = true
		m.focus = 1
		m.raw, m.version = msg.prepared.original, msg.prepared.version
		m.activeTags = markdown.Parse([]byte(m.raw)).Tags
		m.status = "Externer Editor beendet · lokale Fassung prüfen und speichern"
		return m, tea.Batch(m.editor.Focus(), cleanupExternal(msg.prepared.dir), m.queueRefresh([]string{filepath.ToSlash(m.active)}))
	case cleanupMsg:
		if msg.err != nil {
			m.status = "Temporäre Kopie nicht entfernt: " + msg.path + ": " + msg.err.Error()
		}
	case saveMsg:
		m.saving = false
		if msg.err != nil {
			m.status = "Speichern fehlgeschlagen: " + msg.err.Error()
			m.afterSave = ""
			return m, m.queueRefresh(nil)
		}
		m.raw, m.version = msg.content, msg.version
		m.activeTags = markdown.Parse([]byte(m.raw)).Tags
		m.conflict = ""
		m.status = "Gespeichert: " + m.active
		if m.afterSave != "" {
			action := m.afterSave
			m.afterSave = ""
			if action == "quit" {
				return m, m.transition(action)
			}
			return m, tea.Batch(m.transition(action), m.queueRefresh([]string{filepath.ToSlash(m.active)}))
		}
		return m, m.queueRefresh([]string{filepath.ToSlash(m.active)})
	case searchMsg:
		if msg.id == m.searchID && m.search {
			m.results = msg.files
			m.selected = 0
		}
	case tea.WindowSizeMsg:
		old := m.readerWidth()
		m.width, m.height = msg.Width, msg.Height
		m.input.Width = max(1, msg.Width-4)
		m.viewport.Width = m.readerWidth()
		m.viewport.Height = m.readerHeight()
		m.compareViewport.Width = max(1, m.width)
		m.compareViewport.Height = max(1, m.height-4)
		m.editor.SetWidth(m.readerWidth())
		m.editor.SetHeight(m.readerHeight())
		if old != m.readerWidth() && !m.editing && !m.external && !m.creating {
			path := m.pending
			if path == "" {
				path = m.active
			}
			if path != "" {
				return m, m.open(path)
			}
		}
	case tea.KeyMsg:
		if m.saving || m.creating || m.external {
			return m, nil
		}
		if m.recovery != "" {
			if msg.String() == "esc" || msg.String() == "enter" {
				m.recovery = ""
			}
			return m, nil
		}
		if m.missing != "" {
			switch msg.String() {
			case "j", "J", "y", "Y":
				m.input.SetValue(m.missing)
				if m.input.Value() != m.missing {
					m.status = "Linkziel nicht verlustfrei darstellbar"
					m.missing = ""
					return m, nil
				}
				m.create = "missing"
				m.missing = ""
				return m, m.createPath()
			case "esc", "n", "N":
				m.missing = ""
				m.status = "Anlegen abgebrochen"
			}
			return m, nil
		}
		if m.dialog != "" {
			switch msg.String() {
			case "s", "S":
				m.afterSave = m.dialog
				m.dialog = ""
				return m, m.save()
			case "v", "V":
				if m.dialog == "rename" {
					m.editor.SetValue(m.raw)
				}
				return m, m.transition(m.dialog)
			case "esc", "a", "A":
				m.dialog = ""
				m.status = "Abgebrochen"
			}
			return m, nil
		}
		if msg.String() == "ctrl+q" {
			return m, m.request("quit")
		}
		if m.create != "" {
			switch msg.String() {
			case "esc":
				m.create = ""
				m.input.Blur()
				return m, nil
			case "enter":
				return m, m.createPath()
			}
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}
		if m.panel == "compare" {
			switch msg.String() {
			case "esc":
				m.panel = ""
				m.compareID++
				return m, nil
			case "j", "down":
				m.compareViewport.LineDown(1)
			case "k", "up":
				m.compareViewport.LineUp(1)
			case "pgdown":
				m.compareViewport.PageDown()
			case "pgup":
				m.compareViewport.PageUp()
			}
			return m, nil
		}
		if m.panel == "kanban" {
			cols := m.boardColumns()
			switch msg.String() {
			case "esc":
				m.panel = ""
			case "left":
				m.boardColumn = max(0, m.boardColumn-1)
				m.selected = 0
			case "right":
				m.boardColumn = min(2, m.boardColumn+1)
				m.selected = 0
			case "up", "k":
				m.selected = max(0, m.selected-1)
			case "down", "j":
				m.selected = min(max(0, len(cols[m.boardColumn])-1), m.selected+1)
			case "H":
				return m, m.moveBoardTask(-1)
			case "L":
				return m, m.moveBoardTask(1)
			case "enter":
				if m.selected < len(cols[m.boardColumn]) {
					task := cols[m.boardColumn][m.selected]
					m.panel = ""
					return m, m.request(fmt.Sprintf("openline:%d:%s", task.line, task.path))
				}
			}
			return m, nil
		}
		if m.panel != "" {
			switch msg.String() {
			case "esc":
				if m.panel == "tagfiles" {
					m.showTags()
					return m, nil
				}
				m.panel = ""
				m.searchID++
				m.input.Blur()
				return m, nil
			case "up":
				if m.selected > 0 {
					m.selected--
				}
				return m, nil
			case "down":
				if m.selected+1 < len(m.items) {
					m.selected++
				}
				return m, nil
			case "enter":
				if m.selected < len(m.items) {
					chosen := m.items[m.selected].target
					if m.panel == "tags" {
						m.showTagFiles(chosen)
						return m, nil
					}
					if m.panel == "links" {
						return m, m.follow(chosen)
					}
					panel := m.panel
					m.panel = ""
					m.input.Blur()
					if panel == "outline" {
						line, err := strconv.Atoi(chosen)
						if err == nil && line > 0 {
							m.viewport.SetContent(safeSource(m.raw))
							m.viewport.SetYOffset(line - 1)
							m.focus = 1
							m.status = fmt.Sprintf("Quelle: %s:%d · Markdown-Quelltext", m.active, line)
						}
						return m, nil
					}
					if panel == "tasks" || panel == "linkcheck" {
						return m, m.request("openline:" + chosen)
					}
					return m, m.request("open:" + chosen)
				}
				return m, nil
			}
			if m.panel == "outline" {
				var cmd tea.Cmd
				m.input, cmd = m.input.Update(msg)
				m.filterOutline()
				return m, cmd
			}
			if m.panel == "tasks" {
				var cmd tea.Cmd
				m.input, cmd = m.input.Update(msg)
				m.selected = 0
				return m, tea.Batch(cmd, m.findTasks())
			}
			if m.panel == "full" {
				var cmd tea.Cmd
				m.input, cmd = m.input.Update(msg)
				m.selected = 0
				return m, tea.Batch(cmd, m.fullSearch())
			}
			return m, nil
		}
		if m.palette || m.search {
			switch msg.String() {
			case "esc":
				m.palette = false
				m.search = false
				m.searchID++
				m.input.Blur()
				return m, nil
			case "up":
				if m.selected > 0 {
					m.selected--
				}
				return m, nil
			case "down":
				n := len(m.matches())
				if m.search {
					n = len(m.results)
				}
				if m.selected+1 < n {
					m.selected++
				}
				return m, nil
			case "enter":
				if m.search {
					if m.selected < len(m.results) {
						path := m.results[m.selected]
						m.search = false
						m.searchID++
						m.input.Blur()
						return m, m.request("open:" + path)
					}
					return m, nil
				}
				matches := m.matches()
				if m.selected < len(matches) {
					action := matches[m.selected].action
					m.palette = false
					m.input.Blur()
					switch action {
					case "kanban":
						m.beginBoard()
						return m, nil
					case "outline":
						return m, m.beginOutline()
					case "compare":
						return m, m.beginCompare()
					case "tasks":
						return m, m.beginTasks()
					case "linkcheck":
						return m, m.checkLinks()
					case "history-back", "history-forward":
						return m, m.request(action)
					case "tags":
						m.showTags()
						return m, nil
					case "full":
						return m, m.beginFullSearch()
					case "links":
						if m.active != "" {
							return m, m.showLinks()
						}
						return m, nil
					case "backlinks":
						if m.active != "" {
							return m, m.showBacklinks()
						}
						return m, nil
					case "reload":
						if m.active != "" {
							return m, m.request("read")
						}
						return m, nil
					case "quit":
						return m, m.request("quit")
					case "new":
						return m, m.beginCreate("new")
					case "mkdir":
						return m, m.beginCreate("mkdir")
					case "rename":
						return m, m.request("rename")
					case "external":
						return m, m.request("external")
					case "saveas":
						if !m.editing {
							m.status = "Keine lokale Editorfassung vorhanden"
							return m, nil
						}
						return m, m.beginCreate("saveas")
					case "edit":
						return m, m.beginEdit()
					case "save":
						return m, m.save()
					case "read":
						if m.editing {
							return m, m.request("read")
						}
					case "help":
						m.help = true
					case "focus":
						m.focus = 1 - m.focus
					case "open":
						return m, m.beginSearch()
					}
				}
				return m, nil
			}
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			m.selected = 0
			if m.search {
				return m, tea.Batch(cmd, m.startSearch())
			}
			return m, cmd
		}
		if m.help {
			switch msg.String() {
			case "esc", "?":
				m.help = false
			case "ctrl+p":
				m.palette = true
				m.help = false
				m.selected = 0
				m.input.SetValue("")
				m.input.Placeholder = "Befehl suchen"
				return m, m.input.Focus()
			}
			return m, nil
		}
		if m.editing {
			switch msg.String() {
			case "ctrl+s":
				return m, m.save()
			case "esc":
				return m, m.request("read")
			case "ctrl+o":
				return m, m.beginSearch()
			case "ctrl+f":
				return m, m.beginFullSearch()
			case "ctrl+n":
				return m, m.beginCreate("new")
			case "ctrl+p":
				m.palette = true
				m.selected = 0
				m.input.SetValue("")
				m.input.Placeholder = "Befehl suchen"
				return m, m.input.Focus()
			}
			var cmd tea.Cmd
			m.editor, cmd = m.editor.Update(msg)
			return m, cmd
		}
		switch msg.String() {
		case "ctrl+f":
			return m, m.beginFullSearch()
		case "t":
			m.showTags()
			return m, nil
		case "l":
			if m.focus == 1 && m.active != "" {
				return m, m.showLinks()
			}
		case "b":
			if m.focus == 1 && m.active != "" {
				return m, m.showBacklinks()
			}
		case "e":
			if m.focus == 1 {
				return m, m.beginEdit()
			}
		case "ctrl+p":
			m.palette = true
			m.help = false
			m.selected = 0
			m.input.SetValue("")
			m.input.Placeholder = "Befehl suchen"
			return m, m.input.Focus()
		case "ctrl+o":
			return m, m.beginSearch()
		case "ctrl+n":
			return m, m.beginCreate("new")
		case "?":
			m.help = !m.help
		case "esc":
			m.help = false
		case "tab", "shift+tab":
			m.focus = 1 - m.focus
		case "j", "down":
			if !m.help {
				if m.focus == 0 && m.treeSelected+1 < len(m.treeEntries()) {
					m.treeSelected++
					return m, m.previewTree()
				} else if m.focus == 1 {
					m.viewport.LineDown(1)
				}
			}
		case "k", "up":
			if !m.help {
				if m.focus == 0 && m.treeSelected > 0 {
					m.treeSelected--
					return m, m.previewTree()
				} else if m.focus == 1 {
					m.viewport.LineUp(1)
				}
			}
		case "pgdown":
			if m.focus == 1 {
				m.viewport.PageDown()
			}
		case "pgup":
			if m.focus == 1 {
				m.viewport.PageUp()
			}
		case "left", "right":
			if m.focus == 0 {
				m.treeArrow(msg.String() == "left")
			}
		case "enter":
			entries := m.treeEntries()
			if m.focus == 0 && m.treeSelected >= 0 && m.treeSelected < len(entries) {
				entry := entries[m.treeSelected]
				if entry.dir {
					m.setFolderClosed(entry.path, !m.collapsed[entry.path])
				} else {
					return m, m.request("open:" + entry.path)
				}
			}
		}
	}
	return m, nil
}
func (m Model) shortcuts() string {
	switch {
	case m.recovery != "":
		return "Enter/Esc: Schließen"
	case m.missing != "":
		return "J: Anlegen · N/Esc: Abbrechen"
	case m.dialog != "":
		return "S: Speichern · V: Verwerfen · Esc/A: Abbrechen"
	case m.create != "":
		return "Enter: Bestätigen · Esc: Abbrechen"
	case m.panel == "compare":
		return "↑/↓ · PgUp/PgDn: Scrollen · Esc: Schließen"
	case m.panel == "kanban":
		return "←/→: Spalte · ↑/↓: Aufgabe · H/L: Verschieben · Enter: Öffnen · Esc: Schließen"
	case m.palette || m.search || m.panel != "":
		return "↑/↓: Auswählen · Enter: Öffnen · Esc: Schließen"
	case m.help:
		return "Esc/?: Hilfe schließen · Ctrl+P: Befehle · Ctrl+Q: Beenden"
	case m.editing:
		return "Ctrl+S: Speichern · Esc: Leseansicht · Ctrl+P: Befehle · Ctrl+Q: Beenden"
	case m.focus == 1:
		return "?: Hilfe · e: Bearbeiten · l/b: Links · t: Tags · Tab: Fokus · Ctrl+P: Befehle · Ctrl+Q: Beenden"
	default:
		return "?: Hilfe · ←/→: Ordner zu/auf · Enter: Öffnen/Umschalten · Tab: Fokus · Ctrl+P: Befehle"
	}
}

func (m Model) View() string {
	if m.width <= 0 || m.height <= 0 {
		return ""
	}
	if m.recovery == "" && m.missing == "" && m.dialog == "" && m.create == "" && (m.search || m.palette || m.panel == "full" || m.panel == "tasks" || m.panel == "outline") {
		return m.searchPopup()
	}
	name := ""
	if m.vault != nil {
		name = " · " + m.vault.Name()
	}
	titleStyle := lipgloss.NewStyle().Bold(true)
	if m.theme == "dark" {
		titleStyle = titleStyle.Foreground(lipgloss.Color("12"))
	} else if m.theme == "light" {
		titleStyle = titleStyle.Foreground(lipgloss.Color("4"))
	}
	title := titleStyle.Render("Termidian" + name)
	status := m.status
	if m.conflict != "" {
		status = "KONFLIKT: " + m.conflict + " · " + status
	}
	if m.editing {
		if m.dirty() {
			status = "UNGESPEICHERT · " + status
		} else {
			status = "BEARBEITEN · " + status
		}
	} else if m.conflict == "" {
		status = "LESEN · " + status
	}
	body := ""
	switch {
	case m.recovery != "":
		body = lipgloss.NewStyle().Width(m.width).Render("Externer Editor: Wiederherstellungskopie erhalten\n\n" + m.recovery + "\n\nEnter/Esc: Schließen")
	case m.missing != "":
		body = "Ziel fehlt: " + m.missing + "\n\nJ: Anlegen · N/Esc: Abbrechen"
	case m.dialog != "":
		body = "Ungespeicherte Änderungen\n\nS: Speichern und fortfahren\nV: Verwerfen und fortfahren\nEsc/A: Abbrechen"
	case m.create != "":
		body = "Pfad relativ zum Vault\n\n" + m.input.View() + "\n\nEnter: Bestätigen · Esc: Abbrechen"
		if m.create == "rename" {
			body += "\nEingehende Links werden nicht angepasst."
		}
	case m.panel == "compare":
		body = "Änderungen vergleichen · Dateisystem → Editor\n" + m.compareViewport.View()
	case m.panel == "kanban":
		body = m.boardView()
	case m.panel != "":
		heading := map[string]string{"linkcheck": "Link-Check · Hinweise", "full": "Volltextsuche (optional #tag)", "links": "Links", "backlinks": "Backlinks", "choices": "Mehrdeutiges Ziel auswählen", "tags": "Tags", "tagfiles": "Notizen mit Tag"}[m.panel]
		if m.panel == "tagfiles" {
			heading += " " + m.tagFilter
		}
		lines := []string{heading}
		if m.panel == "full" {
			lines = append(lines, m.input.View())
		}
		if len(m.items) == 0 {
			lines = append(lines, "Keine Treffer")
		}
		start := max(0, m.selected-max(0, m.height-6))
		end := min(len(m.items), start+max(1, m.height-5))
		for i := start; i < end; i++ {
			marker := "  "
			if i == m.selected {
				marker = "› "
			}
			lines = append(lines, marker+m.items[i].label)
		}
		body = strings.Join(lines, "\n")
	case m.help:
		body = "Hilfe\n\nCtrl+O  Datei suchen\nCtrl+F  Volltextsuche\nl / b   Links / Backlinks\nt       Tags anzeigen\nCtrl+P  Befehlspalette\nTab     Fokus wechseln\nj/k     Navigieren / scrollen\nEnter   Notiz öffnen / Ordner umschalten\n←/→     Ordner zu-/aufklappen\ne       Bearbeiten\nCtrl+S  Speichern (auch über Palette)\nEsc     Leseansicht / Hilfe schließen\nPgUp/PgDn  Seitenweise scrollen\nCtrl+Q  Beenden"
	default:
		left := m.tree()
		leftWidth := m.width
		if m.width >= 60 {
			leftWidth = m.sidebarWidth()
		}
		leftLines := strings.Split(left, "\n")
		for i := range leftLines {
			leftLines[i] = ansi.Truncate(leftLines[i], leftWidth, "")
		}
		left = strings.Join(leftLines, "\n")
		right := breadcrumb(m.active)
		if right == "" {
			right = "Notiz auswählen"
		}
		heading := lipgloss.NewStyle().Bold(true)
		if m.theme != "notty" && m.focus == 1 {
			if m.theme == "light" {
				heading = heading.Foreground(lipgloss.Color("4"))
			} else {
				heading = heading.Foreground(lipgloss.Color("12"))
			}
		}
		right = heading.Render(right)
		if !m.editing && len(m.activeTags) > 0 {
			tags := lipgloss.NewStyle().Bold(true)
			if m.theme == "light" {
				tags = tags.Foreground(lipgloss.Color("4"))
			} else if m.theme == "dark" {
				tags = tags.Foreground(lipgloss.Color("12"))
			}
			right += "  " + tags.Render(strings.Join(m.activeTags, "  "))
		}
		content := m.viewport.View()
		if m.editing {
			content = m.editor.View()
		}
		right = ansi.Truncate(right, m.readerWidth(), "") + "\n" + content
		if m.width >= 60 {
			height := max(1, m.height-3)
			separator := strings.TrimSuffix(strings.Repeat("│\n", height), "\n")
			if m.theme != "notty" {
				separator = lipgloss.NewStyle().Faint(true).Render(separator)
			}
			body = lipgloss.JoinHorizontal(lipgloss.Top,
				lipgloss.NewStyle().Width(leftWidth).Height(height).Render(left),
				" ", separator, " ",
				lipgloss.NewStyle().Width(m.readerWidth()).Height(height).Render(right))
		} else if m.focus == 0 {
			body = left
		} else {
			body = right
		}
	}
	lines := append([]string{title}, strings.Split(body, "\n")...)
	bodyHeight := max(0, m.height-2)
	if len(lines) > bodyHeight {
		lines = lines[:bodyHeight]
	}
	for len(lines) < bodyHeight {
		lines = append(lines, "")
	}
	if m.height > 1 {
		lines = append(lines, status)
	}
	footerStyle := lipgloss.NewStyle().Faint(true)
	lines = append(lines, footerStyle.Render(ansi.Truncate(m.shortcuts(), m.width, "")))
	for i := range lines {
		lines[i] = ansi.Truncate(lines[i], m.width, "")
	}
	return strings.Join(lines, "\n")
}
