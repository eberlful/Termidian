package vault

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// CreateNote creates an empty Markdown file exclusively. Existing paths are
// never replaced, including symlinks. Parent directories must already exist.
func (v *Vault) CreateNote(path string) error {
	if !filepath.IsLocal(path) || filepath.Clean(path) != path || !strings.EqualFold(filepath.Ext(path), ".md") || v.ignoredName(filepath.Base(path)) {
		return fmt.Errorf("ungültiger Notizpfad %q (Endung .md erforderlich)", path)
	}
	dir, err := v.open(filepath.Dir(path), true)
	if err != nil {
		return err
	}
	defer dir.Close()
	fd, err := unix.Openat(int(dir.Fd()), filepath.Base(path), unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0666)
	if err != nil {
		return err
	}
	f := os.NewFile(uintptr(fd), path)
	err = f.Sync()
	closeErr := f.Close()
	if err == nil {
		err = closeErr
	}
	if err != nil {
		return fmt.Errorf("Datei möglicherweise angelegt, Synchronisierung fehlgeschlagen: %w", err)
	}
	if err = dir.Sync(); err != nil {
		return fmt.Errorf("Datei angelegt, Verzeichnissynchronisierung fehlgeschlagen: %w", err)
	}
	return nil
}

// CreateDir creates exactly one directory; it never follows or overwrites a link.
func (v *Vault) CreateDir(path string) error {
	if !filepath.IsLocal(path) || filepath.Clean(path) != path || v.ignoredName(filepath.Base(path)) {
		return fmt.Errorf("ungültiger Ordnerpfad %q", path)
	}
	dir, err := v.open(filepath.Dir(path), true)
	if err != nil {
		return err
	}
	defer dir.Close()
	if err = unix.Mkdirat(int(dir.Fd()), filepath.Base(path), 0777); err != nil {
		return err
	}
	if err = dir.Sync(); err != nil {
		return fmt.Errorf("Ordner angelegt, Verzeichnissynchronisierung fehlgeschlagen: %w", err)
	}
	return nil
}
