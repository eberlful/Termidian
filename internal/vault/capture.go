package vault

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// Capture creates a uniquely named inbox note without following symlinks or replacing files.
func (v *Vault) Capture(data []byte) (string, error) {
	if strings.TrimSpace(string(data)) == "" {
		return "", fmt.Errorf("leere Eingabe")
	}
	if err := v.CreateDir("Inbox"); err != nil && !os.IsExist(err) {
		return "", err
	}
	dir, err := v.open("Inbox", true)
	if err != nil {
		return "", err
	}
	defer dir.Close()
	for i := 0; i < 10; i++ {
		var id [16]byte
		if _, err = rand.Read(id[:]); err != nil {
			return "", err
		}
		name := hex.EncodeToString(id[:]) + ".md"
		fd, e := unix.Openat(int(dir.Fd()), name, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_CLOEXEC|unix.O_NOFOLLOW, 0666)
		if os.IsExist(e) {
			continue
		}
		if e != nil {
			return "", e
		}
		f := os.NewFile(uintptr(fd), name)
		_, e = io.Copy(f, strings.NewReader(string(data)))
		if e == nil {
			e = f.Sync()
		}
		if closeErr := f.Close(); e == nil {
			e = closeErr
		}
		path := filepath.Join("Inbox", name)
		if e != nil {
			return path, fmt.Errorf("Notiz möglicherweise unvollständig angelegt (%s): %w", path, e)
		}
		if e = dir.Sync(); e != nil {
			return path, fmt.Errorf("Notiz angelegt (%s), Synchronisierung fehlgeschlagen: %w", path, e)
		}
		return path, nil
	}
	return "", fmt.Errorf("kein freier Dateiname")
}
