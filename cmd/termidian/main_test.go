package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eberlful/Termidian/internal/config"
)

func TestInvalidUserConfigReportedBeforeStartingTUI(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	path, err := config.DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, []byte("theme = 'broken'"), 0600); err != nil {
		t.Fatal(err)
	}
	old := os.Args
	os.Args = []string{"termidian", home}
	defer func() { os.Args = old }()
	if err = run(); err == nil || !strings.Contains(err.Error(), "Theme") {
		t.Fatalf("config error: %v", err)
	}
}
