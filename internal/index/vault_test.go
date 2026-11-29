package index

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/eberlful/Termidian/internal/vault"
)

func TestVaultIntegration(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "Wissen"), 0755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{"Wissen/Grüße.md": "# Titel\n\n#ideen", "Start.md": "[[Wissen/Grüße|Hallo]]\n`[[Ignorieren]]`"} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	v, err := vault.Open(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	names, err := v.List()
	if err != nil {
		t.Fatal(err)
	}
	idx := New()
	for _, name := range names {
		data, err := v.Read(name)
		if err != nil {
			t.Fatal(err)
		}
		idx.Upsert(filepath.ToSlash(name), data)
	}
	docs := idx.Snapshot()
	if got := Backlinks("Wissen/Grüße.md", docs); !reflect.DeepEqual(got, []string{"Start.md"}) {
		t.Fatalf("backlinks: %v", got)
	}
	if got := Search(docs, "", "#ideen"); len(got) != 1 || got[0].Path != "Wissen/Grüße.md" {
		t.Fatalf("tag search: %v", got)
	}
	if err := os.WriteFile(filepath.Join(root, "Start.md"), []byte("Geändert"), 0644); err != nil {
		t.Fatal(err)
	}
	changed, err := v.Read("Start.md")
	if err != nil {
		t.Fatal(err)
	}
	idx.Upsert("Start.md", changed)
	if got := Backlinks("Wissen/Grüße.md", idx.Snapshot()); len(got) != 0 {
		t.Fatalf("stale backlinks: %v", got)
	}
}
