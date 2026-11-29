package watcher

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func waitFor(t *testing.T, w *Watcher, want string) {
	t.Helper()
	deadline := time.After(5 * time.Second)
	for {
		select {
		case b, ok := <-w.Events():
			if !ok {
				t.Fatal("watcher closed")
			}
			if b.Err != nil {
				t.Fatal(b.Err)
			}
			for _, p := range b.Paths {
				if p == want {
					return
				}
			}
		case <-deadline:
			t.Fatalf("no event for %s", want)
		}
	}
}
func TestIgnoredDirectoriesNotWatched(t *testing.T) {
	root := t.TempDir()
	for _, name := range []string{"SKIP", "keep"} {
		if err := os.Mkdir(filepath.Join(root, name), 0755); err != nil {
			t.Fatal(err)
		}
	}
	w, err := Open(root, "skip")
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	for _, path := range w.raw.WatchList() {
		if path == filepath.Join(root, "SKIP") {
			t.Fatal("ignored directory watched")
		}
	}
}
func TestAtomicReplacementAndNewDirectory(t *testing.T) {
	root := t.TempDir()
	note := filepath.Join(root, "note.md")
	if err := os.WriteFile(note, []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}
	w, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	defer w.Close()
	tmp := filepath.Join(root, ".tmp")
	if err = os.WriteFile(tmp, []byte("b"), 0644); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(tmp, note); err != nil {
		t.Fatal(err)
	}
	waitFor(t, w, "note.md")
	if err = os.Mkdir(filepath.Join(root, "new"), 0755); err != nil {
		t.Fatal(err)
	}
	waitFor(t, w, "new")
	if err = os.WriteFile(filepath.Join(root, "new", "child.md"), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	waitFor(t, w, "new/child.md")
}
