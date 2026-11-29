package tui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/x/ansi"
)

func TestHighlightPreservesWrapping(t *testing.T) {
	r, err := glamour.NewTermRenderer(glamour.WithStandardStyle("notty"), glamour.WithWordWrap(20))
	if err != nil {
		t.Fatal(err)
	}
	src := "Dies ist #eins und noch ein #zwei sowie `#code`.\n"
	plain, _ := r.Render(src)
	got, err := renderNote(r, []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if ansi.Strip(got) != ansi.Strip(plain) {
		t.Fatalf("wrapping changed: %q", got)
	}
	if strings.Count(got, "\x1b[4m#\x1b[24m") != 2 {
		t.Fatalf("tags missing: %q", got)
	}
}

func TestUnderlineState(t *testing.T) {
	for _, tc := range []struct {
		seq          string
		before, want bool
	}{
		{"\x1b[4m", false, true}, {"\x1b[24m", true, false},
		{"\x1b[0m", true, false}, {"\x1b[38;5;4m", false, false},
		{"\x1b[38;2;4;4;4m", false, false},
	} {
		if got := underlineState(tc.seq, tc.before); got != tc.want {
			t.Fatalf("%q: %v", tc.seq, got)
		}
	}
}
