package docsindex

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGuardStructureMissingTaskMd(t *testing.T) {
	docs := t.TempDir()
	bad := filepath.Join(docs, "core", "x", ".todo", "in-progress", "no-card")
	if err := os.MkdirAll(bad, 0o755); err != nil {
		t.Fatal(err)
	}
	issues, err := GuardStructure(docs)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, i := range issues {
		if i.Code == "missing_task_md" {
			found = true
		}
	}
	if !found {
		t.Fatalf("%+v", issues)
	}
}

func TestProtectedPath(t *testing.T) {
	if !ProtectedPath("docs/core/board/feature.md") {
		t.Fatal("feature")
	}
	if ProtectedPath("docs/core/board/.todo/draft/x/task.md") {
		t.Fatal("draft task.md is the AI authoring window")
	}
	if !ProtectedPath("docs/core/board/.todo/pending/x/task.md") {
		t.Fatal("task.md seals at pending")
	}
	if !ProtectedPath("docs/core/board/.todo/done-in-review/x/task.md") {
		t.Fatal("task.md stays sealed during review")
	}
	if ProtectedPath("docs/core/board/status.md") {
		t.Fatal("status should not be protected")
	}
}

func TestGuardHumanReports(t *testing.T) {
	docs := t.TempDir()
	epic := filepath.Join(docs, "core", "x")
	if err := os.MkdirAll(epic, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(epic, "feature.md"), []byte("# X\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	// Empty report is a resolved report that was left behind.
	if err := os.WriteFile(filepath.Join(epic, "human-report.md"), []byte("\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	issues, err := GuardHumanReports(docs)
	if err != nil {
		t.Fatal(err)
	}
	if codes(issues)["human_report_empty"] == 0 {
		t.Fatalf("expected human_report_empty, got %+v", issues)
	}
	// A report with a question passes.
	if err := os.WriteFile(filepath.Join(epic, "human-report.md"), []byte("# Human report\n- Pick a look for the goblin.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	issues, _ = GuardHumanReports(docs)
	if len(issues) != 0 {
		t.Fatalf("resolved report should pass, got %+v", issues)
	}
	// A task-level report is the wrong level.
	taskDir := filepath.Join(epic, ".todo", "draft", "a-task")
	if err := os.MkdirAll(taskDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(taskDir, "human-report.md"), []byte("needs a look\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	issues, _ = GuardHumanReports(docs)
	if codes(issues)["human_report_wrong_level"] == 0 {
		t.Fatalf("expected human_report_wrong_level, got %+v", issues)
	}
}
