package docsindex

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMoveTask(t *testing.T) {
	docs := t.TempDir()
	epic := filepath.Join(docs, "core", "demo")
	task := filepath.Join(epic, ".todo", "draft", "my-task")
	if err := os.MkdirAll(task, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(task, "task.md"), []byte("# t\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	from, to, err := MoveTask(task, "in-progress", false)
	if err != nil {
		t.Fatal(err)
	}
	if !isDir(to) || isDir(from) {
		t.Fatalf("from=%s to=%s", from, to)
	}
	if filepath.Base(filepath.Dir(to)) != "in-progress" {
		t.Fatal(to)
	}
}

func TestValidateTransitionHumanGates(t *testing.T) {
	// The human approves a draft into pending; an agent may not.
	if err := ValidateTransition("draft", "pending", false); err == nil {
		t.Fatal("draft -> pending must require --approved")
	}
	if err := ValidateTransition("draft", "pending", true); err != nil {
		t.Fatal(err)
	}
	// Drafts never open directly into execution.
	if err := ValidateTransition("draft", "in-progress", true); err == nil {
		t.Fatal("draft -> in-progress must stay disallowed")
	}
	// The agent lane is pending -> in-progress -> done-in-review.
	if err := ValidateTransition("pending", "in-progress", false); err != nil {
		t.Fatal(err)
	}
	if err := ValidateTransition("in-progress", "done-in-review", false); err != nil {
		t.Fatal(err)
	}
	// Only the human approves done, and done is entered only from review.
	if err := ValidateTransition("done-in-review", "done", false); err == nil {
		t.Fatal("done-in-review -> done must require --approved")
	}
	if err := ValidateTransition("done-in-review", "done", true); err != nil {
		t.Fatal(err)
	}
	if err := ValidateTransition("in-progress", "done", true); err == nil {
		t.Fatal("done must be entered from done-in-review only")
	}
	// Gaps return to in-progress.
	if err := ValidateTransition("done-in-review", "in-progress", false); err != nil {
		t.Fatal(err)
	}
	// Retiring a card is a human decision even with --approved semantics absent.
	if err := ValidateTransition("in-progress", "rejected", false); err == nil {
		t.Fatal("retirement must require --approved")
	}
	if err := ValidateTransition("pending", "rejected", true); err != nil {
		t.Fatal(err)
	}
	// Shipping is the release train's human move, from done only.
	if err := ValidateTransition("done", "done-and-shipped", false); err == nil {
		t.Fatal("shipping must require --approved")
	}
	if err := ValidateTransition("in-progress", "done-and-shipped", true); err == nil {
		t.Fatal("only done may ship")
	}
	// The orchestrator's blocker and unblock moves stay agent-allowed.
	if err := ValidateTransition("in-progress", "blocked", false); err != nil {
		t.Fatal(err)
	}
	if err := ValidateTransition("blocked", "pending", false); err != nil {
		t.Fatal(err)
	}
}
