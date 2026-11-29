package tui

import (
	"strings"
	"unicode"

	"github.com/charmbracelet/glamour"
	"github.com/charmbracelet/x/ansi"
	"github.com/eberlful/Termidian/internal/markdown"
)

// renderNote uses the Markdown parser's source ranges to associate tags with
// the rendered text. Sentinels are rendered separately and never displayed;
// styles are applied to the original rendering, preserving its line wrapping.
func renderNote(renderer *glamour.TermRenderer, source []byte) (string, error) {
	plain, err := renderer.Render(string(source))
	if err != nil {
		return "", err
	}
	spans := markdown.Parse(source).TagSpans
	if len(spans) == 0 {
		return plain, nil
	}
	const start = '\u2063'
	const end = '\u2064'
	if strings.ContainsRune(string(source), start) || strings.ContainsRune(string(source), end) {
		return plain, nil
	}
	var marked strings.Builder
	last := 0
	for _, span := range spans {
		marked.Write(source[last:span.Start])
		marked.WriteRune(start)
		marked.Write(source[span.Start:span.End])
		marked.WriteRune(end)
		last = span.End
	}
	marked.Write(source[last:])
	rendered, err := renderer.Render(marked.String())
	if err != nil {
		return plain, nil
	}
	var chars []rune
	var highlight []bool
	inside, starts, ends := false, 0, 0
	for _, r := range ansi.Strip(rendered) {
		switch r {
		case start:
			if inside {
				return plain, nil
			}
			inside = true
			starts++
		case end:
			if !inside {
				return plain, nil
			}
			inside = false
			ends++
		default:
			if !unicode.IsSpace(r) {
				chars = append(chars, r)
				highlight = append(highlight, inside)
			}
		}
	}
	if inside || starts != len(spans) || ends != len(spans) {
		return plain, nil
	}
	var original []rune
	for _, r := range ansi.Strip(plain) {
		if !unicode.IsSpace(r) {
			original = append(original, r)
		}
	}
	if string(original) != string(chars) {
		return plain, nil
	}

	// Decode ANSI sequences instead of changing them. A fresh underline around
	// each marked grapheme survives style resets inserted by the renderer.
	var out strings.Builder
	originalRendering := plain
	index := 0
	underlined := false
	var state byte
	for len(plain) > 0 {
		seq, _, n, next := ansi.DecodeSequence(plain, state, nil)
		if n == 0 {
			return originalRendering, nil
		}
		state = next
		plain = plain[n:]
		visible := ansi.Strip(seq)
		if visible == "" {
			underlined = underlineState(seq, underlined)
			out.WriteString(seq)
			continue
		}
		mark := false
		for _, r := range visible {
			if !unicode.IsSpace(r) {
				if index < len(highlight) && highlight[index] {
					mark = true
				}
				index++
			}
		}
		if mark && !underlined {
			out.WriteString("\x1b[4m")
		}
		out.WriteString(seq)
		if mark && !underlined {
			out.WriteString("\x1b[24m")
		}
	}
	return out.String(), nil
}

// Track underline SGR independently from color parameters, so highlighting a
// tag inside an already-underlined link does not switch the link style off.
func underlineState(seq string, current bool) bool {
	if !strings.HasPrefix(seq, "\x1b[") || !strings.HasSuffix(seq, "m") {
		return current
	}
	params := strings.Split(seq[2:len(seq)-1], ";")
	for i := 0; i < len(params); i++ {
		switch params[i] {
		case "", "0", "24":
			current = false
		case "4", "4:1", "4:2":
			current = true
		case "38", "48", "58":
			if i+1 < len(params) && params[i+1] == "5" {
				i += 2
			} else if i+1 < len(params) && params[i+1] == "2" {
				i += 4
			}
		}
	}
	return current
}
