package tui

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/eberlful/Termidian/internal/vault"
	"github.com/mattn/go-shellwords"
	"golang.org/x/sys/unix"
)

type externalPreparedMsg struct {
	dir, path, original string
	version             vault.Version
	argv                []string
	err                 error
}
type externalExitedMsg struct {
	prepared externalPreparedMsg
	err      error
}
type externalReadMsg struct {
	prepared externalPreparedMsg
	content  string
	err      error
}
type cleanupMsg struct {
	err  error
	path string
}

func (m *Model) externalEditor() tea.Cmd {
	if m.active == "" || m.pending != "" || m.vault == nil {
		m.status = "Keine geladene Notiz für externen Editor"
		return nil
	}
	editor := os.Getenv("EDITOR")
	argv, err := shellwords.Parse(editor)
	if err != nil || len(argv) == 0 {
		m.status = "EDITOR ist leer oder ungültig"
		return nil
	}
	v, path := m.vault, m.active
	m.external = true
	m.status = "Bereite externen Editor vor …"
	return func() tea.Msg {
		msg := externalPreparedMsg{argv: argv}
		data, version, err := v.ReadVersion(path)
		if err != nil {
			msg.err = err
			return msg
		}
		msg.original = string(data)
		msg.version = version
		dir, err := os.MkdirTemp("", "termidian-editor-*")
		if err != nil {
			msg.err = err
			return msg
		}
		msg.dir = dir
		msg.path = filepath.Join(dir, "note.md")
		// The private directory is retained on errors after data has been written.
		if err = os.WriteFile(msg.path, data, 0600); err != nil {
			msg.err = err
			return msg
		}
		return msg
	}
}
func executeExternal(msg externalPreparedMsg) tea.Cmd {
	cmd := exec.Command(msg.argv[0], append(msg.argv[1:], msg.path)...)
	return tea.ExecProcess(cmd, func(err error) tea.Msg { return externalExitedMsg{prepared: msg, err: err} })
}
func readExternal(msg externalPreparedMsg) tea.Cmd {
	return func() tea.Msg {
		fd, err := unix.Open(msg.path, unix.O_RDONLY|unix.O_CLOEXEC|unix.O_NOFOLLOW|unix.O_NONBLOCK, 0)
		if err != nil {
			return externalReadMsg{prepared: msg, err: err}
		}
		f := os.NewFile(uintptr(fd), msg.path)
		defer f.Close()
		info, err := f.Stat()
		if err == nil && !info.Mode().IsRegular() {
			err = fmt.Errorf("keine reguläre Datei")
		}
		var data []byte
		if err == nil {
			data, err = io.ReadAll(f)
		}
		return externalReadMsg{prepared: msg, content: string(data), err: err}
	}
}
func cleanupExternal(dir string) tea.Cmd {
	return func() tea.Msg { return cleanupMsg{err: os.RemoveAll(dir), path: dir} }
}
