package vault

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestCaptureConcurrentAndSymlink(t *testing.T) {
	root := t.TempDir()
	v, err := Open(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	var wg sync.WaitGroup
	errs := make(chan error, 20)
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _, err := v.Capture([]byte("Hallo\nWelt")); errs <- err }()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(filepath.Join(root, "Inbox"))
	if err != nil || len(entries) != 20 {
		t.Fatalf("entries %d: %v", len(entries), err)
	}
	for _, e := range entries {
		data, err := os.ReadFile(filepath.Join(root, "Inbox", e.Name()))
		if err != nil || string(data) != "Hallo\nWelt" {
			t.Fatalf("content %q: %v", data, err)
		}
	}
	other := t.TempDir()
	root2 := t.TempDir()
	if err := os.Symlink(other, filepath.Join(root2, "Inbox")); err != nil {
		t.Fatal(err)
	}
	v2, err := Open(root2, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v2.Close()
	if _, err := v2.Capture([]byte("x")); err == nil {
		t.Fatal("followed symlink")
	}
	entries, err = os.ReadDir(other)
	if err != nil || len(entries) != 0 {
		t.Fatal("outside vault modified")
	}
}
