package vault

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

func (v *Vault) noteParent(path string) (*os.File, string, error) {
	if !filepath.IsLocal(path) || filepath.Clean(path) != path || !strings.EqualFold(filepath.Ext(path), ".md") || v.ignoredName(filepath.Base(path)) {
		return nil, "", fmt.Errorf("ungültiger Notizpfad %q", path)
	}
	dir, err := v.open(filepath.Dir(path), true)
	return dir, filepath.Base(path), err
}

// Rename moves an unchanged note without replacing any existing destination.
// moved reports whether the rename occurred even if subsequent syncing fails.
// A concurrent source change between the check and the syscall is still possible.
func (v *Vault) Rename(oldPath, newPath string, expected Version) (moved bool, err error) {
	oldDir, oldName, err := v.noteParent(oldPath)
	if err != nil {
		return false, err
	}
	defer oldDir.Close()
	newDir, newName, err := v.noteParent(newPath)
	if err != nil {
		return false, err
	}
	defer newDir.Close()
	current, err := readAt(oldDir, oldName)
	if err != nil || !current.equal(expected) {
		return false, fmt.Errorf("%w: %s", ErrConflict, oldPath)
	}
	if err = renameNoReplace(int(oldDir.Fd()), oldName, int(newDir.Fd()), newName); err != nil {
		return false, err
	}
	if err = newDir.Sync(); err != nil {
		return true, fmt.Errorf("umbenannt, Synchronisierung des Zielordners fehlgeschlagen: %w", err)
	}
	if err = oldDir.Sync(); err != nil {
		return true, fmt.Errorf("umbenannt, Synchronisierung des Quellordners fehlgeschlagen: %w", err)
	}
	return true, nil
}

type syncWriter interface {
	Write([]byte) (int, error)
	Sync() error
	Close() error
	Chmod(os.FileMode) error
}

func writeSynced(f syncWriter, mode os.FileMode, content []byte) error {
	err := f.Chmod(mode)
	if err == nil {
		var n int
		n, err = f.Write(content)
		if err == nil && n != len(content) {
			err = io.ErrShortWrite
		}
	}
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	return err
}
func tempFile(dir *os.File) (string, *os.File, error) {
	var token [16]byte
	if _, err := rand.Read(token[:]); err != nil {
		return "", nil, err
	}
	name := ".termidian-" + hex.EncodeToString(token[:]) + ".tmp"
	fd, err := unix.Openat(int(dir.Fd()), name, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0600)
	if err != nil {
		return "", nil, err
	}
	return name, os.NewFile(uintptr(fd), name), nil
}

// SaveAs installs a complete new file without replacing an existing path.
func (v *Vault) SaveAs(path string, content []byte) (Version, error) {
	dir, name, err := v.noteParent(path)
	if err != nil {
		return Version{}, err
	}
	defer dir.Close()
	tmp, f, err := tempFile(dir)
	if err != nil {
		return Version{}, err
	}
	defer unix.Unlinkat(int(dir.Fd()), tmp, 0)
	if err = writeSynced(f, 0600, content); err != nil {
		return Version{}, fmt.Errorf("temporäre Datei: %w", err)
	}
	if err = renameNoReplace(int(dir.Fd()), tmp, int(dir.Fd()), name); err != nil {
		return Version{}, err
	}
	if err = dir.Sync(); err != nil {
		return Version{}, fmt.Errorf("Datei angelegt, Verzeichnissynchronisierung fehlgeschlagen: %w", err)
	}
	version, err := readAt(dir, name)
	if err != nil || version.hash != sha256.Sum256(content) {
		return Version{}, fmt.Errorf("%w: Kopie nach Speichern verändert", ErrConflict)
	}
	return version, nil
}
