package agents

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"ogt/internal/docsindex"
)

// Issue is one problem found by Check. Severity is "error" (fails the gate) or
// "warn".
type Issue struct {
	Severity string `json:"severity"`
	Code     string `json:"code"`
	Path     string `json:"path"`
	Message  string `json:"message"`
}

// Result is the outcome of Check.
type Result struct {
	Agents int     `json:"agents"`
	Issues []Issue `json:"issues"`
}

// Errors returns the error-severity issues.
func (r *Result) Errors() []Issue {
	var out []Issue
	for _, i := range r.Issues {
		if i.Severity == "error" {
			out = append(out, i)
		}
	}
	return out
}

// Check validates the canonical agents and proves every generated file matches
// what `Sync` would write. It does not mutate anything.
func Check(root string) (*Result, error) {
	canonical, err := LoadCanonical(root)
	if err != nil {
		return nil, err
	}
	res := &Result{Agents: len(canonical)}

	seen := map[string]bool{}
	for _, a := range canonical {
		if seen[a.Name] {
			res.add("error", "duplicate-name", a.Source, "another agent already uses name "+a.Name)
		}
		seen[a.Name] = true
		res.Issues = append(res.Issues, validateSchema(root, a)...)
		res.Issues = append(res.Issues, deadReferences(root, a)...)
		res.Issues = append(res.Issues, deadRuleIDs(root, a)...)
		res.Issues = append(res.Issues, restatedRules(a)...)

		expected, err := Outputs(a)
		if err != nil {
			return nil, err
		}
		for _, rel := range sortedKeys(expected) {
			got, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
			if err != nil {
				if os.IsNotExist(err) {
					res.add("error", "missing-output", rel, fmt.Sprintf("missing; generate with `make sync:agents` (source %s)", a.Source))
					continue
				}
				return nil, err
			}
			if string(got) != expected[rel] {
				res.add("error", "stale-output", rel, fmt.Sprintf("does not match %s; run `make sync:agents`", a.Source))
			}
		}
	}
	res.Issues = append(res.Issues, orphanOutputs(root, seen)...)

	sort.SliceStable(res.Issues, func(i, j int) bool {
		if res.Issues[i].Path != res.Issues[j].Path {
			return res.Issues[i].Path < res.Issues[j].Path
		}
		return res.Issues[i].Code < res.Issues[j].Code
	})
	return res, nil
}

func (r *Result) add(sev, code, path, msg string) {
	r.Issues = append(r.Issues, Issue{Severity: sev, Code: code, Path: path, Message: msg})
}

// validModes are the OpenCode agent modes.
var validModes = map[string]bool{"primary": true, "subagent": true, "all": true}

// validEffects are the OpenCode permission effects.
var validEffects = map[string]bool{"allow": true, "ask": true, "deny": true}

func validateSchema(root string, a *Agent) []Issue {
	var out []Issue
	add := func(code, msg string) { out = append(out, Issue{"error", code, a.Source, msg}) }

	if a.Name == "" {
		add("missing-name", "frontmatter `name` is required")
	} else if a.Name != a.DirName {
		add("name-mismatch", fmt.Sprintf("name %q must match folder %q", a.Name, a.DirName))
	}
	if strings.TrimSpace(a.Description) == "" {
		add("missing-description", "frontmatter `description` is required (OpenCode selects subagents by it)")
	}
	if a.Mode != "" && !validModes[a.Mode] {
		add("bad-mode", fmt.Sprintf("mode %q must be primary|subagent|all", a.Mode))
	}
	if a.Model != "" && !strings.Contains(a.Model, "/") {
		add("bad-model", fmt.Sprintf("model %q must be provider/model (optionally #variant)", a.Model))
	}
	if len(a.Permissions) == 0 && a.Mode == "subagent" && !hasTools(a) {
		out = append(out, Issue{"warn", "unscoped-agent", a.Source, "no tools allowlist and no permissions; the agent inherits every capability"})
	}
	for i, p := range a.Permissions {
		if p.Action == "" || p.Resource == "" || p.Effect == "" {
			add("bad-permission", fmt.Sprintf("permissions[%d] needs action, resource and effect", i))
		} else if !validEffects[p.Effect] {
			add("bad-permission", fmt.Sprintf("permissions[%d].effect %q must be allow|ask|deny", i, p.Effect))
		}
	}
	return out
}

