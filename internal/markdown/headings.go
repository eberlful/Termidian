package markdown

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

type Heading struct {
	Level, Line int
	Text        string
}

// Headings extracts ATX and Setext headings, in source order.
func Headings(source []byte) []Heading {
	tree := goldmark.DefaultParser().Parse(text.NewReader(source))
	var result []Heading
	lastOffset, line := 0, 1
	_ = ast.Walk(tree, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		h, ok := n.(*ast.Heading)
		if !entering || !ok || h.Lines().Len() == 0 {
			return ast.WalkContinue, nil
		}
		offset := h.Lines().At(0).Start
		line += bytes.Count(source[lastOffset:offset], []byte("\n"))
		lastOffset = offset
		result = append(result, Heading{h.Level, line, strings.TrimSpace(string(h.Text(source)))})
		return ast.WalkContinue, nil
	})
	return result
}
