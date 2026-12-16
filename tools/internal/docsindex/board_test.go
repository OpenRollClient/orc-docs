package docsindex

import (
	"path/filepath"
	"testing"
)

func TestBuildBoardRequiresTheRequestedCheckoutDocs(t *testing.T) {
	root := t.TempDir()
	if _, err := BuildBoard(root); err == nil {
		t.Fatal("a checkout without docs succeeded")
	}
	docs := filepath.Join(root, "docs")
	mkTask(t, docs, "core/grid", "in-progress", "extract", "# Extract")
	write(t, filepath.Join(docs, "core", "grid"), "feature.md", "# Grid")
	board, err := BuildBoard(root)
	if err != nil {
		t.Fatal(err)
	}
	if board.DocsRoot != filepath.Join(root, "docs") || len(board.Tasks) != 1 {
		t.Fatalf("unexpected board %+v", board)
	}
	if task := board.Tasks[0]; task.Title != "Extract" || task.Path != "docs/core/grid/.todo/in-progress/extract/task.md" || task.Status != "in-progress" {
		t.Fatalf("unexpected task %+v", task)
	}
}
