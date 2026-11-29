// Package index holds a concurrent, in-memory index of Markdown documents.
package index

import (
	"path"
	"sort"
	"strings"
	"sync"

	"github.com/eberlful/Termidian/internal/markdown"
)

type Document struct {
	Path, Content string
	Links         []markdown.Link
	Tags          []string
}
type Hit struct {
	Path    string
	Line    int
	Snippet string
}
type Index struct {
	mu   sync.RWMutex
	docs map[string]Document
}

func New() *Index { return &Index{docs: make(map[string]Document)} }
func (x *Index) Upsert(name string, content []byte) {
	parsed := markdown.Parse(content)
	doc := Document{Path: name, Content: string(content), Links: parsed.Links, Tags: parsed.Tags}
	x.mu.Lock()
	defer x.mu.Unlock()
	x.docs[name] = doc
}
func (x *Index) Remove(name string) { x.mu.Lock(); defer x.mu.Unlock(); delete(x.docs, name) }
func (x *Index) Snapshot() []Document {
	x.mu.RLock()
	defer x.mu.RUnlock()
	docs := make([]Document, 0, len(x.docs))
	for _, d := range x.docs {
		d.Links = append([]markdown.Link(nil), d.Links...)
		d.Tags = append([]string(nil), d.Tags...)
		docs = append(docs, d)
	}
	sort.Slice(docs, func(i, j int) bool { return docs[i].Path < docs[j].Path })
	return docs
}

// Resolve resolves vault-root-relative paths exactly, or matches all base names
// for pathless targets. It never chooses between duplicate base names. #fragment
// targets and unsafe or absolute paths are unsupported and return no matches.
func Resolve(target string, docs []Document) []string {
	target = strings.TrimSpace(target)
	if target == "" || strings.ContainsAny(target, "#\\") || strings.HasPrefix(target, "/") || path.Clean(target) != target || target == "." || target == ".." || strings.HasPrefix(target, "../") {
		return nil
	}
	if !strings.EqualFold(path.Ext(target), ".md") {
		target += ".md"
	}
	var matches []string
	for _, d := range docs {
		if strings.Contains(target, "/") {
			if d.Path == target {
				matches = append(matches, d.Path)
			}
		} else if path.Base(d.Path) == target {
			matches = append(matches, d.Path)
		}
	}
	sort.Strings(matches)
	return matches
}

// Backlinks returns each source at most once. Ambiguous links count for every
// matching target rather than arbitrarily selecting one of them.
func Backlinks(target string, docs []Document) []string {
	var result []string
	for _, d := range docs {
		for _, link := range d.Links {
			for _, match := range Resolve(link.Target, docs) {
				if match == target {
					result = append(result, d.Path)
					goto next
				}
			}
		}
	next:
	}
	return result
}

// Search matches text case-insensitively within each line. A #tag filter limits
// results to documents containing the exact tag. An empty query returns a
// filename-only hit for each matching document when a tag is supplied.
func Search(docs []Document, query, tag string) []Hit {
	query = strings.ToLower(strings.TrimSpace(query))
	tag = strings.ToLower(strings.TrimSpace(tag))
	var hits []Hit
	if query == "" && tag == "" {
		return hits
	}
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
		if query == "" {
			hits = append(hits, Hit{Path: doc.Path})
			continue
		}
		for i, line := range strings.Split(doc.Content, "\n") {
			if strings.Contains(strings.ToLower(line), query) {
				hits = append(hits, Hit{doc.Path, i + 1, strings.TrimSpace(line)})
			}
		}
	}
	return hits
}
