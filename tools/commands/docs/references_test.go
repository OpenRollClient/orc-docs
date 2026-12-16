package docs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"ogt/internal/docsindex"
)

func referenceAllowlistFixture(t *testing.T) (root, allowFile, source, target string) {
	t.Helper()
	root = t.TempDir()
	source = "docs/core/demo/plan.md"
	target = "docs/core/missing/plan.md"
	if err := os.MkdirAll(filepath.Join(root, "docs/core/demo"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, source), []byte("See [sealed](docs/core/missing/plan.md).\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	allowFile = "docs/project/reference-allowlist.txt"
	if err := os.MkdirAll(filepath.Join(root, "docs/project"), 0o755); err != nil {
		t.Fatal(err)
	}
	body := "# checked-in intent\n" + source + "\t" + target + "\tsealed history must not be edited\n"
	if err := os.WriteFile(filepath.Join(root, allowFile), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return root, allowFile, source, target
}

func TestReferencesStrictFailsOnNewBrokenReference(t *testing.T) {
	root, _, _, _ := referenceAllowlistFixture(t)
	if err := runDocsErr(t, newReferencesCmd(), "--root", root, "--strict"); err == nil {
		t.Fatal("strict must fail on an unallowlisted broken reference")
	}
	text := runDocs(t, newReferencesCmd(), "--root", root, "--json")
	var report docsindex.ReferenceReport
	if err := json.Unmarshal([]byte(text), &report); err != nil || len(report.Broken) != 1 {
		t.Fatalf("%s %v", text, err)
	}
}

func TestReferencesStrictPassesWhenExactPairIsAllowlisted(t *testing.T) {
	root, allowFile, source, target := referenceAllowlistFixture(t)
	text := runDocs(t, newReferencesCmd(), "--root", root, "--strict", "--allow-file", allowFile, "--json")
	var report docsindex.ReferenceReport
	if err := json.Unmarshal([]byte(text), &report); err != nil {
		t.Fatalf("%s %v", text, err)
	}
	if len(report.Broken) != 0 || len(report.Allowed) != 1 {
		t.Fatalf("broken=%+v allowed=%+v", report.Broken, report.Allowed)
	}
	if report.Allowed[0].Source != source || report.Allowed[0].Reference != target {
		t.Fatalf("allowed pair = %+v", report.Allowed[0])
	}
}

func TestReferencesStrictFailsOnStaleAllowlistEntry(t *testing.T) {
	root, allowFile, source, _ := referenceAllowlistFixture(t)
	// The allowlisted pair no longer occurs: no broken reference remains, but
	// the entry is stale and strict must fail rather than silently accept it.
	if err := os.WriteFile(filepath.Join(root, source), []byte("No references here.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runDocsErr(t, newReferencesCmd(), "--root", root, "--strict", "--allow-file", allowFile); err == nil {
		t.Fatal("strict must fail on a stale allowlist entry")
	}
	text := runDocs(t, newReferencesCmd(), "--root", root, "--json", "--allow-file", allowFile)
	var report docsindex.ReferenceReport
	if err := json.Unmarshal([]byte(text), &report); err != nil {
		t.Fatalf("%s %v", text, err)
	}
	if len(report.Broken) != 0 || len(report.Allowed) != 0 || len(report.Stale) != 1 {
		t.Fatalf("broken=%+v allowed=%+v stale=%+v", report.Broken, report.Allowed, report.Stale)
	}
}

func TestReferencesStrictStillFailsForDifferentTargetOnAllowedSource(t *testing.T) {
	root, allowFile, source, _ := referenceAllowlistFixture(t)
	other := "docs/core/other-missing/plan.md"
	if err := os.WriteFile(filepath.Join(root, source), []byte("See [new](docs/core/other-missing/plan.md).\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := runDocsErr(t, newReferencesCmd(), "--root", root, "--strict", "--allow-file", allowFile); err == nil {
		t.Fatalf("allowlist for another target on %s must not suppress %s", source, other)
	}
	text := runDocs(t, newReferencesCmd(), "--root", root, "--json", "--allow-file", allowFile)
	var report docsindex.ReferenceReport
	if err := json.Unmarshal([]byte(text), &report); err != nil || len(report.Broken) != 1 || report.Broken[0].Reference != other {
		t.Fatalf("%s %+v %v", text, report.Broken, err)
	}
}
