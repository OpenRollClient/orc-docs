package docsindex

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReferenceLookupAcceptsOldAndCurrentLayouts(t *testing.T) {
	docs := filepath.Join(t.TempDir(), "docs")
	for _, epic := range []string{"feature/main-menu", "feature/core/input", "feature/campaigns/ui", "feature/front/design_system", "back/accounts", "contents/items"} {
		referenceFixture(t, docs, epic, "done", "proof")
	}
	x, err := BuildDocReferenceIndex(docs)
	if err != nil {
		t.Fatal(err)
	}
	for address, want := range map[string]string{
		"docs/core/board/main-menu/feature.md":           "feature/main-menu/feature.md",
		"core/input/feature.md":                          "feature/core/input/feature.md",
		"front/campaigns_ui/feature.md":                  "feature/campaigns/ui/feature.md",
		"front/design_system/feature.md":                 "feature/front/design_system/feature.md",
		"feature/accounts/feature.md":                    "back/accounts/feature.md",
		"content/items/feature.md":                       "contents/items/feature.md",
		"core/board/main-menu/.todo/draft/proof/task.md": "feature/main-menu/.todo/done/proof/task.md",
	} {
		got, err := x.Resolve(address)
		if err != nil || got != filepath.Join(docs, want) {
			t.Fatalf("%s: %s %v", address, got, err)
		}
	}
	for _, address := range []string{"core/input", "docs/core/input", "feature/core/input"} {
		got, err := ResolvePath(filepath.Dir(docs), docs, address)
		if err != nil || got != filepath.Join(docs, "feature/core/input") {
			t.Fatal(address, got, err)
		}
	}
	if _, err = x.Resolve("core/retired-feature/feature.md"); err == nil {
		t.Fatal("invented replacement for retired feature")
	}
	if _, err = x.Resolve("../core/input/feature.md"); err == nil {
		t.Fatal("accepted relative traversal")
	}
	if _, err = x.Resolve("feature.md"); err == nil {
		t.Fatal("guessed a feature from filename alone")
	}
}

func TestReferenceLookupDoesNotGuessBetweenAreas(t *testing.T) {
	docs := filepath.Join(t.TempDir(), "docs")
	for _, epic := range []string{"front/shared", "back/shared"} {
		referenceFixture(t, docs, epic, "done", "proof")
	}
	x, err := BuildDocReferenceIndex(docs)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = x.Resolve("feature/shared/feature.md"); err == nil || !strings.Contains(err.Error(), "ambiguous") {
		t.Fatal(err)
	}
	path, err := x.Resolve("front/shared/feature.md")
	if err != nil || path != filepath.Join(docs, "front/shared/feature.md") {
		t.Fatal(path, err)
	}
	// An exact legacy document takes precedence over a migrated candidate.
	if err := os.MkdirAll(filepath.Join(docs, "core/shared"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(docs, "core/shared/feature.md"), []byte("# Existing"), 0o644); err != nil {
		t.Fatal(err)
	}
	x, err = BuildDocReferenceIndex(docs)
	if err != nil {
		t.Fatal(err)
	}
	path, err = x.Resolve("core/shared/feature.md")
	if err != nil || path != filepath.Join(docs, "core/shared/feature.md") {
		t.Fatal(path, err)
	}
}

func TestLocalReferenceDisambiguatesMatchingNames(t *testing.T) {
	docs := filepath.Join(t.TempDir(), "docs")
	for _, epic := range []string{"core/menu", "front/design_system"} {
		referenceFixture(t, docs, epic, "done", "proof")
		p := filepath.Join(docs, epic, "references")
		if err := os.MkdirAll(p, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(p, "README.md"), []byte("# Reference"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	x, err := BuildDocReferenceIndex(docs)
	if err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{"core/menu/feature.md", "core/menu/.todo/done/proof/plan.md"} {
		got, err := x.ResolveReference(filepath.Join(docs, source), "references/README.md")
		if err != nil || got != filepath.Join(docs, "core/menu/references/README.md") {
			t.Fatalf("%s: %s %v", source, got, err)
		}
	}
	for _, address := range []string{"references/README.md", "docs/references/README.md", "feature/references/README.md"} {
		if _, err := x.ResolveReference(filepath.Join(docs, "README.md"), address); err == nil || !strings.Contains(err.Error(), "ambiguous") {
			t.Fatalf("guessed %s: %v", address, err)
		}
	}
}

func TestRepositoryMarkdownReferenceRemainsCheckoutLocal(t *testing.T) {
	root := t.TempDir()
	docs := filepath.Join(root, "docs")
	referenceFixture(t, docs, "technical/desktop", "draft", "proof")
	packageDir := filepath.Join(root, "packages/orc-desktop")
	if err := os.MkdirAll(packageDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(packageDir, "README.md"), []byte("# Desktop"), 0o644); err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "README.md")
	if err := os.WriteFile(outside, []byte("other checkout"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(packageDir, "foreign.md")); err != nil {
		t.Fatal(err)
	}
	body := "`packages/orc-desktop/README.md`\n`packages/orc-desktop/foreign.md`\n`packages/orc-desktop/missing.md`\n"
	if err := os.WriteFile(filepath.Join(docs, "technical/desktop/feature.md"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	report, err := CheckReferences(root)
	if err != nil || len(report.Broken) != 2 {
		t.Fatalf("%+v %v", report, err)
	}
	for _, issue := range report.Broken {
		if issue.Reference == "packages/orc-desktop/README.md" {
			t.Fatal("existing checkout runbook rejected")
		}
	}
}
