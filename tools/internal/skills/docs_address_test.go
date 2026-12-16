package skills

import "testing"

func TestRetiredDocsReferenceDoesNotHideAnActiveOccurrence(t *testing.T) {
	body := "Retired `docs/core/old/feature.md`.\nRetiring `docs/core/active/feature.md`.\nSee `docs/core/active/feature.md`."
	issues := deadRefs(t.TempDir(), "docs/skills/test/SKILL.md", body, nil)
	if len(issues) != 1 || issues[0].Code != "dead-reference" {
		t.Fatal(issues)
	}
}
func TestRootedDocsAddressIsValidated(t *testing.T) {
	issues := deadRefs(t.TempDir(), "docs/skills/test/SKILL.md", "See `./docs/feature/missing/feature.md`.", nil)
	if len(issues) != 1 || issues[0].Code != "dead-reference" {
		t.Fatal(issues)
	}
}
