package docsindex

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWalkEpicsAndTodos(t *testing.T) {
	docs := t.TempDir()
	// area/core/board/feature.md + nested main-menu
	board := filepath.Join(docs, "core", "board")
	menu := filepath.Join(board, "main-menu")
	if err := os.MkdirAll(menu, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(board, "feature.md"), []byte("# board\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(menu, "feature.md"), []byte("# menu\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	task := filepath.Join(menu, ".todo", "in-progress", "wire-ui")
	if err := os.MkdirAll(task, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(task, "task.md"), []byte("# t\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(task, "plan.md"), []byte("notes\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	epics, err := WalkEpics(docs, filepath.Join(docs, "core"), 8)
	if err != nil {
		t.Fatal(err)
	}
	if len(epics) < 2 {
		t.Fatalf("epics=%+v", epics)
	}
	tasks, err := ListTasks(docs, menu, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 || tasks[0].Slug != "wire-ui" || tasks[0].Status != "in-progress" {
		t.Fatalf("%+v", tasks)
	}
	if !tasks[0].HasTask {
		t.Fatal("expected task.md")
	}
}
