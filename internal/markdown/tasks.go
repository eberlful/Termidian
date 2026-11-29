package markdown

import (
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/text"
)

type Task struct {
	Line   int
	Text   string
	Status byte
}

var taskLine = regexp.MustCompile(`^[ \t]*-[ \t]+\[([ /xX])\](?:[ \t]+|$)(.*)$`)

// Tasks returns unchecked dash-list tasks outside Markdown code and HTML blocks.
func Tasks(source []byte) []Task {
	var open []Task
	for _, task := range AllTasks(source) {
		if task.Status == ' ' {
			open = append(open, task)
		}
	}
	return open
}

// AllTasks returns tasks in all supported Kanban states.
func AllTasks(source []byte) []Task {
	excluded := make([]bool, len(source))
	tree := goldmark.DefaultParser().Parse(text.NewReader(source))
	_ = ast.Walk(tree, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		switch n.(type) {
		case *ast.CodeBlock, *ast.FencedCodeBlock, *ast.HTMLBlock:
			lines := n.Lines()
			for i := 0; i < lines.Len(); i++ {
				s := lines.At(i)
				for j := s.Start; j < s.Stop && j < len(excluded); j++ {
					excluded[j] = true
				}
			}
			return ast.WalkSkipChildren, nil
		}
		return ast.WalkContinue, nil
	})
	var tasks []Task
	offset := 0
	for i, line := range strings.Split(string(source), "\n") {
		first := offset + len(line) - len(strings.TrimLeft(line, " \t"))
		if first < len(excluded) && !excluded[first] {
			if match := taskLine.FindStringSubmatch(line); match != nil {
				tasks = append(tasks, Task{Line: i + 1, Text: strings.TrimSpace(match[2]), Status: match[1][0]})
			}
		}
		offset += len(line) + 1
	}
	return tasks
}
