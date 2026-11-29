package vault

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestRenameNoOverwriteAndConflict(t *testing.T) {
	root := t.TempDir()
	put(t, root, "old.md", "old")
	put(t, root, "exists.md", "keep")
	if err := os.Mkdir(filepath.Join(root, "sub"), 0755); err != nil {
		t.Fatal(err)
	}
	v, err := Open(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	_, version, err := v.ReadVersion("old.md")
	if err != nil {
		t.Fatal(err)
	}
	if moved, err := v.Rename("old.md", "exists.md", version); err == nil || moved {
		t.Fatalf("overwrote destination: %v %v", moved, err)
	}
	if moved, err := v.Rename("old.md", "../escape.md", version); err == nil || moved {
		t.Fatal("accepted traversal")
	}
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if moved, err := v.Rename("old.md", "link/escape.md", version); err == nil || moved {
		t.Fatal("followed symlink")
	}
	if err := os.Symlink(filepath.Join(outside, "target.md"), filepath.Join(root, "target.md")); err != nil {
		t.Fatal(err)
	}
	if moved, err := v.Rename("old.md", "target.md", version); err == nil || moved {
		t.Fatal("overwrote symlink")
	}
	if moved, err := v.Rename("old.md", "sub/neu.md", version); err != nil || !moved {
		t.Fatalf("rename: %v %v", moved, err)
	}
	if data, _ := os.ReadFile(filepath.Join(root, "exists.md")); string(data) != "keep" {
		t.Fatal("destination changed")
	}
	if data, _ := os.ReadFile(filepath.Join(root, "sub/neu.md")); string(data) != "old" {
		t.Fatal("source lost")
	}
	if err := os.WriteFile(filepath.Join(root, "sub/neu.md"), []byte("extern"), 0644); err != nil {
		t.Fatal(err)
	}
	if moved, err := v.Rename("sub/neu.md", "other.md", version); moved || !errors.Is(err, ErrConflict) {
		t.Fatalf("stale source: %v %v", moved, err)
	}
}
func TestSaveAsExclusiveAndPreservesOriginal(t *testing.T) {
	root := t.TempDir()
	put(t, root, "old.md", "external")
	put(t, root, "existing.md", "keep")
	v, err := Open(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	if _, err = v.SaveAs("existing.md", []byte("local")); err == nil {
		t.Fatal("overwrote file")
	}
	if err := os.Symlink(filepath.Join(t.TempDir(), "target"), filepath.Join(root, "link.md")); err != nil {
		t.Fatal(err)
	}
	if _, err = v.SaveAs("link.md", []byte("local")); err == nil {
		t.Fatal("overwrote symlink")
	}
	if _, err = v.SaveAs("copy.md", []byte("local")); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{"old.md": "external", "existing.md": "keep", "copy.md": "local"} {
		b, e := os.ReadFile(filepath.Join(root, path))
		if e != nil || string(b) != want {
			t.Fatalf("%s: %q %v", path, b, e)
		}
	}
	entries, _ := os.ReadDir(root)
	if len(entries) != 4 {
		t.Fatalf("temporary files remain: %v", entries)
	}
}

type failingWriter struct {
	phase  string
	closed bool
}

var injected = errors.New("injected failure")

func (f *failingWriter) Chmod(os.FileMode) error {
	if f.phase == "chmod" {
		return injected
	}
	return nil
}
func (f *failingWriter) Write(b []byte) (int, error) {
	if f.phase == "write" {
		return 0, injected
	}
	if f.phase == "short" {
		return 0, nil
	}
	return len(b), nil
}
func (f *failingWriter) Sync() error {
	if f.phase == "sync" {
		return injected
	}
	return nil
}
func (f *failingWriter) Close() error {
	f.closed = true
	if f.phase == "close" {
		return injected
	}
	return nil
}
func TestWriteFailuresAndCleanup(t *testing.T) {
	for _, phase := range []string{"chmod", "write", "short", "sync", "close"} {
		t.Run(phase, func(t *testing.T) {
			fake := &failingWriter{phase: phase}
			err := writeSynced(fake, 0600, []byte("content"))
			if err == nil || !fake.closed {
				t.Fatalf("err=%v closed=%v", err, fake.closed)
			}
			if phase == "short" && !errors.Is(err, io.ErrShortWrite) {
				t.Fatalf("short write: %v", err)
			}
			root := t.TempDir()
			put(t, root, "note.md", "old")
			v, e := Open(root, nil)
			if e != nil {
				t.Fatal(e)
			}
			defer v.Close()
			_, ver, e := v.ReadVersion("note.md")
			if e != nil {
				t.Fatal(e)
			}
			_, err = v.save("note.md", ver, []byte("new"), func(file syncWriter, _ os.FileMode, _ []byte) error { file.Close(); return injected })
			if !errors.Is(err, injected) {
				t.Fatalf("injection: %v", err)
			}
			entries, e := os.ReadDir(root)
			if e != nil || len(entries) != 1 {
				t.Fatalf("temporary not removed: %v %v", entries, e)
			}
			b, _ := os.ReadFile(filepath.Join(root, "note.md"))
			if string(b) != "old" {
				t.Fatal("original changed")
			}
		})
	}
}
