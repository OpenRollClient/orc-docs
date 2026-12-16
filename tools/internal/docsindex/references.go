package docsindex

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type ReferenceIssue struct {
	Source    string `json:"source"`
	Reference string `json:"reference"`
	Reason    string `json:"reason"`
}
type ReferenceAllowance struct {
	Source    string `json:"source"`
	Reference string `json:"reference"`
	Reason    string `json:"reason"`
}
type ReferenceReport struct {
	Files   int                  `json:"files"`
	Broken  []ReferenceIssue     `json:"broken"`
	Allowed []ReferenceIssue     `json:"allowed,omitempty"`
	Stale   []ReferenceAllowance `json:"stale,omitempty"`
	Stubs   []string             `json:"stubs"`
}

var referenceLink = regexp.MustCompile(`\]\(([^)#\s]+?\.md)(?:#[^)]*)?\)`)
var referenceTick = regexp.MustCompile("`([^`\\s]+?\\.md)`")
var referenceBare = regexp.MustCompile(`(?:^|[\s("'])((?:docs|core|front|back|tools)/[A-Za-z0-9._/-]+\.md)`)
var retiredReferenceLine = regexp.MustCompile(`(?i)\b(?:retire|retired|retiring)\b`)

// LoadReferenceAllowlist reads the checked-in list of intentional unresolved
// references. Each non-comment line is source, reference and reason separated by
// tabs. Matching is exact: a source that links a different missing target still
// fails strict validation.
func LoadReferenceAllowlist(path string) ([]ReferenceAllowance, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var entries []ReferenceAllowance
	seen := map[string]bool{}
	for i, raw := range strings.Split(string(data), "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) != 3 {
			return nil, fmt.Errorf("%s:%d: want source<TAB>reference<TAB>reason", path, i+1)
		}
		source := filepath.ToSlash(strings.TrimPrefix(strings.TrimSpace(fields[0]), "./"))
		reference := strings.TrimSpace(fields[1])
		reason := strings.TrimSpace(fields[2])
		if source == "" || reference == "" || reason == "" {
			return nil, fmt.Errorf("%s:%d: source, reference and reason are required", path, i+1)
		}
		clean := filepath.ToSlash(filepath.Clean(source))
		if filepath.IsAbs(source) || clean == ".." || strings.HasPrefix(clean, "../") {
			return nil, fmt.Errorf("%s:%d: source must stay inside the repository: %s", path, i+1, source)
		}
		key := source + "\x00" + reference
		if seen[key] {
			return nil, fmt.Errorf("%s:%d: duplicate allowlist entry for %s → %s", path, i+1, source, reference)
		}
		seen[key] = true
		entries = append(entries, ReferenceAllowance{Source: source, Reference: reference, Reason: reason})
	}
	return entries, nil
}

// ApplyReferenceAllowlist suppresses only exact source→reference pairs. Entries
// that no longer match anything are reported as stale so the list stays small.
func ApplyReferenceAllowlist(report ReferenceReport, entries []ReferenceAllowance) ReferenceReport {
	reasons := make(map[string]string, len(entries))
	for _, entry := range entries {
		reasons[entry.Source+"\x00"+entry.Reference] = entry.Reason
	}
	used := map[string]bool{}
	broken := []ReferenceIssue{}
	for _, issue := range report.Broken {
		key := issue.Source + "\x00" + issue.Reference
		if reason, ok := reasons[key]; ok {
			used[key] = true
			issue.Reason = reason
			report.Allowed = append(report.Allowed, issue)
			continue
		}
		broken = append(broken, issue)
	}
	report.Broken = broken
	for _, entry := range entries {
		if !used[entry.Source+"\x00"+entry.Reference] {
			report.Stale = append(report.Stale, entry)
		}
	}
	return report
}

// ReferenceValidationBody omits explicit retirement lines from existence checks.
// Keep line boundaries: a retirement marker never exempts an adjacent line.
func ReferenceValidationBody(body string) string {
	lines := strings.Split(body, "\n")
	for i, line := range lines {
		if retiredReferenceLine.MatchString(line) {
			lines[i] = ""
		}
	}
	return strings.Join(lines, "\n")
}

