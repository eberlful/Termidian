package vault

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

var ErrConflict = errors.New("Datei wurde extern geändert, ersetzt oder gelöscht")

// Version records both file identity and bytes, so atomic replacement and
// in-place modifications are detected even when the content size is unchanged.
type Version struct {
	info os.FileInfo
	hash [32]byte
}

func (a Version) Equal(b Version) bool { return a.equal(b) }

func (a Version) equal(b Version) bool {
	return a.info != nil && b.info != nil && os.SameFile(a.info, b.info) && a.info.Size() == b.info.Size() && a.info.ModTime().Equal(b.info.ModTime()) && a.info.Mode() == b.info.Mode() && a.hash == b.hash
}

func readVersion(f *os.File) ([]byte, Version, error) {
	before, err := f.Stat()
	if err != nil {
		return nil, Version{}, err
	}
	if !before.Mode().IsRegular() {
		return nil, Version{}, fmt.Errorf("keine reguläre Datei")
	}
	data, err := io.ReadAll(f)
	if err != nil {
		return nil, Version{}, err
	}
	after, err := f.Stat()
	if err != nil {
		return nil, Version{}, err
	}
	if !os.SameFile(before, after) || before.Size() != after.Size() || !before.ModTime().Equal(after.ModTime()) || before.Mode() != after.Mode() {
		return nil, Version{}, ErrConflict
	}
	return data, Version{after, sha256.Sum256(data)}, nil
}
func (v *Vault) ReadVersion(path string) ([]byte, Version, error) {
	if !strings.EqualFold(filepath.Ext(path), ".md") {
		return nil, Version{}, fmt.Errorf("keine Markdown-Datei: %s", path)
	}
	f, err := v.open(path, false)
	if err != nil {
		return nil, Version{}, fmt.Errorf("%s: %w", path, err)
	}
	defer f.Close()
	return readVersion(f)
}
func readAt(dir *os.File, name string) (Version, error) {
	fd, err := unix.Openat(int(dir.Fd()), name, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
	if err != nil {
		return Version{}, err
	}
	f := os.NewFile(uintptr(fd), name)
	defer f.Close()
	_, version, err := readVersion(f)
	return version, err
}

// Save atomically replaces an existing note only if its snapshot still matches.
// As with other optimistic checks, another process can write between the last
// check and rename; no exclusive inter-process locking is implied.
func (v *Vault) Save(path string, expected Version, content []byte) (Version, error) {
	return v.save(path, expected, content, writeSynced)
}

func (v *Vault) save(path string, expected Version, content []byte, write func(syncWriter, os.FileMode, []byte) error) (Version, error) {
	if !filepath.IsLocal(path) || filepath.Clean(path) != path || !strings.EqualFold(filepath.Ext(path), ".md") || v.ignoredName(filepath.Base(path)) {
		return Version{}, fmt.Errorf("ungültiger Notizpfad %q", path)
	}
	dir, err := v.open(filepath.Dir(path), true)
	if err != nil {
		return Version{}, err
	}
	defer dir.Close()
	name := filepath.Base(path)
	check := func() error {
		current, e := readAt(dir, name)
		if e != nil || !current.equal(expected) {
			return fmt.Errorf("%w: %s", ErrConflict, path)
		}
		return nil
	}
	if err = check(); err != nil {
		return Version{}, err
	}
	temp, f, err := tempFile(dir)
	if err != nil {
		return Version{}, err
	}
	defer unix.Unlinkat(int(dir.Fd()), temp, 0)
	err = write(f, expected.info.Mode().Perm(), content)
	if err != nil {
		return Version{}, fmt.Errorf("temporäre Datei: %w", err)
	}
	if err = check(); err != nil {
		return Version{}, err
	}
	if err = unix.Renameat(int(dir.Fd()), temp, int(dir.Fd()), name); err != nil {
		return Version{}, err
	}
	if err = dir.Sync(); err != nil {
		return Version{}, fmt.Errorf("Datei ersetzt, aber Verzeichnissynchronisierung fehlgeschlagen: %w", err)
	}
	// Verify the newly installed file has not already been replaced by another process.
	current, err := readAt(dir, name)
	if err != nil || current.hash != sha256.Sum256(content) {
		return Version{}, fmt.Errorf("%w: Datei nach Speichern verändert", ErrConflict)
	}
	return current, nil
}
