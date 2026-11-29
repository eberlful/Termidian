// Package vault provides symlink-safe access to a Markdown vault.
package vault

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"golang.org/x/sys/unix"
	"golang.org/x/text/unicode/norm"
)

type Vault struct {
	root    *os.File
	name    string
	path    string
	ignored map[string]bool
}

// Open opens the root without following a final symlink. Ancestors in the user
// supplied root path are resolved by the operating system as usual.
func Open(path string, ignored []string) (*Vault, error) {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return nil, fmt.Errorf("Vault %q kann nicht geöffnet werden: %w", path, err)
	}
	root := os.NewFile(uintptr(fd), path)
	// A directory may be openable but not readable.
	check, err := root.Readdirnames(1)
	_ = check
	if err != nil && err != io.EOF {
		root.Close()
		return nil, fmt.Errorf("Vault %q ist nicht lesbar: %w", path, err)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		root.Close()
		return nil, err
	}
	v := &Vault{root: root, name: filepath.Base(abs), path: abs, ignored: map[string]bool{}}
	for _, s := range ignored {
		v.ignored[s] = true
	}
	return v, nil
}
func (v *Vault) Close() error                 { return v.root.Close() }
func (v *Vault) Name() string                 { return v.name }
func (v *Vault) Path() string                 { return v.path }
func (v *Vault) ignoredName(name string) bool { return strings.HasPrefix(name, ".") }
func (v *Vault) ignoredDir(name string) bool {
	if v.ignoredName(name) {
		return true
	}
	for ignored := range v.ignored {
		if strings.EqualFold(norm.NFC.String(name), norm.NFC.String(ignored)) {
			return true
		}
	}
	return false
}

// open opens every component relative to the anchored directory descriptor.
// O_NOFOLLOW prevents even concurrent symlink replacement from being followed.
func (v *Vault) open(path string, directory bool) (*os.File, error) {
	if path != "." && (!filepath.IsLocal(path) || filepath.Clean(path) != path) {
		return nil, fmt.Errorf("ungültiger Vault-Pfad %q", path)
	}
	fd, err := unix.Openat(int(v.root.Fd()), ".", unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0)
	if err != nil {
		return nil, err
	}
	if path == "." {
		return os.NewFile(uintptr(fd), path), nil
	}
	parts := strings.Split(path, string(filepath.Separator))
	for i, part := range parts {
		if v.ignoredName(part) || ((i < len(parts)-1 || directory) && v.ignoredDir(part)) {
			unix.Close(fd)
			return nil, fmt.Errorf("ignorierter Pfad %q", path)
		}
		flags := unix.O_RDONLY | unix.O_CLOEXEC | unix.O_NOFOLLOW | unix.O_NONBLOCK
		if i < len(parts)-1 || directory {
			flags |= unix.O_DIRECTORY
		}
		next, e := unix.Openat(fd, part, flags, 0)
		unix.Close(fd)
		if e != nil {
			return nil, e
		}
		fd = next
	}
	f := os.NewFile(uintptr(fd), path)
	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !directory && !info.Mode().IsRegular() {
		f.Close()
		return nil, fmt.Errorf("keine reguläre Datei: %s", path)
	}
	return f, nil
}

func (v *Vault) Read(path string) ([]byte, error) {
	if !strings.EqualFold(filepath.Ext(path), ".md") {
		return nil, fmt.Errorf("keine Markdown-Datei: %s", path)
	}
	f, err := v.open(path, false)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	defer f.Close()
	return io.ReadAll(f)
}

// List returns accessible Markdown files and reports any directories that
// could not be read, allowing the caller to show partial results and errors.
func (v *Vault) List() ([]string, error) {
	var files []string
	var failures []string
	var walk func(string)
	walk = func(dir string) {
		f, err := v.open(dir, true)
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", dir, err))
			return
		}
		entries, err := f.ReadDir(-1)
		f.Close()
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", dir, err))
			return
		}
		for _, e := range entries {
			if v.ignoredName(e.Name()) || (e.IsDir() && v.ignoredDir(e.Name())) || e.Type()&os.ModeSymlink != 0 {
				continue
			}
			name := e.Name()
			if dir != "." {
				name = filepath.Join(dir, name)
			}
			if e.IsDir() {
				walk(name)
			} else if e.Type().IsRegular() && strings.EqualFold(filepath.Ext(name), ".md") {
				files = append(files, name)
			}
		}
	}
	walk(".")
	sort.Strings(files)
	if len(failures) > 0 {
		return files, fmt.Errorf("nicht alle Ordner lesbar: %s", strings.Join(failures, "; "))
	}
	return files, nil
}
