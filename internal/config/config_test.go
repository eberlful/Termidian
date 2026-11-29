package config

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestLoadDefaultsAndConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.toml")
	c, err := Load(path)
	if err != nil || c.Theme != "dark" {
		t.Fatalf("defaults: %#v %v", c, err)
	}
	if err = os.WriteFile(path, []byte("theme = 'light'\nignore_dirs = ['archive', 'Build Ordner']\n"), 0600); err != nil {
		t.Fatal(err)
	}
	c, err = Load(path)
	if err != nil || c.Theme != "light" || !reflect.DeepEqual(c.IgnoreDirs, []string{"archive", "Build Ordner"}) {
		t.Fatalf("config: %#v %v", c, err)
	}
}
func TestInvalidConfig(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	for _, text := range []string{"theme = 'unknown'", "theme = 123", "theme = [", "ignore_dirs = ['../x']", "ignore_dirs = ['a/b']", "ignore_dirs = ['x','x']", "other = true"} {
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); err == nil || !strings.Contains(err.Error(), "Konfiguration") {
			t.Errorf("%q: %v", text, err)
		}
	}
}
func TestDefaultPath(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	p, err := DefaultPath()
	if err != nil || filepath.Base(p) != "config.toml" || filepath.Base(filepath.Dir(p)) != "termidian" {
		t.Fatalf("%q %v", p, err)
	}
}
