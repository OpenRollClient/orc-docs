package docsindex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDocsPathsWinOverWorktreeAndCodeNames(t *testing.T) {
	root := t.TempDir()
	docs := filepath.Join(root, "docs")
	for _, p := range []string{"docs/feature/campaigns/ui", "feature/campaigns/ui/_base", "docs/core", "core", "docs/business/strategy", "docs/marketing/trailer"} {
		if e := os.MkdirAll(filepath.Join(root, p), 0755); e != nil {
			t.Fatal(e)
		}
	}
	for input, want := range map[string]string{"feature/campaigns/ui": "docs/feature/campaigns/ui", "docs/feature/campaigns/ui": "docs/feature/campaigns/ui", "docs/core": "docs/core", "docs/business/strategy": "docs/business/strategy", "docs/marketing/trailer": "docs/marketing/trailer", "docs": "docs"} {
		got, e := ResolvePath(root, docs, input)
		if e != nil || got != filepath.Join(root, want) {
			t.Fatalf("%s: %s %v", input, got, e)
		}
	}
	outside := filepath.Join(root, "feature/campaigns/ui/_base")
	for _, p := range []string{"./docs/core", "./core", "../docs/core", "docs/../core", "."} {
		if _, e := ResolvePath(root, docs, p); e == nil {
			t.Fatal("accepted dot-relative docs address", p)
		}
	}
	if _, e := ResolvePath(root, docs, outside); e == nil {
		t.Fatal("accepted physical worktree as docs scope")
	}
	if e := os.Symlink(outside, filepath.Join(docs, "escaped")); e != nil {
		t.Fatal(e)
	}
	if _, e := ResolvePath(root, docs, "docs/escaped"); e == nil {
		t.Fatal("accepted link outside docs")
	}
}
func TestExplicitRelativeRootKeepsDocsRelativeIdentity(t *testing.T) {
	root := t.TempDir()
	if e := os.MkdirAll(filepath.Join(root, "docs/feature/campaigns/ui"), 0755); e != nil {
		t.Fatal(e)
	}
	t.Chdir(root)
	orc, docs, e := DetectRoots(".")
	if e != nil {
		t.Fatal(e)
	}
	abs, e := ResolvePath(orc, docs, "docs/feature/campaigns/ui")
	if e != nil {
		t.Fatal(e)
	}
	if got := relDocs(docs, abs); got != "feature/campaigns/ui" {
		t.Fatal(got)
	}
}

func TestNestedUISlugWorkflowPreservesCompanions(t *testing.T) {
	docs := t.TempDir()
	epic := filepath.Join(docs, "feature/campaigns/ui")
	card := mkTask(t, docs, "feature/campaigns/ui", "draft", "invite", "# Invite\n## Acceptance Criteria\n- [x] Existing proof\n- [ ] Remaining proof\n")
	write(t, card, "plan.md", "keep progress")
	write(t, card, ".should.frontend-dev.continue", "")
	dependency := mkTask(t, docs, "feature/campaigns/ui", "done", "wire", "# Wire")
	_ = dependency
	mkTask(t, docs, "feature/navigation/ui", "draft", "wire", "# Separate identity")
	write(t, card, ".requires.wire", "")
	if resolveSlug(docs, "wire") {
		t.Fatal("ambiguous global leaf accepted")
	}
	if !resolveRequirement(docs, card, "wire") {
		t.Fatal("local epic dependency not resolved")
	}
	if _, e := Claim(card, "frontend-dev"); e != nil {
		t.Fatal(e)
	}
	if _, e := AppendChat(docs, card, "frontend-dev", "note", "proof", "recorded proof"); e != nil {
		t.Fatal(e)
	}
	if _, done, total, e := WriteGoals(card); e != nil || done != 1 || total != 2 {
		t.Fatal(done, total, e)
	}
	from, to, e := MoveTask(card, "in-progress", true)
	if e != nil || !isDir(from) || isDir(to) {
		t.Fatal("dry-run mutated task", e)
	}
	_, to, e = MoveTask(card, "in-progress", false)
	if e != nil {
		t.Fatal(e)
	}
	for _, file := range []string{"task.md", "plan.md", ".should.frontend-dev.continue", ".requires.wire", GoalsFilename(1, 2)} {
		if !fileExists(filepath.Join(to, file)) {
			t.Fatal("lost companion", file)
		}
	}
	if len(ListChat(to)) != 1 {
		t.Fatal("lost chat")
	}
	claims, e := ListClaims(docs, time.Now())
	if e != nil || len(claims) != 1 || claims[0].Status != "in-progress" {
		t.Fatal(claims, e)
	}
	items, e := Next(docs, epic, "frontend-dev")
	if e != nil || len(items) != 1 || items[0].Rel != "feature/campaigns/ui/.todo/in-progress/invite" {
		t.Fatal(items, e)
	}
	got, status, slug, e := FindTaskDir(docs, epic, "invite")
	if e != nil || got != to || status != "in-progress" || slug != "invite" {
		t.Fatal(got, status, slug, e)
	}
	if ok, e := Release(to, "frontend-dev"); e != nil || !ok {
		t.Fatal(ok, e)
	}
	mkTask(t, docs, "feature/campaigns/ui", "draft", "invite", "# Duplicate")
	if _, _, _, e := FindTaskDir(docs, epic, "invite"); e == nil || !strings.Contains(e.Error(), "ambiguous") {
		t.Fatal("silently selected duplicate task", e)
	}
	issues, e := GuardStructure(docs)
	if e != nil {
		t.Fatal(e)
	}
	found := false
	for _, issue := range issues {
		if issue.Code == "duplicate_task_slug" {
			found = true
		}
	}
	if !found {
		t.Fatal("guard missed duplicate identity")
	}
}
func TestRecursiveDiscoveryDoesNotHideDeepSlugs(t *testing.T) {
	docs := t.TempDir()
	epic := "feature/board/a/b/c/d/e/f/g/h/ui"
	mkTask(t, docs, epic, "draft", "deep", "# Deep")
	items, e := ListTasksRecursive(docs, docs, nil, true, 0)
	if e != nil || len(items) != 1 {
		t.Fatal(items, e)
	}
	limited, e := ListTasksRecursive(docs, docs, nil, true, 3)
	if e != nil || len(limited) != 0 {
		t.Fatal(limited, e)
	}
}
func TestAssetsFeatureIsNotConfusedWithAnAttachmentFolder(t *testing.T) {
	docs := t.TempDir()
	mkTask(t, docs, "feature/assets", "draft", "asset-policy", "# Policy")
	if e := os.MkdirAll(filepath.Join(docs, "feature/board/assets"), 0755); e != nil {
		t.Fatal(e)
	}
	write(t, filepath.Join(docs, "feature/board/assets"), "README.md", "attachment notes")
	items, e := ListTasksRecursive(docs, docs, nil, true, 0)
	if e != nil || len(items) != 1 || items[0].Slug != "asset-policy" {
		t.Fatal(items, e)
	}
}

func TestReportGroupsFollowFoldersWithoutRegistry(t *testing.T) {
	for path, want := range map[string]string{"feature/campaigns/ui/.todo/draft/invite": "campaigns", "feature/navigation/ui/.todo/done/route": "navigation", "feature/brand-new/child/.todo/draft/first": "brand-new", "feature/core/input/.todo/draft/key": "core", "business/strategy/.todo/draft/offer": "business", "marketing/trailer/.todo/draft/cut": "marketing"} {
		epic, domain := GetDomainForRelDocs(path)
		if domain != want || strings.Contains(epic, ".todo") {
			t.Fatal(path, epic, domain)
		}
	}
}
