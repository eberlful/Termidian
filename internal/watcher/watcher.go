// Package watcher batches directory notifications for a vault.
package watcher

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/fsnotify/fsnotify"
	"golang.org/x/text/unicode/norm"
)

type Batch struct {
	Paths []string
	Err   error
}
type Watcher struct {
	raw     *fsnotify.Watcher
	root    string
	ignored map[string]bool
	output  chan Batch
	done    chan struct{}
	stopped chan struct{}
}

func Open(root string, ignored ...string) (*Watcher, error) {
	raw, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}
	w := &Watcher{raw: raw, root: root, ignored: map[string]bool{}, output: make(chan Batch, 16), done: make(chan struct{}), stopped: make(chan struct{})}
	for _, name := range ignored {
		w.ignored[name] = true
	}
	if err = raw.Add(root); err != nil {
		raw.Close()
		return nil, err
	}
	if err = w.addDirs(); err != nil {
		w.output <- Batch{Paths: []string{"."}, Err: err}
	}
	go w.run()
	return w, nil
}
func (w *Watcher) ignoredDir(name string) bool {
	for ignored := range w.ignored {
		if strings.EqualFold(norm.NFC.String(name), norm.NFC.String(ignored)) {
			return true
		}
	}
	return false
}
func (w *Watcher) Events() <-chan Batch { return w.output }
func (w *Watcher) Close() error         { close(w.done); err := w.raw.Close(); <-w.stopped; return err }
func (w *Watcher) addDirs() error {
	var failures []string
	walkErr := filepath.WalkDir(w.root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			failures = append(failures, fmt.Sprintf("%s: %v", path, err))
			if entry != nil && entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if path != w.root && (strings.HasPrefix(entry.Name(), ".") || entry.Type()&os.ModeSymlink != 0 || (entry.IsDir() && w.ignoredDir(entry.Name()))) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			if err := w.raw.Add(path); err != nil {
				failures = append(failures, fmt.Sprintf("%s: %v", path, err))
				return filepath.SkipDir
			}
		}
		return nil
	})
	if walkErr != nil {
		failures = append(failures, walkErr.Error())
	}
	if len(failures) > 0 {
		return fmt.Errorf("nicht alle Ordner überwacht: %s", strings.Join(failures, "; "))
	}
	return nil
}
func (w *Watcher) run() {
	defer close(w.stopped)
	defer close(w.output)
	paths := map[string]bool{}
	var lastErr error
	var timer *time.Timer
	var tick <-chan time.Time
	reset := func() {
		if timer == nil {
			timer = time.NewTimer(120 * time.Millisecond)
		} else {
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			timer.Reset(120 * time.Millisecond)
		}
		tick = timer.C
	}
	for {
		select {
		case <-w.done:
			if timer != nil {
				timer.Stop()
			}
			return
		case event, ok := <-w.raw.Events:
			if !ok {
				return
			}
			rel, err := filepath.Rel(w.root, event.Name)
			if err != nil || !filepath.IsLocal(rel) {
				continue
			}
			hidden := false
			parts := strings.Split(rel, string(filepath.Separator))
			for i, part := range parts {
				if (part != "." && strings.HasPrefix(part, ".")) || (i < len(parts)-1 && w.ignoredDir(part)) {
					hidden = true
					break
				}
			}
			if hidden {
				continue
			}
			paths[filepath.ToSlash(rel)] = true
			reset()
		case err, ok := <-w.raw.Errors:
			if !ok {
				return
			}
			lastErr = err
			paths["."] = true
			reset()
		case <-tick:
			// Re-register directories after atomic replacements and directory creation.
			if err := w.addDirs(); err != nil {
				lastErr = err
				paths["."] = true
			}
			batch := Batch{Err: lastErr}
			for path := range paths {
				batch.Paths = append(batch.Paths, path)
			}
			paths = map[string]bool{}
			lastErr = nil
			tick = nil
			select {
			case w.output <- batch:
			case <-w.done:
				return
			}
		}
	}
}
