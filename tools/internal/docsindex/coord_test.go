package docsindex

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func mkDocs(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	docs := filepath.Join(root, "docs")
	if err := os.MkdirAll(docs, 0o755); err != nil {
		t.Fatal(err)
	}
	return docs
}

func mkTask(t *testing.T, docs, epic, status, slug, taskMD string) string {
	t.Helper()
	dir := filepath.Join(docs, epic, ".todo", status, slug)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if taskMD != "" {
		if err := os.WriteFile(filepath.Join(dir, "task.md"), []byte(taskMD), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func write(t *testing.T, dir, name, body string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func codes(issues []GuardIssue) map[string]int {
	m := map[string]int{}
	for _, i := range issues {
		m[i.Code]++
	}
	return m
}

func TestParseCoordName(t *testing.T) {
	cases := []struct {
		name string
		kind string
		n    int
		ok   bool
	}{
		{".claim.orca.1758", CoordClaim, 2, true},
		{".should.orca.validate", CoordShould, 2, true},
		{".needs.human.art-direction", CoordNeeds, 2, true},
		{".goals.01.02", CoordGoals, 2, true},
		{".requires.other-epic", CoordRequires, 1, true},
		{".chat", "", 0, false},
		{"task.md", "", 0, false},
		{".random.thing", "", 0, false},
	}
	for _, c := range cases {
		kind, slots, ok := parseCoordName(c.name)
		if ok != c.ok || kind != c.kind || len(slots) != c.n {
			t.Errorf("%s: got kind=%q slots=%v ok=%v; want kind=%q slots=%d ok=%v",
				c.name, kind, slots, ok, c.kind, c.n, c.ok)
		}
	}
}

func TestCountGoals(t *testing.T) {
	dir := t.TempDir()
	write(t, dir, "task.md", "# T\n\n## Acceptance Criteria\n- [x] one\n- [ ] two\n- [x] three\n")
	done, total, ok := CountGoals(dir)
	if !ok || done != 2 || total != 3 {
		t.Fatalf("got %d/%d ok=%v; want 2/3 ok=true", done, total, ok)
	}
	if GoalsFilename(2, 3) != ".goals.02.03" {
		t.Fatalf("filename: %s", GoalsFilename(2, 3))
	}
}

func TestValidateCoordRejectsStatusMirror(t *testing.T) {
	docs := mkDocs(t)
	dir := mkTask(t, docs, "core/x", "in-progress", "a-task", "# T\n")
	write(t, dir, ".blocked.someone", "no")
	issues, err := ValidateCoord(docs, nil)
	if err != nil {
		t.Fatal(err)
	}
	if codes(issues)["coord_status_mirror"] == 0 {
		t.Fatalf("expected coord_status_mirror, got %+v", issues)
	}
}

func TestValidateCoordRejectsLegacySignal(t *testing.T) {
	docs := mkDocs(t)
	dir := mkTask(t, docs, "core/x", "draft", "a-task", "# T\n")
	write(t, dir, ".skill_lore__done", "")
	issues, _ := ValidateCoord(docs, nil)
	if codes(issues)["coord_legacy_signal"] == 0 {
		t.Fatalf("expected coord_legacy_signal, got %+v", issues)
	}
}

func TestValidateCoordGoalsStale(t *testing.T) {
	docs := mkDocs(t)
	task := "# T\n\n## Acceptance Criteria\n- [x] one\n- [ ] two\n"
	dir := mkTask(t, docs, "core/x", "in-progress", "a-task", task)
	write(t, dir, ".goals.02.02", "")
	issues, _ := ValidateCoord(docs, nil)
	if codes(issues)["coord_goals_stale"] == 0 {
		t.Fatalf("expected coord_goals_stale, got %+v", issues)
	}
	// The correct filename passes.
	_ = os.Remove(filepath.Join(dir, ".goals.02.02"))
	write(t, dir, ".goals.01.02", "")
	issues, _ = ValidateCoord(docs, nil)
	if codes(issues)["coord_goals_stale"] != 0 {
		t.Fatalf("expected no stale goal, got %+v", issues)
	}
}

func TestValidateCoordRequiresUnresolvedIsReported(t *testing.T) {
	docs := mkDocs(t)
	dir := mkTask(t, docs, "core/x", "in-progress", "a-task", "# T\n")
	write(t, dir, ".requires.ghost-epic", "")
	issues, _ := ValidateCoord(docs, nil)
	// An unresolved requires is now reported deterministically.
	if codes(issues)["coord_bad_requires"] != 0 {
		t.Fatalf("requires shape should be valid, got %+v", issues)
	}
	if codes(issues)["coord_requires_unresolved"] == 0 {
		t.Fatalf("expected coord_requires_unresolved, got %+v", issues)
	}
	if resolveSlug(docs, "ghost-epic") {
		t.Fatal("ghost-epic must not resolve")
	}
}

func TestValidateCoordDraftMarkerRejected(t *testing.T) {
	docs := mkDocs(t)
	dir := mkTask(t, docs, "core/x", "draft", "a-task", "# T\n")

	// A draft that needs the human names the need, no dispatch markers.
	write(t, dir, ".needs.human.choose-body", "")
	issues, _ := ValidateCoord(docs, nil)
	if codes(issues)["coord_draft_marker"] != 0 {
		t.Fatalf("needs.human must stay legal on a draft, got %+v", issues)
	}

	// A claim or assignment before approval is an error.
	write(t, dir, ".should.general-purpose.continue", "")
	issues, _ = ValidateCoord(docs, nil)
	if codes(issues)["coord_draft_marker"] == 0 {
		t.Fatalf("expected coord_draft_marker, got %+v", issues)
	}
	_ = os.Remove(filepath.Join(dir, ".should.general-purpose.continue"))
	write(t, dir, ".claim.general-purpose.1700000000000", "general-purpose\n")
	issues, _ = ValidateCoord(docs, nil)
	if codes(issues)["coord_draft_marker"] == 0 {
		t.Fatalf("expected coord_draft_marker for a claim, got %+v", issues)
	}
}

func TestValidateCoordTerminalMarker(t *testing.T) {
	docs := mkDocs(t)
	dir := mkTask(t, docs, "core/x", "done", "a-task", "# T\n")
	write(t, dir, ".should.orc-board-perf-reviewer.validate", "")
	issues, _ := ValidateCoord(docs, nil)
	if codes(issues)["coord_terminal_marker"] == 0 {
		t.Fatalf("expected coord_terminal_marker, got %+v", issues)
	}
}

func TestValidateCoordBlockedNeedsBlocker(t *testing.T) {
	docs := mkDocs(t)
	dir := mkTask(t, docs, "core/x", "blocked", "a-task", "# T\n")

	// Legacy blocked card with no coordination: migration-safe, no issue.
	issues, _ := ValidateCoord(docs, nil)
	if codes(issues)["coord_blocked_no_needs"] != 0 {
		t.Fatalf("legacy blocked card must not be flagged, got %+v", issues)
	}

	// Participating blocked card without a .needs -> error.
	write(t, dir, ".should.orc-board-perf-reviewer.continue", "")
	issues, _ = ValidateCoord(docs, nil)
	if codes(issues)["coord_blocked_no_needs"] == 0 {
		t.Fatalf("expected coord_blocked_no_needs, got %+v", issues)
	}

	// Naming the blocker clears it.
	write(t, dir, ".needs.human.art-direction", "")
	issues, _ = ValidateCoord(docs, nil)
	if codes(issues)["coord_blocked_no_needs"] != 0 {
		t.Fatalf("naming the blocker must clear the finding, got %+v", issues)
	}
}

func TestValidateCoordUnfinishedProgress(t *testing.T) {
	docs := mkDocs(t)
	task := "# T\n\n## Acceptance Criteria\n- [x] one\n- [ ] two\n"

	// A finished card must not report unfinished criteria.
	doneDir := mkTask(t, docs, "core/x", "done", "a-task", task)
	write(t, doneDir, ".goals.01.02", "")
	issues, _ := ValidateCoord(docs, nil)
	if codes(issues)["coord_terminal_unfinished"] == 0 {
		t.Fatalf("expected coord_terminal_unfinished, got %+v", issues)
	}

	// A done-in-review card with unfinished criteria is suspicious.
	revDir := mkTask(t, docs, "core/x", "done-in-review", "b-task", task)
	write(t, revDir, ".goals.01.02", "")
	issues, _ = ValidateCoord(docs, nil)
	if codes(issues)["coord_review_unfinished"] == 0 {
		t.Fatalf("expected coord_review_unfinished, got %+v", issues)
	}

	// All criteria met -> no coherence finding.
	write(t, revDir, ".goals.02.02", "")
	_ = os.Remove(filepath.Join(revDir, ".goals.01.02"))
	issues, _ = ValidateCoord(docs, nil)
	if codes(issues)["coord_review_unfinished"] != 0 {
		t.Fatalf("complete progress must clear the finding, got %+v", issues)
	}
}

func TestValidateCoordBadAgent(t *testing.T) {
	docs := mkDocs(t)
	dir := mkTask(t, docs, "core/x", "in-progress", "a-task", "# T\n")
	write(t, dir, ".should.not-an-agent.validate", "")
	agents := map[string]bool{"orc-board-perf-reviewer": true}
	issues, _ := ValidateCoord(docs, agents)
	if codes(issues)["coord_bad_should"] == 0 {
		t.Fatalf("expected coord_bad_should, got %+v", issues)
	}
}

func TestNextSelectsShouldAndSkipsClaimed(t *testing.T) {
	docs := mkDocs(t)
	task := "# Board props\n\n## Acceptance Criteria\n- [ ] one\n"
	dir := mkTask(t, docs, "core/board", "in-progress", "board-props", task)
	write(t, dir, ".should.orc-board-perf-reviewer.validate", "")

	items, err := Next(docs, "", "orc-board-perf-reviewer")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].Task != "board-props" || items[0].Title != "Board props" {
		t.Fatalf("expected one item for board-props, got %+v", items)
	}

	// Claimed by someone else -> invisible.
	live := ".claim.other-agent." + strconv.FormatInt(time.Now().UnixMilli(), 10)
	write(t, dir, live, "")
	items, _ = Next(docs, "", "orc-board-perf-reviewer")
	if len(items) != 0 {
		t.Fatalf("claimed task must be skipped, got %+v", items)
	}

	// Unresolved dependency -> invisible.
	_ = os.Remove(filepath.Join(dir, live))
	write(t, dir, ".requires.ghost-epic", "")
	items, _ = Next(docs, "", "orc-board-perf-reviewer")
	if len(items) != 0 {
		t.Fatalf("task with unresolved requires must be skipped, got %+v", items)
	}
}

func TestNextIgnoresOtherAgentsShould(t *testing.T) {
	docs := mkDocs(t)
	dir := mkTask(t, docs, "core/board", "in-progress", "board-props", "# T\n")
	write(t, dir, ".should.someone-else.validate", "")
	items, _ := Next(docs, "", "orc-board-perf-reviewer")
	if len(items) != 0 {
		t.Fatalf("another agent's should must not surface, got %+v", items)
	}
}

func TestStaleClaimDoesNotBlock(t *testing.T) {
	docs := mkDocs(t)
	dir := mkTask(t, docs, "core/board", "in-progress", "board-props", "# T\n")
	write(t, dir, ".should.orc-board-perf-reviewer.validate", "")

	// A live claim by another agent blocks.
	live := ".claim.other-agent." + strconv.FormatInt(time.Now().UnixMilli(), 10)
	write(t, dir, live, "")
	items, _ := Next(docs, "", "orc-board-perf-reviewer")
	if len(items) != 0 {
		t.Fatalf("live claim must block, got %+v", items)
	}

	// A stale claim (epoch 1ms) does not block, and is surfaced.
	_ = os.Remove(filepath.Join(dir, live))
	write(t, dir, ".claim.other-agent.1", "")
	items, _ = Next(docs, "", "orc-board-perf-reviewer")
	if len(items) != 1 || items[0].StaleClaim != "other-agent" {
		t.Fatalf("stale claim should not block and should be reported, got %+v", items)
	}

	issues, _ := ValidateCoord(docs, nil)
	if codes(issues)["coord_claim_stale"] == 0 {
		t.Fatalf("expected coord_claim_stale warning, got %+v", issues)
	}
}

func TestClaimReplacesAndReleaseRemoves(t *testing.T) {
	docs := mkDocs(t)
	dir := mkTask(t, docs, "core/board", "in-progress", "board-props", "# T\n")
	write(t, dir, ".claim.old-agent.1758000000000", "")

	name, err := Claim(dir, "orc-board-perf-reviewer")
	if err != nil {
		t.Fatal(err)
	}
	if name != filepath.Base(name) {
		t.Fatalf("claim name %q", name)
	}
	files, _ := os.ReadDir(dir)
	claims := 0
	for _, f := range files {
		if kind, _, ok := parseCoordName(f.Name()); ok && kind == CoordClaim {
			claims++
		}
	}
	if claims != 1 {
		t.Fatalf("expected exactly one claim, got %d", claims)
	}
	removed, err := Release(dir, "orc-board-perf-reviewer")
	if err != nil || !removed {
		t.Fatalf("release: %v removed=%v", err, removed)
	}
	if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
		t.Fatal("claim file should be gone")
	}
}

func TestAppendChatAndList(t *testing.T) {
	docs := mkDocs(t)
	dir := mkTask(t, docs, "core/board", "in-progress", "board-props", "# T\n")
	rel, err := AppendChat(docs, dir, "orc-board-perf-reviewer", "blocker", "shadow-casters", "blocked on p8 pool")
	if err != nil {
		t.Fatal(err)
	}
	msgs := ListChat(dir)
	if len(msgs) != 1 || msgs[0].Agent != "orc-board-perf-reviewer" || msgs[0].Type != "blocker" {
		t.Fatalf("chat list: %+v (%s)", msgs, rel)
	}
	issues, _ := ValidateCoord(docs, map[string]bool{"orc-board-perf-reviewer": true})
	if codes(issues)["coord_bad_chat"] != 0 {
		t.Fatalf("valid chat must pass, got %+v", issues)
	}
}

func TestListAndReapClaims(t *testing.T) {
	docs := mkDocs(t)
	dir := mkTask(t, docs, "core/x", "in-progress", "a-task", "# T\n")
	write(t, dir, ".claim.live-agent."+strconv.FormatInt(time.Now().UnixMilli(), 10), "")
	write(t, dir, ".claim.dead-agent.1", "")

	now := time.Now()
	claims, err := ListClaims(docs, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(claims) != 2 {
		t.Fatalf("want 2 claims, got %+v", claims)
	}
	stale := 0
	for _, c := range claims {
		if c.Stale {
			stale++
		}
	}
	if stale != 1 {
		t.Fatalf("want exactly 1 stale, got %+v", claims)
	}

	// Dry-run reports but does not delete.
	reaped, _ := ReapClaims(docs, now, false)
	if len(reaped) != 1 {
		t.Fatalf("dry-run should report 1 stale, got %+v", reaped)
	}
	if _, err := os.Stat(filepath.Join(dir, ".claim.dead-agent.1")); err != nil {
		t.Fatal("dry-run must not delete")
	}

	// --write deletes the stale claim only.
	reaped, _ = ReapClaims(docs, now, true)
	if len(reaped) != 1 {
		t.Fatalf("want 1 reaped, got %+v", reaped)
	}
	if _, err := os.Stat(filepath.Join(dir, ".claim.dead-agent.1")); !os.IsNotExist(err) {
		t.Fatal("stale claim should be gone")
	}
	files, _ := os.ReadDir(dir)
	live := 0
	for _, f := range files {
		if kind, _, ok := parseCoordName(f.Name()); ok && kind == CoordClaim {
			live++
		}
	}
	if live != 1 {
		t.Fatalf("live claim must survive, got %d", live)
	}
}

func TestNextAllIncludesAssignments(t *testing.T) {
	docs := mkDocs(t)
	dir := mkTask(t, docs, "core/board", "in-progress", "board-props", "# T\n")
	write(t, dir, ".should.orc-board-perf-reviewer.validate", "")
	write(t, dir, ".should.other-agent.review", "")
	write(t, dir, ".needs.human.art-direction", "")

	all, err := NextAll(docs, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 {
		t.Fatalf("want 1 item, got %+v", all)
	}
	if len(all[0].Should) != 2 {
		t.Fatalf("want 2 assigned agents, got %+v", all[0].Should)
	}

	items, _ := Next(docs, "", "orc-board-perf-reviewer")
	if len(items) != 1 || len(items[0].Verbs) != 1 || items[0].Verbs[0] != "validate" {
		t.Fatalf("agent verbs wrong: %+v", items)
	}
}

func TestNextAllExcludesUnassignedCard(t *testing.T) {
	docs := mkDocs(t)
	dir := mkTask(t, docs, "core/board", "in-progress", "plain", "# T\n")
	write(t, dir, ".goals.00.02", "") // participating, but assigned to nobody
	all, err := NextAll(docs, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 0 {
		t.Fatalf("unassigned card must not surface, got %+v", all)
	}
}

func TestNextAllExcludesTerminalCards(t *testing.T) {
	docs := mkDocs(t)
	dir := mkTask(t, docs, "core/board", "done", "shipped", "# T\n")
	write(t, dir, ".should.orc-board-perf-reviewer.validate", "")
	all, err := NextAll(docs, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 0 {
		t.Fatalf("terminal cards are not actionable, got %+v", all)
	}
}
