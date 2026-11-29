package vault

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAndConflicts(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "note.md")
	if err := os.WriteFile(path, []byte("original"), 0640); err != nil {
		t.Fatal(err)
	}
	v, err := Open(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	_, version, err := v.ReadVersion("note.md")
	if err != nil {
		t.Fatal(err)
	}
	next, err := v.Save("note.md", version, []byte("edited"))
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0640 {
		t.Fatalf("mode %v %v", info, err)
	}
	data, _ := os.ReadFile(path)
	if string(data) != "edited" {
		t.Fatalf("%q", data)
	}
	if _, err = v.Save("note.md", version, []byte("stale")); !errors.Is(err, ErrConflict) {
		t.Fatalf("stale: %v", err)
	}
	if err = os.WriteFile(path, []byte("external"), 0640); err != nil {
		t.Fatal(err)
	}
	if _, err = v.Save("note.md", next, []byte("mine")); !errors.Is(err, ErrConflict) {
		t.Fatalf("external: %v", err)
	}
	data, _ = os.ReadFile(path)
	if string(data) != "external" {
		t.Fatalf("external overwritten: %q", data)
	}
	_, next, err = v.ReadVersion("note.md")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if _, err = v.Save("note.md", next, []byte("mine")); !errors.Is(err, ErrConflict) {
		t.Fatalf("deleted: %v", err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Fatalf("temporary files: %v %v", entries, err)
	}
}
func TestSaveWriteFailureKeepsOriginal(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root bypasses directory permissions")
	}
	root := t.TempDir()
	put(t, root, "note.md", "original")
	v, err := Open(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	_, version, err := v.ReadVersion("note.md")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(root, 0500); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(root, 0700)
	if _, err := v.Save("note.md", version, []byte("changed")); err == nil {
		t.Fatal("save unexpectedly succeeded")
	}
	data, err := os.ReadFile(filepath.Join(root, "note.md"))
	if err != nil || string(data) != "original" {
		t.Fatalf("original: %q %v", data, err)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 {
		t.Fatalf("temporary files: %v %v", entries, err)
	}
}
func TestSaveRejectsReplacementAndSymlink(t *testing.T) {
	root := t.TempDir()
	put(t, root, "note.md", "same")
	v, err := Open(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	_, version, err := v.ReadVersion("note.md")
	if err != nil {
		t.Fatal(err)
	}
	put(t, root, "replacement.md", "same")
	if err = os.Rename(filepath.Join(root, "replacement.md"), filepath.Join(root, "note.md")); err != nil {
		t.Fatal(err)
	}
	if _, err = v.Save("note.md", version, []byte("x")); !errors.Is(err, ErrConflict) {
		t.Fatalf("replacement: %v", err)
	}
	outside := t.TempDir()
	put(t, outside, "note.md", "safe")
	if err = os.Remove(filepath.Join(root, "note.md")); err != nil {
		t.Fatal(err)
	}
	if err = os.Symlink(filepath.Join(outside, "note.md"), filepath.Join(root, "note.md")); err != nil {
		t.Fatal(err)
	}
	if _, err = v.Save("note.md", version, []byte("x")); !errors.Is(err, ErrConflict) {
		t.Fatalf("symlink: %v", err)
	}
	data, _ := os.ReadFile(filepath.Join(outside, "note.md"))
	if string(data) != "safe" {
		t.Fatal("outside overwritten")
	}
}
