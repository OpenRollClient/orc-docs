package agents

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mkAgent writes a canonical agent into a temp repo and returns the repo root.
func mkAgent(t *testing.T, name, frontmatterExtra, body string) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "docs", "agents", name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	doc := "---\nname: " + name + "\ndescription: A test agent.\n" + frontmatterExtra + "---\n" + body
	if err := os.WriteFile(filepath.Join(dir, "AGENT.md"), []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

func codes(issues []Issue) map[string]int {
	m := map[string]int{}
	for _, i := range issues {
		m[i.Code]++
	}
	return m
}

func TestSyncWritesAllFourHarnesses(t *testing.T) {
	root := mkAgent(t, "demo", "", "You are a demo agent.\n")

	changed, err := Sync(root, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 4 {
		t.Fatalf("expected 4 generated files, got %d: %v", len(changed), changed)
	}
	for _, rel := range []string{
		".claude/agents/demo.md",
		".opencode/agents/demo.md",
		".codex/agents/demo.toml",
		".agents/plugins/orc/agents/demo.md",
	} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			t.Errorf("expected %s to exist: %v", rel, err)
		}
	}

	// A clean tree passes.
	res, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Issues) != 0 {
		t.Fatalf("expected clean check, got %+v", res.Issues)
	}
}

func TestCheckDetectsHandEditedOutput(t *testing.T) {
	root := mkAgent(t, "demo", "", "You are a demo agent.\n")
	if _, err := Sync(root, true); err != nil {
		t.Fatal(err)
	}
	// Simulate the failure mode the gate exists for: someone edits a copy.
	generated := filepath.Join(root, ".opencode", "agents", "demo.md")
	if err := os.WriteFile(generated, []byte("hand written, drifted\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	res, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if codes(res.Issues)["stale-output"] != 1 {
		t.Fatalf("expected exactly one stale-output, got %+v", res.Issues)
	}
}

func TestCheckDetectsMissingOutput(t *testing.T) {
	root := mkAgent(t, "demo", "", "You are a demo agent.\n")

	res, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if codes(res.Issues)["missing-output"] != 4 {
		t.Fatalf("expected 4 missing-output, got %+v", res.Issues)
	}
}

func TestCheckRejectsRestatedRule(t *testing.T) {
	root := mkAgent(t, "demo", "", "Runtime state goes in flags_extra, never in base flags.\n")

	res, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if codes(res.Issues)["restated-rule"] == 0 {
		t.Fatalf("expected a restated-rule finding, got %+v", res.Issues)
	}
}

func TestCheckRejectsDeadReference(t *testing.T) {
	root := mkAgent(t, "demo", "", "See `docs/nope/gone.md` for details.\n")

	res, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if codes(res.Issues)["dead-reference"] != 1 {
		t.Fatalf("expected one dead-reference, got %+v", res.Issues)
	}
}

func TestCheckRejectsNameFolderMismatch(t *testing.T) {
	root := mkAgent(t, "demo", "", "Body.\n")
	// Rename the folder without touching `name`.
	if err := os.Rename(
		filepath.Join(root, "docs", "agents", "demo"),
		filepath.Join(root, "docs", "agents", "renamed"),
	); err != nil {
		t.Fatal(err)
	}

	res, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if codes(res.Issues)["name-mismatch"] != 1 {
		t.Fatalf("expected one name-mismatch, got %+v", res.Issues)
	}
}

func TestReadOnlyDenyDerivesReadOnlyCodexSandbox(t *testing.T) {
	perms := "permissions:\n  - action: edit\n    resource: \"*\"\n    effect: deny\n"
	root := mkAgent(t, "reviewer", perms, "Read only.\n")
	if _, err := Sync(root, true); err != nil {
		t.Fatal(err)
	}

	toml, err := os.ReadFile(filepath.Join(root, ".codex", "agents", "reviewer.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(toml), `sandbox_mode = "read-only"`) {
		t.Fatalf("edit-deny must render a read-only Codex sandbox:\n%s", toml)
	}

	writable := mkAgent(t, "builder", "", "Writes.\n")
	if _, err := Sync(writable, true); err != nil {
		t.Fatal(err)
	}
	toml, err = os.ReadFile(filepath.Join(writable, ".codex", "agents", "builder.toml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(toml), `sandbox_mode = "workspace-write"`) {
		t.Fatalf("an unrestricted agent must render workspace-write:\n%s", toml)
	}
}

func TestSyncIsDeterministic(t *testing.T) {
	root := mkAgent(t, "demo", "", "Body line one.\n\nBody line two.\n")
	a, err := LoadCanonical(root)
	if err != nil {
		t.Fatal(err)
	}
	first, err := Outputs(a[0])
	if err != nil {
		t.Fatal(err)
	}
	second, err := Outputs(a[0])
	if err != nil {
		t.Fatal(err)
	}
	for path, content := range first {
		if second[path] != content {
			t.Errorf("render of %s is not deterministic", path)
		}
	}
}

func TestRestatedRuleCheckIsCaseInsensitive(t *testing.T) {
	root := mkAgent(t, "demo", "", "Never use AS UNKNOWN casts here.\n")
	res, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if codes(res.Issues)["restated-rule"] == 0 {
		t.Fatalf("expected a case-insensitive restated-rule finding, got %+v", res.Issues)
	}
}

func TestCheckRejectsDeadRuleID(t *testing.T) {
	root := mkAgent(t, "demo", "", "Governed by `general/not-a-real-rule`.\n")
	res, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if codes(res.Issues)["dead-rule-id"] == 0 {
		t.Fatalf("expected a dead-rule-id finding, got %+v", res.Issues)
	}
}

func TestCheckIgnoresNonRuleSlashes(t *testing.T) {
	body := "Model `opencode-go/deepseek-v4-pro#high`; also `runtime/orc` and `epoch/detail`.\n"
	root := mkAgent(t, "demo", "", body)
	res, err := Check(root)
	if err != nil {
		t.Fatal(err)
	}
	if codes(res.Issues)["dead-rule-id"] != 0 {
		t.Fatalf("non-rule slashes must be ignored, got %+v", res.Issues)
	}
}

func TestAntigravityOutputMapsToolsAndReadOnly(t *testing.T) {
	perms := "tools:\n  - Read\n  - Grep\n  - Bash\npermissions:\n  - action: edit\n    resource: \"*\"\n    effect: deny\n"
	root := mkAgent(t, "reviewer", perms, "Read only.\n")
	if _, err := Sync(root, true); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(filepath.Join(root, ".agents", "plugins", "orc", "agents", "reviewer.md"))
	if err != nil {
		t.Fatal(err)
	}
	doc := string(raw)
	if !strings.HasPrefix(doc, "---\n") {
		t.Fatalf("antigravity agent must begin with YAML frontmatter:\n%s", doc)
	}
	if strings.Contains(doc, "edit_file") || strings.Contains(doc, "write_file") {
		t.Fatalf("read-only antigravity agent must not receive write tools:\n%s", doc)
	}
	if !strings.Contains(doc, "read_file") || !strings.Contains(doc, "run_command") {
		t.Fatalf("expected mapped read_file and run_command tools:\n%s", doc)
	}
}
