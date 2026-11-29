// Package config loads user settings without writing to a vault.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/BurntSushi/toml"
	"golang.org/x/text/unicode/norm"
)

type Config struct {
	Theme      string   `toml:"theme"`
	IgnoreDirs []string `toml:"ignore_dirs"`
}

func Default() Config { return Config{Theme: "dark"} }
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "termidian", "config.toml"), nil
}

// Load returns defaults when the file does not exist. Unknown keys and invalid
// values are rejected instead of being silently ignored.
func Load(path string) (Config, error) {
	c := Default()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return Config{}, fmt.Errorf("Konfiguration %s: %w", path, err)
	}
	meta, err := toml.Decode(string(data), &c)
	if err != nil {
		return Config{}, fmt.Errorf("Konfiguration %s: %w", path, err)
	}
	if keys := meta.Undecoded(); len(keys) > 0 {
		return Config{}, fmt.Errorf("Konfiguration %s: unbekannter Schlüssel %s", path, keys[0])
	}
	switch c.Theme {
	case "dark", "light", "notty":
	default:
		return Config{}, fmt.Errorf("Konfiguration %s: unbekanntes Theme %q (dark, light, notty)", path, c.Theme)
	}
	var seen []string
	for _, name := range c.IgnoreDirs {
		if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\") || strings.ContainsRune(name, 0) {
			return Config{}, fmt.Errorf("Konfiguration %s: ungültiger Ordnername %q", path, name)
		}
		for _, previous := range seen {
			if strings.EqualFold(norm.NFC.String(previous), norm.NFC.String(name)) {
				return Config{}, fmt.Errorf("Konfiguration %s: doppelter Ordnername %q", path, name)
			}
		}
		seen = append(seen, name)
	}
	return c, nil
}
