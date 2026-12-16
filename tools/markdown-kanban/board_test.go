package kanban

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeBoardFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBuildBoard(t *testing.T) {
	root := t.TempDir()
	docs := filepath.Join(root, "docs")

	writeBoardFile(t, filepath.Join(docs, "core", "board", "feature.md"), "# Board epic\n")
	writeBoardFile(t, filepath.Join(docs, "core", "board", "plan.md"),
		"---\nstatus: living\nupdated: 2026-10-01\n---\n\n# Board roadmap\n\n## Phase 1 — core\n\n- [x] one\n- [ ] two\n\n## Phase 2 — polish\n\n- [ ] three\n")

	taskA := filepath.Join(docs, "core", "board", ".todo", "in-progress", "card-a")
	writeBoardFile(t, filepath.Join(taskA, "task.md"),
		"# Card A\n\n**Descends from:** feature.md\n\n## Acceptance Criteria\n\n- [x] first\n- [ ] second\n- [ ] third\n")
	writeBoardFile(t, filepath.Join(taskA, ".goals.1.3"), "")
	writeBoardFile(t, filepath.Join(taskA, ".needs.human.approve"), "")
	writeBoardFile(t, filepath.Join(taskA, ".claim.agent-x.1700000000000"), "")

	writeBoardFile(t, filepath.Join(docs, "core", "board", ".todo", "done", "card-b", "task.md"), "# Card B\n\n- [x] shipped\n")
	writeBoardFile(t, filepath.Join(docs, "core", "board", ".todo", "bogus", "card-x", "task.md"), "# Ignored\n")

	writeBoardFile(t, filepath.Join(docs, "front", "design_system", "feature.md"), "# Design system\n")
	writeBoardFile(t, filepath.Join(docs, "front", "design_system", "human-report.md"), "# Needs a decision\n\nThe town budget needs approval.\n")
	writeBoardFile(t, filepath.Join(docs, "front", "design_system", ".todo", "draft", "card-c", "task.md"), "# Card C\n")
	writeBoardFile(t, filepath.Join(docs, "project", "mvp", "plan.md"), "# MVP\n\n## Stage 1\n\n- [ ] work\n")

	snapshot, err := Scan(Options{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	if snapshot.Counts.Tasks != 3 {
		t.Fatalf("tasks=%d", snapshot.Counts.Tasks)
	}
	if snapshot.Counts.Epics != 2 || snapshot.Counts.Roadmaps != 2 || snapshot.Counts.HumanReports != 1 {
		t.Fatalf("counts=%+v", snapshot.Counts)
	}
	if snapshot.Counts.ByStatus["in-progress"] != 1 || snapshot.Counts.ByStatus["bogus"] != 0 {
		t.Fatalf("byStatus=%+v", snapshot.Counts.ByStatus)
	}

	var cardA, cardC *BoardTask
	for index := range snapshot.Tasks {
		switch snapshot.Tasks[index].Slug {
		case "card-a":
			cardA = &snapshot.Tasks[index]
		case "card-c":
			cardC = &snapshot.Tasks[index]
		}
	}
	if cardA == nil || cardC == nil {
		t.Fatalf("missing cards: %+v", snapshot.Tasks)
	}
	if cardA.Status != "in-progress" || cardA.EpicPath != "core/board" || cardA.EpicTitle != "Board epic" || cardA.Area != "core" {
		t.Fatalf("card-a=%+v", cardA)
	}
	if cardA.Goals != (BoardGoals{Done: 1, Total: 3}) {
		t.Fatalf("goals=%+v", cardA.Goals)
	}
	if cardA.Claim != "agent-x" {
		t.Fatalf("claim=%q", cardA.Claim)
	}
	foundNeed := false
	for _, need := range cardA.Needs {
		if need == "needs.human.approve" {
			foundNeed = true
		}
	}
	if !foundNeed {
		t.Fatalf("needs=%v", cardA.Needs)
	}
	if cardA.NeedsHuman {
		t.Fatal("card-a inherited a human report it does not have")
	}
	if !cardC.NeedsHuman {
		t.Fatal("card-c did not inherit its epic's human report")
	}

	var boardRoadmap *BoardRoadmap
	for index := range snapshot.Roadmaps {
		if snapshot.Roadmaps[index].Path == "core/board" {
			boardRoadmap = &snapshot.Roadmaps[index]
		}
	}
	if boardRoadmap == nil {
		t.Fatalf("roadmaps=%+v", snapshot.Roadmaps)
	}
	if boardRoadmap.Title != "Board roadmap" || boardRoadmap.Status != "living" || boardRoadmap.Updated != "2026-10-01" {
		t.Fatalf("roadmap=%+v", boardRoadmap)
	}
	if len(boardRoadmap.Phases) != 2 || boardRoadmap.Progress != (BoardGoals{Done: 1, Total: 3}) {
		t.Fatalf("phases=%+v progress=%+v", boardRoadmap.Phases, boardRoadmap.Progress)
	}

	board := snapshot.Epics[0]
	if board.Path != "core/board" || board.Tasks != 2 || board.Open != 1 || board.Done != 1 {
		t.Fatalf("epic=%+v", board)
	}

	for index := range snapshot.Epics {
		epic := snapshot.Epics[index]
		if epic.Path != "front/design_system" {
			continue
		}
		if !epic.NeedsHuman {
			t.Fatal("design system should need a human")
		}
		if !strings.Contains(epic.HumanReport, "town budget needs approval") {
			t.Fatalf("human report preview=%q", epic.HumanReport)
		}
	}
}
