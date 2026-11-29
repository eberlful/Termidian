package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/eberlful/Termidian/internal/vault"
)

func TestLayoutUnicodeAndDialogs(t *testing.T) {
	m := New().WithTheme("light")
	m.files = []string{"Wissen/非常に長い名前 äöü 🌈 mit Leerzeichen.md", "🚀/Notiz.md"}
	m.active = m.files[0]
	m.viewport.SetContent("# Grüße 👨‍👩‍👧\n" + strings.Repeat("漢", 100))
	m.items = []item{{label: strings.Repeat("漢字", 40), target: "test"}}
	for _, size := range []tea.WindowSizeMsg{{Width: 1, Height: 1}, {Width: 2, Height: 2}, {Width: 20, Height: 6}, {Width: 59, Height: 12}, {Width: 60, Height: 12}, {Width: 120, Height: 30}} {
		model := update(m, size)
		states := []Model{model, model, model, model, model}
		states[1].panel = "full"
		states[2].dialog = "quit"
		states[3].missing = "非常に長い名前.md"
		states[4].editing = true
		for _, state := range states {
			view := state.View()
			if got := len(strings.Split(view, "\n")); got > size.Height {
				t.Fatalf("%dx%d: %d lines", size.Width, size.Height, got)
			}
			if width := lipgloss.Width(view); width > size.Width {
				t.Fatalf("%dx%d: width %d, %q", size.Width, size.Height, width, view)
			}
		}
	}
}
func TestThemesRender(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.md"), []byte("# Hello"), 0644); err != nil {
		t.Fatal(err)
	}
	v, err := vault.Open(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	for _, theme := range []string{"dark", "light", "notty"} {
		m := New(v).WithTheme(theme)
		m = update(m, tea.WindowSizeMsg{Width: 80, Height: 24})
		msg := m.open("a.md")().(loadMsg)
		if msg.err != nil {
			t.Fatalf("theme %s: %v", theme, msg.err)
		}
		m = update(m, msg)
		if m.theme != theme || !strings.Contains(m.View(), "Termidian") || !strings.Contains(m.viewport.View(), "Hello") {
			t.Fatalf("theme %s", theme)
		}
	}
}
func BenchmarkInitialIndex5000(b *testing.B) {
	root := b.TempDir()
	for i := 0; i < 5000; i++ {
		dir := filepath.Join(root, fmt.Sprintf("folder%02d", i/100))
		if err := os.MkdirAll(dir, 0755); err != nil {
			b.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("note%04d.md", i)), []byte("# Title\n\n[[Other]] #topic\n"), 0644); err != nil {
			b.Fatal(err)
		}
	}
	v, err := vault.Open(root, nil)
	if err != nil {
		b.Fatal(err)
	}
	defer v.Close()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		files, err := v.List()
		if err != nil {
			b.Fatal(err)
		}
		if _, err := initialDocs(v, files); err != nil {
			b.Fatal(err)
		}
	}
}
func BenchmarkTree5000(b *testing.B) {
	m := New()
	m.width = 100
	m.height = 30
	m.files = make([]string, 5000)
	for i := range m.files {
		m.files[i] = fmt.Sprintf("folder%02d/note%04d.md", i/100, i)
	}
	m.treeSelected = 4999
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m.View()
	}
}
