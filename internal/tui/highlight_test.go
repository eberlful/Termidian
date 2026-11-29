package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/x/ansi"
)

func TestTagHighlight(t *testing.T) {
	for _, theme := range []string{"dark", "light", "notty"} {
		r, err := glamour.NewTermRenderer(glamour.WithStandardStyle(theme), glamour.WithWordWrap(80))
		if err != nil {
			t.Fatal(err)
		}
		source := "Hallo #projekt und #projekt. `#code` sowie \\#escaped.\n\n```\n#codeblock\n```\n"
		plain, err := r.Render(source)
		if err != nil {
			t.Fatal(err)
		}
		got, err := renderNote(r, []byte(source))
		if err != nil {
			t.Fatal(err)
		}
		if ansi.Strip(got) != ansi.Strip(plain) {
			t.Fatalf("%s: text changed", theme)
		}
		if strings.Count(got, "\x1b[4m#\x1b[24m") != 2 {
			t.Fatalf("%s: missing tag highlights: %q", theme, got)
		}
	}
}
