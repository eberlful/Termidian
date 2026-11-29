package index

import (
	"strings"

	"github.com/eberlful/Termidian/internal/markdown"
)

type TaskHit struct {
	Path string
	Line int
	Text string
}
type LinkIssue struct {
	Path                  string
	Line                  int
	Target, Label, Status string
}

func OpenTasks(docs []Document, tag string) []TaskHit {
	tag = strings.ToLower(strings.TrimSpace(tag))
	var hits []TaskHit
	for _, doc := range docs {
		if tag != "" {
			found := false
			for _, t := range doc.Tags {
				if t == tag {
					found = true
					break
				}
			}
			if !found {
				continue
			}
		}
		for _, task := range markdown.Tasks([]byte(doc.Content)) {
			hits = append(hits, TaskHit{doc.Path, task.Line, task.Text})
		}
	}
	return hits
}

// LinkIssues excludes unsupported targets, which cannot be diagnosed reliably.
func LinkIssues(docs []Document) []LinkIssue {
	var issues []LinkIssue
	for _, doc := range docs {
		parsed := markdown.Parse([]byte(doc.Content))
		for i, link := range parsed.Links {
			if normalizedTarget(link.Target) == "" {
				continue
			}
			matches := Resolve(link.Target, docs)
			status := ""
			if len(matches) == 0 {
				status = "Ziel fehlt"
			} else if len(matches) > 1 {
				status = "mehrdeutig"
			}
			if status != "" {
				issues = append(issues, LinkIssue{doc.Path, parsed.LinkLines[i], link.Target, link.Label, status})
			}
		}
	}
	return issues
}