// CheckReferences retains docs-doctor's historical scope and exclusions. Task
// reference resolution is shared with the structural and harness validators.
func CheckReferences(root string) (ReferenceReport, error) {
	report := ReferenceReport{Broken: []ReferenceIssue{}, Stubs: []string{}}
	root, err := filepath.Abs(root)
	if err != nil {
		return report, err
	}
	x, err := BuildTaskReferenceIndex(filepath.Join(root, "docs"))
	if err != nil {
		return report, err
	}
	lookup, err := BuildDocReferenceIndex(x.DocsRoot)
	if err != nil {
		return report, err
	}
	roots := []string{"AGENTS.md", "CLAUDE.md", "docs", ".omo", ".claude/skills", "core/ast-grep/rules", "front/ast-grep/rules"}
	skips := []string{"docs/skills", "docs/agents", "docs/teams", "docs/project/cleanup", "docs/feature/project/cleanup", ".omo/run-continuation"}
	var files []string
	for _, start := range roots {
		p := filepath.Join(root, filepath.FromSlash(start))
		info, e := os.Stat(p)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return report, e
		}
		if !info.IsDir() {
			files = append(files, p)
			continue
		}
		e = filepath.WalkDir(p, func(path string, d os.DirEntry, e error) error {
			if e != nil {
				return e
			}
			rel, _ := filepath.Rel(root, path)
			rel = filepath.ToSlash(rel)
			for _, skip := range skips {
				if rel == skip || strings.HasPrefix(rel, skip+"/") {
					if d.IsDir() {
						return filepath.SkipDir
					}
					return nil
				}
			}
			if !d.IsDir() && (strings.HasSuffix(path, ".md") || strings.HasSuffix(path, ".yml")) {
				files = append(files, path)
			}
			return nil
		})
		if e != nil {
			return report, e
		}
	}
	sort.Strings(files)
	report.Files = len(files)
	for _, file := range files {
		data, e := os.ReadFile(file)
		if e != nil {
			return report, e
		}
		body := string(data)
		source, _ := filepath.Rel(root, file)
		source = filepath.ToSlash(source)
		lines := 0
		for _, line := range strings.Split(body, "\n") {
			if strings.TrimSpace(line) != "" {
				lines++
			}
		}
		if strings.HasPrefix(source, "docs/") && lines <= 10 {
			report.Stubs = append(report.Stubs, fmt.Sprintf("%s (%d lines)", source, lines))
		}
		patterns := []*regexp.Regexp{referenceLink, referenceTick}
		if !strings.HasSuffix(file, ".md") {
			patterns = append(patterns, referenceBare)
		}
		refs := map[string]bool{}
		body = ReferenceValidationBody(body)
		for _, pattern := range patterns {
			for _, m := range pattern.FindAllStringSubmatch(body, -1) {
				ref, e := url.PathUnescape(m[1])
				if e != nil {
					continue
				}
				ref = strings.TrimPrefix(ref, "./")
				if strings.HasPrefix(ref, "http") || strings.Contains(ref, "*") {
					continue
				}
				if strings.HasPrefix(ref, TaskRefPrefix) {
					if strings.ContainsAny(strings.TrimPrefix(ref, TaskRefPrefix), "<>{}") {
						continue
					}
				} else if strings.Contains(ref, "<") {
					continue
				}
				if strings.Contains(ref, "/") {
					refs[ref] = true
				}
			}
		}
		ordered := []string{}
		for ref := range refs {
			ordered = append(ordered, ref)
		}
		sort.Strings(ordered)
		for _, ref := range ordered {
			reason := ""
			if strings.HasPrefix(ref, TaskRefPrefix) {
				if _, e := x.Resolve(file, ref); e != nil {
					reason = e.Error()
				}
			} else {
				target, resolveErr := lookup.ResolveReference(file, ref)
				if resolveErr != nil && !strings.HasPrefix(ref, "docs/") && !strings.HasPrefix(ref, "feature/") {
					candidate := filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(ref, "/")))
					if strings.HasPrefix(ref, "../") {
						candidate = filepath.Clean(filepath.Join(filepath.Dir(file), ref))
					}
					rel, e := filepath.Rel(root, candidate)
					if e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && docsContains(root, candidate) {
						if _, e = os.Stat(candidate); e == nil {
							target = candidate
							resolveErr = nil
						}
					}
				}
				if resolveErr != nil {
					reason = resolveErr.Error()
				} else if _, e := os.Stat(target); e != nil {
					reason = "target does not exist"
				}
			}
			if reason != "" {
				report.Broken = append(report.Broken, ReferenceIssue{source, ref, reason})
			}
		}
	}
	return report, nil
}
