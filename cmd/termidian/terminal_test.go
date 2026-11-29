//go:build linux || darwin

package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/creack/pty"
	"golang.org/x/term"
)

// This test exercises Bubble Tea's pause/resume path with a real PTY. It runs
// natively on both Linux and macOS in CI; cross-building is not a substitute.
func TestExternalEditorAndTerminalRestore(t *testing.T) {
	if testing.Short() {
		t.Skip("PTY integration test")
	}
	root := t.TempDir()
	binary := filepath.Join(root, "termidian")
	build := exec.Command("go", "build", "-o", binary, ".")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	vault := filepath.Join(root, "vault")
	if err := os.Mkdir(vault, 0755); err != nil {
		t.Fatal(err)
	}
	note := filepath.Join(vault, "note.md")
	if err := os.WriteFile(note, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}
	editor := filepath.Join(root, "editor")
	if err := os.WriteFile(editor, []byte("#!/bin/sh\nprintf ' edited' >> \"$1\"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	master, slave, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	defer master.Close()
	defer slave.Close()
	if err = pty.Setsize(master, &pty.Winsize{Rows: 24, Cols: 100}); err != nil {
		t.Fatal(err)
	}
	before, err := term.GetState(int(slave.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(binary, vault)
	cmd.Stdin = slave
	cmd.Stdout = slave
	cmd.Stderr = slave
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "EDITOR="+editor, "HOME="+root, "XDG_CONFIG_HOME="+filepath.Join(root, "config"))
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if cmd.ProcessState == nil {
			_ = cmd.Process.Kill()
			_ = cmd.Wait()
		}
	}()
	var mu sync.Mutex
	var output bytes.Buffer
	go func() {
		buf := make([]byte, 4096)
		for {
			n, e := master.Read(buf)
			if n > 0 {
				mu.Lock()
				output.Write(buf[:n])
				mu.Unlock()
			}
			if e != nil {
				return
			}
		}
	}()
	waitFor := func(text string) {
		t.Helper()
		deadline := time.Now().Add(10 * time.Second)
		for time.Now().Before(deadline) {
			mu.Lock()
			found := bytes.Contains(output.Bytes(), []byte(text))
			mu.Unlock()
			if found {
				return
			}
			time.Sleep(30 * time.Millisecond)
		}
		mu.Lock()
		defer mu.Unlock()
		t.Fatalf("missing %q in terminal output:\n%s", text, output.String())
	}
	send := func(s string) {
		t.Helper()
		if _, err := master.Write([]byte(s)); err != nil {
			t.Fatal(err)
		}
	}
	// The initially highlighted note is already loaded as a preview.
	waitFor("Geöffnet:")
	send("\r")
	send("\x10")
	send("Externer Editor")
	time.Sleep(150 * time.Millisecond)
	send("\r")
	waitFor("Externer Editor beendet")
	send("\x13")
	waitFor("Gespeichert:")
	send("\x11")
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("program exit: %v", err)
		}
	case <-time.After(10 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		t.Fatal("program did not exit")
	}
	data, err := os.ReadFile(note)
	if err != nil || string(data) != "original edited" {
		t.Fatal(fmt.Sprintf("note: %q %v", data, err))
	}
	after, err := term.GetState(int(slave.Fd()))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(before, after) {
		t.Fatal("terminal state not restored")
	}
}
