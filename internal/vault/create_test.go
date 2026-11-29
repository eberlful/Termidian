package vault

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCreateNeverOverwrites(t *testing.T) {
	root := t.TempDir()
	v, err := Open(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	if err = v.CreateDir("Wissen"); err != nil {
		t.Fatal(err)
	}
	if err = v.CreateNote("Wissen/neu.md"); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "Wissen/neu.md")
	if err = os.WriteFile(target, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}
	if err = v.CreateNote("Wissen/neu.md"); err == nil {
		t.Fatal("overwrote existing file")
	}
	data, _ := os.ReadFile(target)
	if string(data) != "original" {
		t.Fatal("file changed")
	}
	outside := t.TempDir()
	if err = os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"../bad.md", ".hidden.md", "link/bad.md", "no.txt"} {
		if err = v.CreateNote(path); err == nil {
			t.Errorf("created unsafe path %q", path)
		}
	}
	if err = v.CreateDir("link/bad"); err == nil {
		t.Fatal("followed symlink")
	}
}
