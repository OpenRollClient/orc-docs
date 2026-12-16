package docsindex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func referenceFixture(t *testing.T, docs, epic, status, slug string) string {
	t.Helper()
	base := filepath.Join(docs, filepath.FromSlash(epic))
	task := filepath.Join(base, ".todo", status, slug)
	if err := os.MkdirAll(task, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{filepath.Join(base, "feature.md"), filepath.Join(task, "task.md"), filepath.Join(task, "plan.md")} {
		if err := os.WriteFile(file, []byte("# Fixture\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return task
}

func TestTaskReferenceSurvivesStatusMove(t *testing.T) {
	root := t.TempDir()
	docs := filepath.Join(root, "docs")
	old := referenceFixture(t, docs, "feature/menu", "done-in-review", "fixture-schema")
	source := filepath.Join(docs, "feature/menu/feature.md")
	index, err := BuildTaskReferenceIndex(docs)
	if err != nil {
		t.Fatal(err)
	}
	ref, changed, err := index.Rewrite(source, "./docs/feature/menu/.todo/draft/fixture-schema/plan.md#proof")
	if err != nil || !changed || ref != "<task>/fixture-schema/plan.md#proof" {
		t.Fatalf("%q %v %v", ref, changed, err)
	}
	if err := os.WriteFile(source, []byte("[proof](%3Ctask%3E/fixture-schema/plan.md#proof)\n`<task>/fixture-schema/plan.md`\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, status := range []string{"done-in-review", "done"} {
		if status == "done" {
			next := filepath.Join(docs, "feature/menu/.todo/done/fixture-schema")
			if err := os.MkdirAll(filepath.Dir(next), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.Rename(old, next); err != nil {
				t.Fatal(err)
			}
		}
		index, err = BuildTaskReferenceIndex(docs)
		if err != nil {
			t.Fatal(err)
		}
		got, err := index.Resolve(source, ref)
		want := filepath.Join(docs, "feature/menu/.todo", status, "fixture-schema/plan.md")
		if err != nil || got != want {
			t.Fatalf("got %q %v, want %q", got, err, want)
		}
		report, err := CheckReferences(root)
		if err != nil || len(report.Broken) != 0 {
			t.Fatalf("report=%+v err=%v", report, err)
		}
		issues, err := GuardDocsAddresses(docs)
		if err != nil || len(issues) != 0 {
			t.Fatalf("issues=%+v err=%v", issues, err)
		}
	}
}

func TestTaskReferenceAmbiguityAndContainment(t *testing.T) {
	root := t.TempDir()
	docs := filepath.Join(root, "docs")
	first := referenceFixture(t, docs, "feature/one", "draft", "shared")
	referenceFixture(t, docs, "feature/two", "done", "shared")
	index, err := BuildTaskReferenceIndex(docs)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := index.Resolve("AGENTS.md", "<task>/shared/plan.md"); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatalf("expected ambiguity: %v", err)
	}
	for _, ref := range []string{"<task>/shared/plan.md", "%3Ctask%3E/shared/plan.md", "<task>/feature/one/shared/plan.md"} {
		got, err := index.Resolve(filepath.Join(first, "task.md"), ref)
		if err != nil || got != filepath.Join(first, "plan.md") {
			t.Fatalf("%q: %q %v", ref, got, err)
		}
	}
	ref, changed, err := index.Rewrite("AGENTS.md", "./docs/feature/one/.todo/done-in-review/shared/plan.md")
	if err != nil || !changed || ref != "<task>/feature/one/shared/plan.md" {
		t.Fatalf("%q %v %v", ref, changed, err)
	}
	for _, ref := range []string{"<task>/absent/plan.md", "<task>/shared/absent.md", "<task>/shared/../task.md", "<task>/shared/%2e%2e/task.md"} {
		if _, err := index.Resolve(filepath.Join(first, "task.md"), ref); err == nil {
			t.Fatalf("accepted %s", ref)
		}
	}
	outside := filepath.Join(root, "outside.md")
	if err := os.WriteFile(outside, []byte("outside"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(first, "escape.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := index.Resolve(filepath.Join(first, "task.md"), "<task>/shared/escape.md"); err == nil {
		t.Fatal("accepted escaping symlink")
	}
	if _, changed, err := index.Rewrite("AGENTS.md", "./docs/feature/one/.todo/draft/shared/absent.md"); changed || err == nil {
		t.Fatal("rewrote missing companion")
	}
}

func TestTaskReferencesAreNotIgnoredAsPlaceholders(t *testing.T) {
	root := t.TempDir()
	docs := filepath.Join(root, "docs")
	referenceFixture(t, docs, "feature/menu", "done", "fixture")
	source := filepath.Join(docs, "feature/menu/feature.md")
	body := "`<task>/fixture/missing.md`\n[absent](%3Ctask%3E/absent/task.md)\n`<task>/<slug>/plan.md`\nNamespace: `<task>/` or `%3ctask%3e/`.\n"
	if err := os.WriteFile(source, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := CheckReferences(root)
	if err != nil || len(report.Broken) != 2 {
		t.Fatalf("%+v %v", report, err)
	}
	issues, err := GuardDocsAddresses(docs)
	if err != nil || len(issues) != 2 {
		t.Fatalf("%+v %v", issues, err)
	}
	bad, err := BrokenTaskReferences(root, source, body)
	if err != nil || len(bad) != 2 {
		t.Fatalf("%+v %v", bad, err)
	}
}
