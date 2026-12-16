package docsindex

import (
	"path/filepath"
	"slices"
	"testing"
)

func TestSwarmRequirementsNeedAcceptedLocalWork(t *testing.T) {
	docs := t.TempDir()
	card := mkTask(t, docs, "core/grid", "pending", "load", "# Load")
	mkTask(t, docs, "core/grid", "done", "ready", "# Ready")
	mkTask(t, docs, "core/grid", "done-in-review", "unfinished", "# Review")
	mkTask(t, docs, "core/other", "done", "unfinished", "# Other")
	mkTask(t, docs, "core/grid/renderer", "done-and-shipped", "tiles", "# Tiles")
	write(t, filepath.Join(docs, "core/grid/renderer"), "feature.md", "# Renderer")
	for _, slug := range []string{"ready", "unfinished", "renderer", "missing"} {
		write(t, card, ".requires."+slug, "")
	}
	got, err := SwarmRequirements(docs, card)
	if err != nil || !slices.Equal(got, []string{"missing", "unfinished"}) {
		t.Fatalf("prerequisites %v, %v", got, err)
	}
	mkTask(t, docs, "core/grid/renderer", "in-progress", "light", "# Light")
	got, err = SwarmRequirements(docs, card)
	if err != nil || !slices.Equal(got, []string{"missing", "renderer", "unfinished"}) {
		t.Fatalf("prerequisites %v, %v", got, err)
	}
}
