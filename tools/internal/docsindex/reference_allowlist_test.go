package docsindex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReferenceAllowlistSuppressesOnlyExactPairs(t *testing.T) {
	root := t.TempDir()
	docs := filepath.Join(root, "docs")
	referenceFixture(t, docs, "core/demo", "draft", "proof")
	source := filepath.Join(docs, "core/demo/plan.md")
	body := "See [sealed](docs/core/missing/plan.md) and `docs/core/other/plan.md`.\n"
	if err := os.WriteFile(source, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := CheckReferences(root)
	if err != nil || len(report.Broken) != 2 {
		t.Fatalf("%+v %v", report, err)
	}
	allowPath := filepath.Join(root, "allow.txt")
	allowedPair := "docs/core/demo/plan.md\tdocs/core/missing/plan.md\tsealed plan must not be edited\n"
	if err = os.WriteFile(allowPath, []byte("# comment\n"+allowedPair), 0o644); err != nil {
		t.Fatal(err)
	}
	entries, err := LoadReferenceAllowlist(allowPath)
	if err != nil {
		t.Fatal(err)
	}
	filtered := ApplyReferenceAllowlist(report, entries)
	if len(filtered.Broken) != 1 || filtered.Broken[0].Reference != "docs/core/other/plan.md" {
		t.Fatalf("broken = %+v", filtered.Broken)
	}
	if len(filtered.Allowed) != 1 || filtered.Allowed[0].Reason != "sealed plan must not be edited" {
		t.Fatalf("allowed = %+v", filtered.Allowed)
	}
	clean := ApplyReferenceAllowlist(ReferenceReport{Broken: []ReferenceIssue{}}, entries)
	if len(clean.Stale) != 1 || clean.Stale[0].Reference != "docs/core/missing/plan.md" {
		t.Fatalf("stale = %+v", clean.Stale)
	}
}

func TestReferenceAllowlistRejectsMalformedEntries(t *testing.T) {
	root := t.TempDir()
	for name, body := range map[string]string{
		"missing reason":  "docs/core/demo/plan.md\tdocs/core/missing/plan.md\n",
		"absolute source": "/tmp/plan.md\tdocs/core/missing/plan.md\treason\n",
		"duplicate":       "docs/core/demo/plan.md\tdocs/core/missing/plan.md\treason\ndocs/core/demo/plan.md\tdocs/core/missing/plan.md\tagain\n",
	} {
		path := filepath.Join(root, strings.ReplaceAll(name, " ", "-")+".txt")
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := LoadReferenceAllowlist(path); err == nil {
			t.Fatalf("%s: expected an error", name)
		}
	}
}
