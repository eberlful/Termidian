package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eberlful/Termidian/internal/index"
	"github.com/eberlful/Termidian/internal/markdown"
	"github.com/eberlful/Termidian/internal/vault"
)

func TestBoardMoveAndConflict(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "a.md")
	source := "- [ ] Eins\n- [/] Zwei\n- [x] Drei\n```\n- [ ] Beispiel\n```\n"
	if err := os.WriteFile(path, []byte(source), 0600); err != nil {
		t.Fatal(err)
	}
	v, err := vault.Open(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Close()
	m := New(v)
	m.docs = []index.Document{indexed("a.md", []byte(source))}
	m.beginBoard()
	cols := m.boardColumns()
	for i := range cols {
		if len(cols[i]) != 1 {
			t.Fatalf("column %d: %#v", i, cols[i])
		}
	}
	msg := m.moveBoardTask(1)().(boardSaveMsg)
	if msg.err != nil {
		t.Fatal(msg.err)
	}
	data, err := os.ReadFile(path)
	if err != nil || !strings.HasPrefix(string(data), "- [/] Eins\n") {
		t.Fatalf("content %q: %v", data, err)
	}
	// The stale indexed snapshot must never overwrite the newer file.
	m.saving = false
	msg = m.moveBoardTask(1)().(boardSaveMsg)
	if msg.err == nil {
		t.Fatal("expected conflict")
	}
	after, _ := os.ReadFile(path)
	if string(after) != string(data) {
		t.Fatal("conflict overwrote file")
	}
}

func TestBoardTasksIgnoreCode(t *testing.T) {
	tasks := markdown.AllTasks([]byte("- [ ] A\n- [/] B\n- [X] C\n```\n- [x] D\n```\n"))
	if len(tasks) != 3 || tasks[1].Status != '/' || tasks[2].Status != 'X' {
		t.Fatalf("tasks: %#v", tasks)
	}
}
