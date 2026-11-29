package index

import (
	"reflect"
	"testing"

	"github.com/eberlful/Termidian/internal/markdown"
)

func doc(path, content string) Document {
	p := markdown.Parse([]byte(content))
	return Document{Path: path, Content: content, Links: p.Links, Tags: p.Tags}
}
func TestDiagnostics(t *testing.T) {
	docs := []Document{
		doc("a.md", "#projekt\n- [ ] Gleich\n- [x] fertig\n```\n- [ ] code\n```\n\n    - [ ] eingerückt\n\n[[fehlt]] [[Doppelt]] [[eindeutig]] [[a#abschnitt]]\n"),
		doc("b.md", "- [ ] Gleich\n"), doc("x/Doppelt.md", ""), doc("y/Doppelt.md", ""), doc("eindeutig.md", ""),
	}
	want := []TaskHit{{"a.md", 2, "Gleich"}, {"b.md", 1, "Gleich"}}
	if got := OpenTasks(docs, ""); !reflect.DeepEqual(got, want) {
		t.Fatalf("tasks %#v", got)
	}
	if got := OpenTasks(docs, "#projekt"); !reflect.DeepEqual(got, want[:1]) {
		t.Fatalf("filter %#v", got)
	}
	issues := LinkIssues(docs)
	if len(issues) != 2 || issues[0].Target != "fehlt" || issues[0].Line != 10 || issues[0].Status != "Ziel fehlt" || issues[1].Target != "Doppelt" || issues[1].Status != "mehrdeutig" {
		t.Fatalf("issues %#v", issues)
	}
	docs[0] = doc("a.md", "#projekt\n- [x] Gleich\n")
	if got := OpenTasks(docs, "#projekt"); len(got) != 0 {
		t.Fatalf("done remains %#v", got)
	}
}
