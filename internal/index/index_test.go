package index

import (
	"fmt"
	"reflect"
	"sync"
	"testing"
)

func TestResolutionAndBacklinks(t *testing.T) {
	x := New()
	x.Upsert("A/Notiz.md", []byte("eins"))
	x.Upsert("B/Notiz.md", []byte("zwei"))
	x.Upsert("Quelle.md", []byte("[[Notiz]] [[A/Notiz|Alias]] `[[Falsch]]`"))
	docs := x.Snapshot()
	cases := []struct {
		target string
		want   []string
	}{{"Notiz", []string{"A/Notiz.md", "B/Notiz.md"}}, {"A/Notiz", []string{"A/Notiz.md"}}, {"A/Notiz.md", []string{"A/Notiz.md"}}, {"notiz", nil}, {"../Notiz", nil}, {"/A/Notiz", nil}, {"Notiz#Abschnitt", nil}}
	for _, tc := range cases {
		if got := Resolve(tc.target, docs); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%s: %v", tc.target, got)
		}
	}
	if got := Backlinks("A/Notiz.md", docs); !reflect.DeepEqual(got, []string{"Quelle.md"}) {
		t.Fatalf("backlinks: %v", got)
	}
	x.Remove("B/Notiz.md")
	if got := Resolve("Notiz", x.Snapshot()); !reflect.DeepEqual(got, []string{"A/Notiz.md"}) {
		t.Fatalf("remove: %v", got)
	}
}
func TestSearchAndIncrementalUpdate(t *testing.T) {
	x := New()
	x.Upsert("a.md", []byte("#arbeit\nHallo Welt\nHallo Go"))
	x.Upsert("b.md", []byte("Hallo #privat"))
	hits := Search(x.Snapshot(), "hallo", "#arbeit")
	if len(hits) != 2 || hits[0].Line != 2 || hits[1].Line != 3 {
		t.Fatalf("hits: %#v", hits)
	}
	if hits = Search(x.Snapshot(), "", "#privat"); len(hits) != 1 || hits[0].Path != "b.md" {
		t.Fatalf("tag: %#v", hits)
	}
	x.Upsert("a.md", []byte("#privat\nNeu"))
	if hits = Search(x.Snapshot(), "hallo", ""); len(hits) != 1 || hits[0].Path != "b.md" {
		t.Fatalf("update: %#v", hits)
	}
}
func TestConcurrentSnapshots(t *testing.T) {
	x := New()
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			for n := 0; n < 100; n++ {
				x.Upsert(fmt.Sprintf("%d.md", i), []byte("[[x]] #tag"))
				_ = x.Snapshot()
			}
		}(i)
	}
	wg.Wait()
}
