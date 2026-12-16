package docsindex

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDocsStayInSelectedWorktree(t *testing.T) {
	master := t.TempDir()
	worktree := filepath.Join(master, "feature/menu/_base")
	for _, root := range []string{master, worktree} {
		referenceFixture(t, filepath.Join(root, "docs"), "feature/menu", "draft", "shared")
		if err := os.WriteFile(filepath.Join(root, ".git"), []byte("gitdir: fixture"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	// Only the main checkout has this companion. A feature must not borrow it.
	if err := os.WriteFile(filepath.Join(master, "docs/feature/menu/.todo/draft/shared/proof.md"), []byte("master proof"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(worktree, "docs/feature/menu"))
	root, docs, err := DetectRoots("")
	if err != nil || root != worktree {
		t.Fatalf("root=%q err=%v", root, err)
	}
	for _, ref := range []string{"feature/menu", "docs/feature/menu"} {
		path, err := ResolvePath(root, docs, ref)
		if err != nil || path != filepath.Join(worktree, "docs/feature/menu") {
			t.Fatalf("%q: %q %v", ref, path, err)
		}
	}
	x, err := BuildTaskReferenceIndex(docs)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = x.Resolve("feature/menu/feature.md", "<task>/shared/proof.md"); err == nil {
		t.Fatal("borrowed a master-only companion")
	}
	for _, source := range []string{"feature/menu/feature.md", "docs/feature/menu/feature.md"} {
		path, err := x.Resolve(source, "<task>/shared/plan.md")
		if err != nil || path != filepath.Join(worktree, "docs/feature/menu/.todo/draft/shared/plan.md") {
			t.Fatal(path, err)
		}
	}
	if _, err := ResolvePath(root, docs, filepath.Join(master, "docs/feature/menu")); err == nil {
		t.Fatal("accepted another checkout's docs")
	}
	// Sparse checkout with no docs: root detection stops at its own Git boundary.
	sparse := filepath.Join(master, "feature/other/_base")
	if err := os.MkdirAll(filepath.Join(sparse, "subdir"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(sparse, ".git"), []byte("gitdir: fixture"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(sparse, "subdir"))
	if _, _, err := DetectRoots(""); err == nil {
		t.Fatal("climbed into master's docs from a sparse worktree")
	}
}

func TestReferenceCheckerUsesDocsNamespace(t *testing.T) {
	root := t.TempDir()
	docs := filepath.Join(root, "docs")
	referenceFixture(t, docs, "feature/menu", "done", "shared")
	source := filepath.Join(docs, "feature/menu/plan.md")
	body := "[menu](feature/menu/feature.md)\n[also](docs/feature/menu/feature.md)\n[missing](feature/menu/missing.md)\n"
	if err := os.WriteFile(source, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	// A same-named file beside the source must not rescue a missing docs-root address.
	shadow := filepath.Join(filepath.Dir(source), "feature/menu")
	if err := os.MkdirAll(shadow, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(shadow, "missing.md"), []byte("shadow"), 0o644); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(docs, "core/menu")
	if err := os.MkdirAll(other, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(other, "missing.md"), []byte("another candidate"), 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := CheckReferences(root)
	if err != nil || len(report.Broken) != 1 || report.Broken[0].Reference != "feature/menu/missing.md" {
		t.Fatalf("%+v %v", report, err)
	}
}
