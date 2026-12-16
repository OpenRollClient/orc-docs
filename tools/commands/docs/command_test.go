package docs

import (
	"encoding/json"
	"github.com/spf13/cobra"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runDocs(t *testing.T, cmd *cobra.Command, args ...string) string {
	t.Helper()
	out, e := os.CreateTemp(t.TempDir(), "stdout")
	if e != nil {
		t.Fatal(e)
	}
	previous := os.Stdout
	os.Stdout = out
	defer func() { os.Stdout = previous; out.Close() }()
	cmd.SetArgs(args)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	if e = cmd.Execute(); e != nil {
		t.Fatalf("%s %v: %v", cmd.Name(), args, e)
	}
	if _, e = out.Seek(0, 0); e != nil {
		t.Fatal(e)
	}
	data, e := os.ReadFile(out.Name())
	if e != nil {
		t.Fatal(e)
	}
	return string(data)
}
func runDocsErr(t *testing.T, cmd *cobra.Command, args ...string) error {
	t.Helper()
	out, e := os.CreateTemp(t.TempDir(), "stdout")
	if e != nil {
		t.Fatal(e)
	}
	previous := os.Stdout
	os.Stdout = out
	defer func() { os.Stdout = previous; out.Close() }()
	cmd.SetArgs(args)
	cmd.SilenceUsage = true
	cmd.SilenceErrors = true
	return cmd.Execute()
}
func TestNestedDocsCLIEndToEnd(t *testing.T) {
	root := t.TempDir()
	epic := "docs/feature/campaigns/ui"
	card := epic + "/.todo/draft/invite"
	for _, p := range []string{card, epic + "/.todo/done/old", "feature/campaigns/ui/_base", "docs/business/strategy", "docs/marketing/trailer"} {
		if e := os.MkdirAll(filepath.Join(root, p), 0755); e != nil {
			t.Fatal(e)
		}
	}
	for p, s := range map[string]string{epic + "/feature.md": "# Campaign UI", card + "/task.md": "# Invite\n## Acceptance Criteria\n- [x] Verified\n", card + "/plan.md": "keep me", epic + "/.todo/done/old/task.md": "# Old"} {
		if e := os.WriteFile(filepath.Join(root, p), []byte(s), 0644); e != nil {
			t.Fatal(e)
		}
	}
	runDocs(t, newAreasCmd(), "--root", root, "--json")
	runDocs(t, newColumnsCmd(), "--json")
	for _, cmd := range []*cobra.Command{newLSCmd(), newTreeCmd(), newStatusCmd()} {
		text := runDocs(t, cmd, "--root", root, "--path", "docs/feature/campaigns/ui", "--json")
		if !strings.Contains(text, "feature/campaigns/ui") {
			t.Fatal(text)
		}
	}
	for scope, want := range map[string]int{epic: 2, epic + "/.todo": 2, epic + "/.todo/draft": 1, card: 1} {
		text := runDocs(t, newTodoCmd(), "--root", root, "--path", scope, "--all", "--json")
		var items []any
		if e := json.Unmarshal([]byte(text), &items); e != nil || len(items) != want {
			t.Fatal(scope, text, e)
		}
	}
	// The needs-human report is an epic role and is surfaced by status.
	if e := os.WriteFile(filepath.Join(root, epic, "human-report.md"), []byte("# Human report\n- Decide the invite flow.\n"), 0644); e != nil {
		t.Fatal(e)
	}
	if text := runDocs(t, newStatusCmd(), "--root", root, "--path", epic); !strings.Contains(text, "NEEDS-HUMAN") {
		t.Fatal(text)
	}

	// Draft is the AI authoring window: no claim, no direct execution.
	if e := runDocsErr(t, newClaimCmd(), "--root", root, "--path", card, "--agent", "frontend-dev", "--write"); e == nil {
		t.Fatal("draft claim must be refused")
	}
	if e := runDocsErr(t, newMoveCmd(), "--root", root, "--path", "docs/feature/campaigns/ui", "--task", "invite", "--to", "in-progress", "--write"); e == nil {
		t.Fatal("draft -> in-progress must be refused")
	}
	if e := runDocsErr(t, newMoveCmd(), "--root", root, "--path", "docs/feature/campaigns/ui", "--task", "invite", "--to", "pending", "--write"); e == nil {
		t.Fatal("draft -> pending must require --approved")
	}
	// The human approves the draft into pending.
	runDocs(t, newMoveCmd(), "--root", root, "--path", "docs/feature/campaigns/ui", "--task", "invite", "--to", "pending", "--write", "--approved")
	card = epic + "/.todo/pending/invite"

	// Approved work can be claimed and opened.
	runDocs(t, newClaimCmd(), "--root", root, "--path", card, "--agent", "frontend-dev", "--write")
	if text := runDocs(t, newClaimsCmd(), "--root", root, "--json"); !strings.Contains(text, "frontend-dev") {
		t.Fatal(text)
	}
	runDocs(t, newChatCmd(), "--root", root, "--path", card, "--append", "--agent", "frontend-dev", "--type", "note", "--slug", "proof", "--body", "proof")
	if text := runDocs(t, newChatCmd(), "--root", root, "--path", card, "--list"); !strings.Contains(text, "proof") {
		t.Fatal(text)
	}
	runDocs(t, newGoalsCmd(), "--root", root, "--path", card, "--write")
	runDocs(t, newMoveCmd(), "--root", root, "--path", "docs/feature/campaigns/ui", "--task", "invite", "--to", "in-progress", "--write")
	card = epic + "/.todo/in-progress/invite"
	runDocs(t, newReleaseCmd(), "--root", root, "--path", card, "--agent", "frontend-dev", "--write")
	runDocs(t, newNextCmd(), "--root", root, "--path", "docs/feature/campaigns/ui", "--all", "--json")
	runDocs(t, newGuardCmd(), "--root", root, "--strict")
	if text := runDocs(t, newTodoCmd(), "--root", root, "--path", "docs/feature/campaigns/ui", "--all", "--md-report"); !strings.Contains(text, "### campaigns") || strings.Contains(text, "Core Engine") {
		t.Fatal(text)
	}
}
