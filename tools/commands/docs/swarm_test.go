package docs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSwarmClaimRoundTrip(t *testing.T) {
	root := t.TempDir()
	card := "docs/core/board/.todo/pending/invite"
	write := func(rel, data string) {
		t.Helper()
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(data), 0644); err != nil {
			t.Fatal(err)
		}
	}
	write("docs/core/board/feature.md", "# Board")
	write(card+"/task.md", "# Invite")
	for _, agent := range []string{"frontend-dev", "frontend-tests-dev"} {
		write("docs/agents/"+agent+"/AGENT.md", "---\nname: "+agent+"\ndescription: A test agent.\n---\nTest agent.\n")
	}
	lease := `{"owner":"owner-09","agent":"frontend-dev","runId":"run-12","parentSession":"parent-12","workers":{"worker-13":"frontend-tests-dev"},"paths":["front/src/routes/example.svelte"]}`
	args := []string{"--root", root, "--path", card, "--swarm", filepath.Join(root, "lease.json"), "--json"}
	checkIdle := func() {
		t.Helper()
		entries, err := os.ReadDir(filepath.Join(root, card))
		if err != nil || len(entries) != 1 || entries[0].Name() != "task.md" {
			t.Fatalf("expected unlocked task, got %v %v", entries, err)
		}
	}
	for _, bad := range []string{strings.Replace(lease, "frontend-tests-dev", "unknown-agent", 1), strings.Replace(lease, "frontend-dev", "unknown-lead", 1), lease + "{}", strings.Replace(lease, "paths", "pathz", 1)} {
		write("lease.json", bad)
		if err := runDocsErr(t, newClaimCmd(), append(args, "--write")...); err == nil {
			t.Fatalf("accepted invalid lease %q", bad)
		}
		checkIdle()
	}
	write("lease.json", lease)
	var preview struct {
		DryRun bool `json:"dryRun"`
	}
	if err := json.Unmarshal([]byte(runDocs(t, newClaimCmd(), args...)), &preview); err != nil || !preview.DryRun {
		t.Fatal("expected JSON dry run", err)
	}
	checkIdle()
	runDocs(t, newClaimCmd(), append(args, "--write")...)
	release := []string{"--root", root, "--path", card, "--agent", "frontend-dev", "--json"}
	if err := runDocsErr(t, newReleaseCmd(), append(release, "--run-id", "wrong", "--write")...); err == nil {
		t.Fatal("released an unrelated run")
	}
	release = append(release, "--run-id", "run-12")
	runDocs(t, newReleaseCmd(), release...)
	var claims []struct {
		Swarm struct {
			Workers map[string]string
			RunID   string
			Paths   []string
		}
	}
	if err := json.Unmarshal([]byte(runDocs(t, newClaimsCmd(), "--root", root, "--json")), &claims); err != nil || len(claims) != 1 {
		t.Fatal("expected one active claim", claims, err)
	}
	held := claims[0].Swarm
	if held.RunID != "run-12" || held.Workers["worker-13"] != "frontend-tests-dev" || len(held.Paths) != 1 || held.Paths[0] != "front/src/routes/example.svelte" {
		t.Fatal("incomplete status", held)
	}
	runDocs(t, newReleaseCmd(), append(release, "--write")...)
	checkIdle()
}
