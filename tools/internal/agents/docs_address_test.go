package agents

import "testing"

func TestRetiredDocsReferenceDoesNotHideAnActiveOccurrence(t *testing.T) {
	body := "Retired `docs/core/old/feature.md`.\nRetiring `docs/core/active/feature.md`.\nSee `docs/core/active/feature.md`."
	issues := deadReferences(t.TempDir(), &Agent{Source: "docs/agents/test/AGENT.md", Body: body})
	if len(issues) != 1 || issues[0].Code != "dead-reference" {
		t.Fatal(issues)
	}
}
func TestRootedDocsAddressIsValidated(t *testing.T) {
	issues := deadReferences(t.TempDir(), &Agent{Source: "docs/agents/test/AGENT.md", Body: "See `./docs/feature/missing/feature.md`."})
	if len(issues) != 1 || issues[0].Code != "dead-reference" {
		t.Fatal(issues)
	}
}
