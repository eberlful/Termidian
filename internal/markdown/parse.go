// Package markdown extracts Termidian's supported links and tags from Markdown.
package markdown

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

type Link struct {
	Target string
	Label  string
	Embed  bool
}

// Span identifies a byte range in the original Markdown source.
type Span struct{ Start, End int }

type Document struct {
	Links     []Link
	Tags      []string
	TagSpans  []Span
	LinkLines []int
}

// Parse uses Goldmark to identify prose and excludes code spans and code blocks.
// Only contiguous source text can form a wiki link or tag; Markdown escapes are
// not interpreted as link syntax.
func Parse(source []byte) Document {
	allowed := make([]bool, len(source))
	tree := goldmark.DefaultParser().Parse(text.NewReader(source))
	_ = ast.Walk(tree, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n.(type) {
		case *ast.CodeSpan, *ast.CodeBlock, *ast.FencedCodeBlock, *ast.HTMLBlock, *ast.RawHTML:
			return ast.WalkSkipChildren, nil
		case *ast.Text:
			segment := n.(*ast.Text).Segment
			for i := max(0, segment.Start); i < min(len(source), segment.Stop); i++ {
				allowed[i] = true
			}
		}
		return ast.WalkContinue, nil
	})
	var result Document
	seen := map[string]bool{}
	linkLine, lastLinkOffset := 1, 0
	for i := 0; i < len(source); {
		if !allowed[i] {
			i++
			continue
		}
		embed := source[i] == '!' && i+2 < len(source) && source[i+1] == '[' && source[i+2] == '['
		start := i
		if embed {
			start++
		}
		if start+1 < len(source) && source[start] == '[' && source[start+1] == '[' && (start == i || embed) && !escaped(source, i) {
			end := start + 2
			for end+1 < len(source) && allowed[end] && allowed[end+1] && source[end] != '\n' && !(source[end] == ']' && source[end+1] == ']') {
				end++
			}
			if end+1 < len(source) && allowed[start] && allowed[start+1] && allowed[end] && allowed[end+1] && source[end] == ']' && source[end+1] == ']' {
				body := string(source[start+2 : end])
				target, label, hasLabel := strings.Cut(body, "|")
				target = strings.TrimSpace(target)
				label = strings.TrimSpace(label)
				if target != "" && !strings.ContainsAny(target, "[]\n\r|") && (!hasLabel || label != "") {
					if !hasLabel {
						label = target
					}
					result.Links = append(result.Links, Link{target, label, embed})
					linkLine += strings.Count(string(source[lastLinkOffset:i]), "\n")
					lastLinkOffset = i
					result.LinkLines = append(result.LinkLines, linkLine)
					i = end + 2
					continue
				}
			}
		}
		if source[i] == '#' && !escaped(source, i) && tagBoundary(source, i) {
			end := i + 1
			for end < len(source) && allowed[end] {
				r, n := utf8.DecodeRune(source[end:])
				if !unicode.IsLetter(r) && !unicode.IsNumber(r) && r != '_' && r != '-' && r != '/' {
					break
				}
				end += n
			}
			if end > i+1 {
				result.TagSpans = append(result.TagSpans, Span{Start: i, End: end})
				tag := strings.ToLower(string(source[i:end]))
				if !seen[tag] {
					seen[tag] = true
					result.Tags = append(result.Tags, tag)
				}
				i = end
				continue
			}
		}
		_, size := utf8.DecodeRune(source[i:])
		if size == 0 {
			size = 1
		}
		i += size
	}
	return result
}
func escaped(src []byte, at int) bool {
	n := 0
	for at > 0 && src[at-1] == '\\' {
		n++
		at--
	}
	return n%2 == 1
}
func tagBoundary(src []byte, at int) bool {
	if at == 0 {
		return true
	}
	r, _ := utf8.DecodeLastRune(src[:at])
	return !unicode.IsLetter(r) && !unicode.IsNumber(r) && r != '_' && r != '/' && r != '#'
}
