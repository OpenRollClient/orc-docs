package docsindex

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRetirementReferencesAreExemptOnlyOnTheirOwnLine(t *testing.T) {
	root := t.TempDir()
	docs := filepath.Join(root, "docs")
	referenceFixture(t, docs, "core/input", "draft", "proof")
	source := filepath.Join(docs, "core/input/plan.md")
	body := "Retire [old](docs/core/old/plan.md)\r\n" +
		"`docs/core/other/plan.md` is RETIRED.\n" +
		"Retiring `<task>/old/task.md` and [other](%3Ctask%3E/other/task.md).\n" +
		"Retired `docs/core/repeated/plan.md` and `<task>/repeated/task.md`.\n" +
		"Still use `docs/core/repeated/plan.md` and `<task>/repeated/task.md`.\n" +
		"Retired:\n`docs/core/wrapped/plan.md`\n" +
		"Unretired `docs/core/current/plan.md`\n" +
		"Retirement `docs/core/policy/plan.md`\n"
	if err := os.WriteFile(source, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := CheckReferences(root)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]bool{"docs/core/repeated/plan.md": true, "<task>/repeated/task.md": true, "docs/core/wrapped/plan.md": true, "docs/core/current/plan.md": true, "docs/core/policy/plan.md": true}
	for _, issue := range report.Broken {
		if !want[issue.Reference] {
			t.Fatalf("unexpected issue: %+v", issue)
		}
		delete(want, issue.Reference)
	}
	if len(want) != 0 {
		t.Fatalf("missing issues: %v", want)
	}
	bad, err := BrokenTaskReferences(root, source, body)
	if err != nil || len(bad) != 1 || bad["<task>/repeated/task.md"] == "" {
		t.Fatalf("%v %v", bad, err)
	}
	issues, err := GuardDocsAddresses(docs)
	if err != nil || len(issues) != 1 || issues[0].Code != "unresolved_task_reference" {
		t.Fatalf("%+v %v", issues, err)
	}
}

func TestBareReferencesRespectRetirementLines(t *testing.T) {
	root := t.TempDir()
	docs := filepath.Join(root, "docs")
	referenceFixture(t, docs, "core/input", "draft", "proof")
	body := "# Retiring docs/core/old/plan.md\n# See docs/core/current/plan.md\n"
	if err := os.WriteFile(filepath.Join(docs, "example.yml"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := CheckReferences(root)
	if err != nil || len(report.Broken) != 1 || report.Broken[0].Reference != "docs/core/current/plan.md" {
		t.Fatalf("%+v %v", report, err)
	}
}
