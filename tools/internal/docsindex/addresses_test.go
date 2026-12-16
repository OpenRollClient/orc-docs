package docsindex

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLegacyDocSpellingsDoNotRequireBulkRewrites(t *testing.T) {
	docs := t.TempDir()
	dir := filepath.Join(docs, "feature/campaigns/ui")
	if e := os.MkdirAll(dir, 0755); e != nil {
		t.Fatal(e)
	}
	write(t, dir, "feature.md", "# UI")
	write(t, dir, "plan.md", "[UI](feature.md)\nSee `./feature.md`.\n[Previous](../../core/campaigns/feature.md)\n")
	issues, e := GuardDocsAddresses(docs)
	if e != nil || len(issues) != 0 {
		t.Fatal(issues, e)
	}
	if _, e := ResolvePath(filepath.Dir(docs), docs, "../outside"); e == nil {
		t.Fatal("tool input allowed traversal")
	}
}