func hasTools(a *Agent) bool { return len(a.Tools) > 0 }

// refPattern finds backticked repo paths worth resolving.
var refPattern = regexp.MustCompile("`((?:\\./)?[A-Za-z0-9_][A-Za-z0-9_./@-]*\\.(?:md|ts|tsx|js|mjs|json|jsonc|toml|ya?ml|go))`")

var knownPrefixes = []string{
	"docs/", "core/", "front/", "back/", "tools/", "scripts/", "static/", "content/", ".claude/", ".opencode/", ".codex/", ".agents/",
}

// deadReferences flags repo paths named in the body that do not resolve.
func deadReferences(root string, a *Agent) []Issue {
	var out []Issue
	docRefs, _ := docsindex.BuildDocReferenceIndex(filepath.Join(root, "docs"))
	bad, err := docsindex.BrokenTaskReferences(root, a.Source, a.Body)
	if err != nil {
		out = append(out, Issue{"error", "task-reference-index", a.Source, err.Error()})
	}
	keys := []string{}
	for ref := range bad {
		keys = append(keys, ref)
	}
	sort.Strings(keys)
	for _, ref := range keys {
		out = append(out, Issue{"error", "dead-reference", a.Source, bad[ref]})
	}
	for _, m := range refPattern.FindAllStringSubmatch(docsindex.ReferenceValidationBody(a.Body), -1) {
		ref := strings.TrimPrefix(m[1], "./")
		if strings.ContainsAny(ref, "*{}$") {
			continue
		}
		isDoc := docsindex.IsDocsReference(filepath.Join(root, "docs"), ref) && strings.HasSuffix(ref, ".md")
		if !isDoc && !hasKnownPrefix(ref) {
			continue
		}
		target := filepath.Join(root, filepath.FromSlash(ref))
		if isDoc && docRefs != nil {
			resolved, err := docRefs.Resolve(ref)
			if err == nil {
				target = resolved
			} else if _, e := os.Stat(target); e != nil {
				out = append(out, Issue{"error", "dead-reference", a.Source, err.Error()})
				continue
			}
		}
		if _, err := os.Stat(target); err != nil {
			out = append(out, Issue{"error", "dead-reference", a.Source, fmt.Sprintf("references missing path `%s`", ref)})
		}
	}
	// De-duplicate (a body may cite a path more than once).
	seen := map[string]bool{}
	uniq := out[:0]
	for _, i := range out {
		if !seen[i.Message] {
			seen[i.Message] = true
			uniq = append(uniq, i)
		}
	}
	return uniq
}

func hasKnownPrefix(ref string) bool {
	for _, p := range knownPrefixes {
		if strings.HasPrefix(ref, p) {
			return true
		}
	}
	return false
}

// ruleTopics are the topic folders under docs/rules/code/. A backticked
// `topic/slug` in an agent body is a rule reference and must resolve.
var ruleTopics = map[string]bool{
	"typescript": true, "naming": true, "contracts": true, "general": true,
	"services": true, "frontend": true, "content": true, "testing": true,
	"tooling": true, "automations": true,
}

var tickPattern = regexp.MustCompile("`([^`\\s]+)`")

// deadRuleIDs flags an agent that cites a code-rule id which has no rule file.
// It only judges tokens shaped like a rule reference (a known topic as the first
// segment); anything else (provider/model, core/src/...) is ignored.
func deadRuleIDs(root string, a *Agent) []Issue {
	var out []Issue
	seen := map[string]bool{}
	for _, m := range tickPattern.FindAllStringSubmatch(a.Body, -1) {
		tok := m[1]
		if seen[tok] {
			continue
		}
		seen[tok] = true
		relevant, ok := ruleIDResolvable(root, tok)
		if !relevant || ok {
			continue
		}
		out = append(out, Issue{"error", "dead-rule-id", a.Source,
			fmt.Sprintf("cites rule `%s` but no rule file resolves under docs/rules/code/", tok)})
	}
	return out
}

