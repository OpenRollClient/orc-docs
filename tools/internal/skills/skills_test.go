package skills

import (
	"os"
	"path/filepath"
	"testing"
)

func mkSkill(t *testing.T, root, source, name, content string) {
	t.Helper()
	dir := filepath.Join(root, filepath.FromSlash(source), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func codes(issues []Issue) map[string]int {
	m := map[string]int{}
	for _, i := range issues {
		m[i.Code]++
	}
	return m
}

func TestCheckPassesDescribedSkill(t *testing.T) {
	root := t.TempDir()
	mkSkill(t, root, ".claude/skills", "orc-good", "---\nname: orc-good\ndescription: does a thing\n---\n\nBody.\n")
	res, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Skills) != 1 || len(res.Errors()) != 0 {
		t.Fatalf("expected one clean skill, got %+v", res)
	}
}

func TestCheckRejectsMissingDescription(t *testing.T) {
	root := t.TempDir()
	mkSkill(t, root, ".claude/skills", "orc-silent", "---\nname: orc-silent\n---\n\nBody.\n")
	res, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if codes(res.Issues)["missing-description"] == 0 {
		t.Fatalf("expected missing-description, got %+v", res.Issues)
	}
}

func TestCheckRejectsDeadReference(t *testing.T) {
	root := t.TempDir()
	mkSkill(t, root, ".claude/skills", "orc-ref",
		"---\ndescription: ref\n---\n\nSee `docs/skills/gone/SKILL.md`.\n")
	res, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if codes(res.Issues)["dead-reference"] == 0 {
		t.Fatalf("expected dead-reference, got %+v", res.Issues)
	}
}

func TestCheckReportsDuplicateID(t *testing.T) {
	root := t.TempDir()
	mkSkill(t, root, ".claude/skills", "orc-dup", "---\ndescription: claude copy\n---\n")
	mkSkill(t, root, ".opencode/skills", "orc-dup", "---\ndescription: opencode copy\n---\n")
	res, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if codes(res.Issues)["duplicate-id"] == 0 {
		t.Fatalf("expected duplicate-id, got %+v", res.Issues)
	}
	// Duplicates are a warning, not a gate failure.
	if len(res.Errors()) != 0 {
		t.Fatalf("duplicate must not be an error, got %+v", res.Errors())
	}
}

func TestDiscoverFlatMarkdownSkill(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, ".grok", "skills")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "flat.md"), []byte("---\ndescription: flat\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	all, err := Discover(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 1 || all[0].ID != "flat" {
		t.Fatalf("expected flat skill, got %+v", all)
	}
}

func TestCheckFollowsCanonicalSkillLinksWithoutCheckingArchivedCopies(t *testing.T) {
	root := t.TempDir()
	mkSkill(t, root, ".claude/skills", "orc-demo", "---\ndescription: discover the procedure\n---\n\nRead `docs/skills/orc-demo/SKILL.md`.\n")
	mkSkill(t, root, "docs/skills/_archive", "old-demo", "See [a removed page](gone.md).")
	const canonical = "docs/skills/orc-demo/SKILL.md"
	mkSkill(t, root, "docs/skills", "orc-demo", "---\ndescription: procedure\n---\n\nSee [the steps](references/steps.md#start).\n")

	res, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if issues := res.Errors(); len(issues) != 1 || issues[0].Path != canonical || issues[0].Code != "dead-reference" {
		t.Fatalf("expected the missing canonical link only, got %+v", res.Issues)
	}

	referenceDir := filepath.Join(root, "docs", "skills", "orc-demo", "references")
	if err := os.MkdirAll(referenceDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(referenceDir, "steps.md"), []byte("# Start\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err = Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Issues) != 0 {
		t.Fatalf("a harness pointing to its canonical skill should pass, got %+v", res.Issues)
	}
}

func TestCheckRejectsCommandsPinnedToAnotherCheckout(t *testing.T) {
	root := t.TempDir()
	const procedure = "docs/project/docs-folder-workflow/orchestration-tick.md"
	const command = ".opencode/commands/orchestrate.md"
	for path, body := range map[string]string{
		procedure: "# Procedure\n\n```bash\ncd /home/example/orc && make validate\n```\n",
		command:   "Read `" + procedure + "`.\n\n```powershell\nSet-Location C:\\dev\\orc\\front\n```\n",
	} {
		file := filepath.Join(root, filepath.FromSlash(path))
		if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	mkSkill(t, root, ".claude/skills", "orc-input", "---\r\ndescription: verify input\r\n---\r\n\r\n```bash\norc_root=$(git rev-parse --show-toplevel) || exit 1\nmake -C \"$orc_root\" validate\n```\n")

	res, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	errors := res.Errors()
	if len(errors) != 2 || codes(errors)["fixed-checkout"] != 2 || errors[0].Path != command || errors[1].Path != procedure {
		t.Fatalf("expected only the two absolute checkout references to fail, got %+v", res.Issues)
	}
}

func TestCheckValidatesAgentsSkillsManifest(t *testing.T) {
	root := t.TempDir()
	mkSkill(t, root, ".claude/skills", "orc-good", "---\nname: orc-good\ndescription: ok\n---\n")
	if err := os.MkdirAll(filepath.Join(root, ".agents"), 0o755); err != nil {
		t.Fatal(err)
	}
	manifestPath := filepath.Join(root, ".agents", "skills.json")
	if err := os.WriteFile(manifestPath, []byte(`{"entries":[{"path":".claude/skills"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Errors()) != 0 {
		t.Fatalf("expected clean manifest check, got %+v", res.Errors())
	}

	if err := os.WriteFile(manifestPath, []byte(`{"entries":[{"path":"missing/skills"}]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	res, err = Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if codes(res.Errors())["bad-skills-config"] != 1 {
		t.Fatalf("expected bad-skills-config error, got %+v", res.Issues)
	}
}
