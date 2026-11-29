package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCaptureCLI(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	root := t.TempDir()
	input := filepath.Join(t.TempDir(), "stdin")
	if err := os.WriteFile(input, []byte("erste\nzweite\n"), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(input)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out bytes.Buffer
	if err := capture([]string{"--vault", root}, f, &out); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(root, strings.TrimSpace(out.String())))
	if err != nil || string(data) != "erste\nzweite\n" {
		t.Fatalf("%q %v", data, err)
	}
	if _, err := f.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	if err := capture([]string{"--vault", root, "text"}, f, &out); err == nil {
		t.Fatal("accepted argument and stdin")
	}
	empty, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer empty.Close()
	out.Reset()
	if err := capture([]string{"--vault", root, "text"}, empty, &out); err != nil {
		t.Fatal(err)
	}
	if _, err := empty.Seek(0, 0); err != nil {
		t.Fatal(err)
	}
	if err := capture([]string{"--vault", root}, empty, &out); err == nil {
		t.Fatal("accepted empty input")
	}
}