// ruleIDResolvable reports whether tok is a rule reference and whether it
// resolves. Forms: `topic/slug`, `topic/<file>.md`, `topic/<slug>/rule.md`.
func ruleIDResolvable(root, tok string) (relevant, ok bool) {
	parts := strings.Split(tok, "/")
	if len(parts) < 2 || !ruleTopics[parts[0]] {
		return false, true
	}
	base := filepath.Join(root, "docs", "rules", "code", filepath.FromSlash(parts[0]))
	switch {
	case len(parts) == 2 && strings.HasSuffix(parts[1], ".md"):
		_, err := os.Stat(filepath.Join(base, parts[1]))
		return true, err == nil
	case len(parts) == 2:
		if _, err := os.Stat(filepath.Join(base, parts[1], "rule.md")); err == nil {
			return true, true
		}
		_, err := os.Stat(filepath.Join(base, parts[1]+".md"))
		return true, err == nil
	case len(parts) == 3 && strings.HasSuffix(parts[2], ".md"):
		_, err := os.Stat(filepath.Join(base, parts[1], parts[2]))
		return true, err == nil
	}
	return false, true
}

// restatedRuleFingerprints are literal fragments of canonical code rules. Per
// docs/rules/code/automations/rule-enforcement-governance/rule.md clause 5, a
// rule MUST NOT be restated outside docs/rules/code/ — a pointer cannot drift,
// a copy can. An agent prompt that contains one of these is restating a rule.
var restatedRuleFingerprints = []string{
	"1<<n", "1 << n",
	"0-9 lifecycle", "never bit 31", "isdirty",
	"i-prefix for contract", "flags suffix (e prefix)",
	"no string union", "no optional field", "no boolean state",
	"as any", "as unknown", "double cast",
	"flags_extra", "entity.base.flags",
}

func restatedRules(a *Agent) []Issue {
	lower := strings.ToLower(a.Body)
	var out []Issue
	for _, fp := range restatedRuleFingerprints {
		if strings.Contains(lower, fp) {
			out = append(out, Issue{"error", "restated-rule", a.Source,
				fmt.Sprintf("body restates the code rule %q; point at docs/rules/code/README.md instead (governance clause 5)", fp)})
		}
	}
	return out
}

// orphanOutputs flags generated files with no canonical source.
func orphanOutputs(root string, known map[string]bool) []Issue {
	var out []Issue
	for _, dir := range []string{ClaudeDir, OpenCodeDir, CodexDir, AntigravityDir} {
		entries, err := os.ReadDir(filepath.Join(root, filepath.FromSlash(dir)))
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			name := strings.TrimSuffix(e.Name(), filepath.Ext(e.Name()))
			if !known[name] {
				out = append(out, Issue{"warn", "orphan-output", filepath.ToSlash(filepath.Join(dir, e.Name())),
					"generated file has no canonical source under " + CanonicalRoot})
			}
		}
	}
	return out
}

// Sync writes every generated file. With write=false it is a dry run.
func Sync(root string, write bool) ([]string, error) {
	canonical, err := LoadCanonical(root)
	if err != nil {
		return nil, err
	}
	var changed []string
	for _, a := range canonical {
		expected, err := Outputs(a)
		if err != nil {
			return nil, err
		}
		for _, rel := range sortedKeys(expected) {
			abs := filepath.Join(root, filepath.FromSlash(rel))
			cur, err := os.ReadFile(abs)
			if err == nil && string(cur) == expected[rel] {
				continue
			}
			changed = append(changed, rel)
			if !write {
				continue
			}
			if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
				return nil, err
			}
			if err := os.WriteFile(abs, []byte(expected[rel]), 0o644); err != nil {
				return nil, err
			}
		}
	}
	sort.Strings(changed)
	return changed, nil
}

func sortedKeys(m map[string]string) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
