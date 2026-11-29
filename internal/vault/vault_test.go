package vault

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func put(t *testing.T, root, path, data string) {
	t.Helper()
	p := filepath.Join(root, path)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(data), 0644); err != nil {
		t.Fatal(err)
	}
}
func TestListReadAndBoundaries(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	put(t, root, "Wissen/Grüße.md", "# Hallo")
	put(t, root, "a.MD", "A")
	put(t, root, "other.txt", "X")
	put(t, root, ".obsidian/config.md", "hidden")
	put(t, root, "skip/private.md", "ignored")
	put(t, outside, "secret.md", "secret")
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "a.MD"), filepath.Join(root, "linked.md")); err != nil {
		t.Fatal(err)
	}
	v, err := Open(root, []string{"skip"})
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	got, err := v.List()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"Wissen/Grüße.md", "a.MD"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v", got)
	}
	data, err := v.Read("Wissen/Grüße.md")
	if err != nil || string(data) != "# Hallo" {
		t.Fatalf("read %q: %v", data, err)
	}
	for _, p := range []string{"../secret.md", "/etc/passwd.md", "link/secret.md", "linked.md", ".obsidian/config.md", "skip/private.md", "other.txt", "Wissen/../a.MD"} {
		if _, err := v.Read(p); err == nil {
			t.Errorf("read %q unexpectedly succeeded", p)
		}
	}
}
func TestIgnoreDirectoriesNotFiles(t *testing.T) {
	root := t.TempDir()
	put(t, root, "ignored/hidden.md", "hidden")
	put(t, root, "GRÜSSE/hidden.md", "hidden")
	put(t, root, "folder/ignored.md", "file")
	put(t, root, "ignored.md/hidden.md", "hidden")
	v, err := Open(root, []string{"ignored", "ignored.md", "Gru\u0308sse"})
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	files, err := v.List()
	if err != nil || !reflect.DeepEqual(files, []string{"folder/ignored.md"}) {
		t.Fatalf("files: %v %v", files, err)
	}
	if _, err := v.Read("GRÜSSE/hidden.md"); err == nil {
		t.Fatal("case/Unicode variant readable")
	}
	if _, err := v.Read("ignored/hidden.md"); err == nil {
		t.Fatal("ignored directory readable")
	}
	if _, err := v.Read("folder/ignored.md"); err != nil {
		t.Fatal(err)
	}
	if err := v.CreateDir("ignored"); err == nil {
		t.Fatal("created ignored directory")
	}
}
func TestInvalidAndEmpty(t *testing.T) {
	root := t.TempDir()
	if _, err := Open(filepath.Join(root, "missing"), nil); err == nil {
		t.Fatal("missing vault accepted")
	}
	put(t, root, "file", "x")
	if _, err := Open(filepath.Join(root, "file"), nil); err == nil {
		t.Fatal("file accepted")
	}
	v, err := Open(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	files, err := v.List()
	if err != nil || len(files) != 0 {
		t.Fatalf("%v %v", files, err)
	}
	if _, err := v.Read("missing.md"); err == nil || !strings.Contains(err.Error(), "missing.md") {
		t.Fatalf("missing read: %v", err)
	}
}
