package release

import "testing"

func TestReleaseBranchAndTag(t *testing.T) {
	if got := GitTag("1.2.3", "20260808", "b"); got != "v1.2.3-20260808b" {
		t.Fatal(got)
	}
	if got := ReleaseBranch("1.2.3", "20260808", "b"); got != "releases/1.2.3-20260808b" {
		t.Fatal(got)
	}
	if got := ReleaseBranch("0.2.0", "20260807", ""); got != "releases/0.2.0-20260807" {
		t.Fatal(got)
	}
	p := WorktreePathForReleaseBranch("/repo", "releases/0.2.0-20260807")
	if p != "/repo/.worktrees/releases/0.2.0-20260807" {
		t.Fatal(p)
	}
	train := WorktreePathForReleaseBranch("/repo", "releases/staging")
	if train != "/repo/.worktrees/releases/staging" {
		t.Fatal(train)
	}
	live := WorktreePathForReleaseBranch("/repo", "releases/release")
	if live != "/repo/.worktrees/releases/release" {
		t.Fatal(live)
	}
}
