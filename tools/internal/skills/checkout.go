package skills

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"ogt/internal/docsindex"
)

var checkoutDocs = []string{
	".claude/commands/orchestrate.md",
	".opencode/commands/orchestrate.md",
	".claude/skills/orc-input/SKILL.md",
	"docs/project/docs-folder-workflow/orchestration-tick.md",
	"docs/skills/orc-entry-data/references/toolchain.md",
}

var absoluteORCPath = regexp.MustCompile("(?i)(?:^|[[:space:]\"'`(=])(?:~|[a-z]:|[/\\\\])?(?:[/\\\\][a-z0-9._-]+)+[/\\\\](?:orc|openrollclient)(?:[/\\\\]|[[:space:]\"'`;]|$)")

func checkCheckoutDocs(root string, res *Result, docRefs *docsindex.DocReferenceIndex) error {
	for _, path := range checkoutDocs {
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return err
		}
		body := string(data)
		if path != ".claude/skills/orc-input/SKILL.md" {
			res.Issues = append(res.Issues, deadRefs(root, path, body, docRefs)...)
		}
		for i, line := range strings.Split(body, "\n") {
			if absoluteORCPath.MatchString(line) {
				res.add("error", "fixed-checkout", path, fmt.Sprintf(
					"line %d names a fixed checkout path. Resolve the active checkout with git rev-parse --show-toplevel", i+1))
			}
		}
	}
	return nil
}
