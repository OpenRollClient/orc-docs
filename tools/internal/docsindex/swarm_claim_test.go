package docsindex

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func testLease(run string, paths ...string) SwarmLease {
	return SwarmLease{Agent: "frontend-dev", Owner: "owner-42", RunID: run, ParentSession: "parent-42", Workers: map[string]string{"ses_1": "frontend-dev"}, Paths: paths}
}

func TestSwarmClaimPinnedUntilMatchingRelease(t *testing.T) {
	docs := mkDocs(t)
	task := mkTask(t, docs, "front/board", "in-progress", "view", "# view")
	s := testLease("run-a", "front/src")
	write(t, task, ".should.frontend-dev.review", "")
	if _, err := AcquireSwarm(docs, task, s, false); err != nil {
		t.Fatal(err)
	}
	if f, _ := os.ReadDir(task); len(f) != 2 {
		t.Fatalf("dry run changed card %v", f)
	}
	expected, err := AcquireSwarm(docs, task, s, true)
	if err != nil {
		t.Fatal(err)
	}
	if issues, err := ValidateCoord(docs, map[string]bool{"frontend-dev": true}); err != nil || len(issues) > 0 {
		t.Fatalf("guard %v: %v", issues, err)
	}
	if _, err = Claim(task, s.Agent); err == nil {
		t.Fatal("regular claim stole lease")
	}
	if _, err = Release(task, s.Agent); err == nil {
		t.Fatal("regular release removed lease")
	}
	if _, _, err = MoveTask(task, "done-in-review", false); err == nil {
		t.Fatal("move bypassed lease")
	}
	if next, err := Next(docs, "", s.Agent); err != nil || len(next) > 0 {
		t.Fatalf("leased work offered again %v %v", next, err)
	}
	future := time.Now().Add(2 * ClaimTTL)
	if got, err := ReapClaims(docs, future, true); err != nil || len(got) != 0 {
		t.Fatalf("reaped live swarm %v %v", got, err)
	}
	if _, err = ReleaseSwarm(docs, task, s.Agent, "wrong", true); err == nil {
		t.Fatal("unrelated run released reservation")
	}
	if _, err = ReleaseSwarm(docs, task, "other", s.RunID, true); err == nil {
		t.Fatal("unrelated agent released reservation")
	}
	if _, err = ReleaseSwarm(docs, task, s.Agent, s.RunID, false); err != nil {
		t.Fatal(err)
	}
	got, err := ListClaims(docs, future)
	if err != nil || len(got) != 1 || got[0].Swarm == nil || got[0].Swarm.Claim != expected.Claim || got[0].Swarm.Workers["ses_1"] != s.Agent {
		t.Fatalf("lost claim or metadata %v %v", got, err)
	}
	if _, err = ReleaseSwarm(docs, task, s.Agent, s.RunID, true); err != nil {
		t.Fatal(err)
	}
	if _, err = Claim(task, "other"); err != nil {
		t.Fatal(err)
	}
	if _, err = AcquireSwarm(docs, task, s, true); err == nil {
		t.Fatal("swarm stole regular claim")
	}
}

func TestSwarmConcurrentDirectoryAndFileClaims(t *testing.T) {
	docs := mkDocs(t)
	a := mkTask(t, docs, "core", "pending", "one", "# one")
	b := mkTask(t, docs, "core", "pending", "two", "# two")
	start := make(chan struct{})
	result := make(chan error, 2)
	for task, lease := range map[string]SwarmLease{a: testLease("first", "core/src"), b: testLease("second", "core/src/index.ts")} {
		go func() { <-start; _, err := AcquireSwarm(docs, task, lease, true); result <- err }()
	}
	close(start)
	x, y := <-result, <-result
	if (x == nil) == (y == nil) {
		t.Fatalf("expected one writer, got %v %v", x, y)
	}
	held, err := ListClaims(docs, time.Now())
	if err != nil || len(held) != 1 {
		t.Fatalf("%v %v", held, err)
	}
	free := a
	if held[0].Task == "one" {
		free = b
	}
	if _, err = AcquireSwarm(docs, free, testLease("third", "core/src/index.ts"), true); err == nil {
		t.Fatal("overlap accepted")
	}
	if _, err = AcquireSwarm(docs, free, testLease("fourth", "core/src2"), true); err != nil {
		t.Fatal(err)
	}
}

func TestSwarmClaimRejectsUnsafeInputsAndPartialState(t *testing.T) {
	docs := mkDocs(t)
	task := mkTask(t, docs, "core", "pending", "one", "# one")
	for _, scope := range []string{".", "../evil", "a/../evil", "/abs", "C:/temp", "a\\b", "foo/**", ""} {
		if _, err := AcquireSwarm(docs, task, testLease("a", scope), true); err == nil {
			t.Fatalf("accepted %q", scope)
		}
	}
	s := testLease("a", "core")
	for _, status := range []string{"draft", "done-in-review", "blocked", "done"} {
		denied := mkTask(t, docs, "core", status, "card-"+status, "# card")
		if _, err := AcquireSwarm(docs, denied, s, true); err == nil {
			t.Fatalf("claimed %s", status)
		}
	}
	write(t, task, ".needs.human.approval", "")
	if _, err := AcquireSwarm(docs, task, s, true); err == nil {
		t.Fatal("ignored human blocker")
	}
	if err := os.Remove(filepath.Join(task, ".needs.human.approval")); err != nil {
		t.Fatal(err)
	}
	write(t, task, SwarmFile, "invalid")
	if _, err := ListClaims(docs, time.Now()); err == nil {
		t.Fatal("ignored malformed reservation")
	}
	if _, err := Claim(task, s.Agent); err == nil {
		t.Fatal("overwrote malformed reservation")
	}
	other := mkTask(t, docs, "core", "pending", "two", "# two")
	if _, err := AcquireSwarm(docs, other, s, true); err == nil {
		t.Fatal("ignored unreadable scope")
	}
}

func TestSwarmClaimAndMoveSerialize(t *testing.T) {
	docs := mkDocs(t)
	dir := mkTask(t, docs, "core", "pending", "one", "# one")
	start := make(chan struct{})
	acquired, moved := make(chan error, 1), make(chan error, 1)
	go func() { <-start; _, err := AcquireSwarm(docs, dir, testLease("move", "core"), true); acquired <- err }()
	go func() { <-start; _, _, err := MoveTask(dir, "in-progress", false); moved <- err }()
	close(start)
	a, b := <-acquired, <-moved
	if (a == nil) == (b == nil) {
		t.Fatalf("expected exactly one winner: %v, %v", a, b)
	}
	if b == nil {
		if _, err := Claim(filepath.Join(docs, "core", ".todo", "in-progress", "one"), "regular"); err != nil {
			t.Fatalf("move leaked lock: %v", err)
		}
	}
}
