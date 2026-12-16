// Package skills inventories harness skills and validates their canonical
// procedures, links, and checkout-bound instructions.
package skills

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"ogt/internal/docsindex"

	"gopkg.in/yaml.v3"
)

// Source is one harness skill directory, in precedence order (later wins on a
// duplicate id, matching OpenCode's discovery: .claude < .opencode).
type Source struct {
	Dir     string // repo-relative
	Harness string
}

// Sources are the project skill trees, lowest precedence first.
var Sources = []Source{
	{"skills", "collection"},
	{".claude/skills", "claude"},
	{".opencode/skills", "opencode"},
	{".grok/skills", "grok"},
	{".agents/plugins/orc/skills", "antigravity"},
}

var canonicalSkills = Source{"docs/skills", "canonical"}

// Skill is one discovered skill.
type Skill struct {
	ID          string `json:"id"`
	Name        string `json:"name,omitempty"`
	Source      string `json:"source"`
	Harness     string `json:"harness"`
	Path        string `json:"path"` // repo-relative SKILL.md / *.md
	Description string `json:"description,omitempty"`
	Body        string `json:"-"`
}

// Issue is one finding.
type Issue struct {
	Severity string `json:"severity"` // error | warning | info
	Code     string `json:"code"`
	Path     string `json:"path"`
	Message  string `json:"message"`
}

// Result is the outcome of a check.
type Result struct {
	Skills []Skill `json:"skills"`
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

var idPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Discover lists skills advertised by the harnesses under root.
func Discover(root string) ([]Skill, error) {
	return discover(root, Sources, true)
}

func discover(root string, sources []Source, flatMarkdown bool) ([]Skill, error) {
	var out []Skill
	for _, src := range sources {
		base := filepath.Join(root, filepath.FromSlash(src.Dir))
		entries, err := os.ReadDir(base)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".") || e.Name() == "_archive" {
				continue
			}
			rel := filepath.ToSlash(filepath.Join(src.Dir, e.Name()))
			abs := filepath.Join(base, e.Name())
			if e.IsDir() {
				doc := filepath.Join(abs, "SKILL.md")
				if _, err := os.Stat(doc); os.IsNotExist(err) {
					continue
				} else if err != nil {
					return nil, err
				}
				s, err := load(root, rel+"/SKILL.md", src, e.Name())
				if err != nil {
					return nil, err
				}
				out = append(out, *s)
				continue
			}
			if flatMarkdown && strings.HasSuffix(e.Name(), ".md") {
				id := strings.TrimSuffix(e.Name(), ".md")
				s, err := load(root, rel, src, id)
				if err != nil {
					return nil, err
				}
				out = append(out, *s)
			}
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ID != out[j].ID {
			return out[i].ID < out[j].ID
		}
		return out[i].Source < out[j].Source
	})
	return out, nil
}

func load(root, rel string, src Source, id string) (*Skill, error) {
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return nil, err
	}
	fm, body, _ := splitFrontmatter(string(data))
	var meta struct {
		Name        string `yaml:"name"`
		Description string `yaml:"description"`
	}
	_ = yaml.Unmarshal([]byte(fm), &meta)
	return &Skill{
		ID: id, Name: meta.Name, Source: src.Dir, Harness: src.Harness,
		Path: rel, Description: strings.Join(strings.Fields(meta.Description), " "), Body: body,
	}, nil
}

func splitFrontmatter(s string) (fm, body string, ok bool) {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	if !strings.HasPrefix(s, "---\n") {
		return "", s, false
	}
	rest := s[len("---\n"):]
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return "", s, false
	}
	fm = rest[:end]
	body = strings.TrimPrefix(rest[end+len("\n---"):], "\n")
	return fm, body, true
}

// Check inventories every skill and returns deterministic findings.
func Check(root string) (*Result, error) {
	all, err := Discover(root)
	if err != nil {
		return nil, err
	}
	canonical, err := discover(root, []Source{canonicalSkills}, false)
	if err != nil {
		return nil, err
	}
	all = append(all, canonical...)
	res := &Result{Skills: all}

	// Every skill resolves legacy addresses against the same checkout.
	docRefs, _ := docsindex.BuildDocReferenceIndex(filepath.Join(root, "docs"))
	type owner struct{ source string }
	seen := map[string]owner{}
	for _, s := range all {
		if s.Description == "" {
			res.add("error", "missing-description", s.Path,
				"no `description` in skill frontmatter")
		}
		if !idPattern.MatchString(s.ID) {
			res.add("warning", "bad-id", s.Path,
				fmt.Sprintf("id %q should be [a-z0-9-]", s.ID))
		}
		res.Issues = append(res.Issues, deadRefs(root, s.Path, s.Body, docRefs)...)
		if s.Source == canonicalSkills.Dir {
			continue
		}
		if prev, ok := seen[s.ID]; ok {
			res.add("warning", "duplicate-id", s.Path,
				fmt.Sprintf("id %q also in %s; %s/harness precedence decides which loads", s.ID, prev.source, s.Harness))
		} else {
			seen[s.ID] = owner{s.Source}
		}
	}
	if err := checkCheckoutDocs(root, res, docRefs); err != nil {
		return nil, err
	}

	// .agents/skills is a compatibility alias for .claude/skills in this repo.
	if fi, err := os.Lstat(filepath.Join(root, ".agents", "skills")); err == nil && fi.Mode()&os.ModeSymlink != 0 {
		res.add("info", "alias-source", ".agents/skills",
			"symlink aliasing .claude/skills; OpenCode discovers the same ids twice (harmless)")
	}
	checkAgentsSkillsManifest(root, res)
	return res, nil
}

func checkAgentsSkillsManifest(root string, res *Result) {
	const rel = ".agents/skills.json"
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(rel)))
	if err != nil {
		return
	}
	var manifest struct {
		Entries []struct {
			Path string `json:"path"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		res.add("error", "bad-skills-config", rel, fmt.Sprintf("invalid JSON: %v", err))
		return
	}
	for _, entry := range manifest.Entries {
		if entry.Path == "" {
			res.add("error", "bad-skills-config", rel, "entry missing `path`")
			continue
		}
		if strings.HasPrefix(entry.Path, "/") || strings.HasPrefix(entry.Path, "~/") {
			continue
		}
		target := filepath.Join(root, filepath.FromSlash(entry.Path))
		if info, err := os.Stat(target); err != nil || !info.IsDir() {
			res.add("error", "bad-skills-config", rel, fmt.Sprintf("entry path `%s` is not an existing directory", entry.Path))
		}
	}
}

func (r *Result) add(sev, code, path, msg string) {
	r.Issues = append(r.Issues, Issue{Severity: sev, Code: code, Path: path, Message: msg})
}

var tickRef = regexp.MustCompile("`((?:\\./)?[A-Za-z0-9_][A-Za-z0-9_./@-]*\\.md)`")
var linkedMarkdown = regexp.MustCompile(`\]\(([^)[:space:]]+\.md)(?:#[^)]*)?\)`)
var refPrefixes = []string{"docs/", "core/", "front/", "back/", "tools/", "scripts/", ".claude/", ".opencode/", ".grok/", ".agents/"}

func deadRefs(root, source, body string, docRefs *docsindex.DocReferenceIndex) []Issue {
	var out []Issue
	bad, err := docsindex.BrokenTaskReferences(root, source, body)
	if err != nil {
		out = append(out, Issue{"error", "task-reference-index", source, err.Error()})
	}
	keys := []string{}
	for ref := range bad {
		keys = append(keys, ref)
	}
	sort.Strings(keys)
	for _, ref := range keys {
		out = append(out, Issue{"error", "dead-reference", source, bad[ref]})
	}
	body = docsindex.ReferenceValidationBody(body)
	seen := map[string]bool{}
	for _, m := range tickRef.FindAllStringSubmatch(body, -1) {
		ref := strings.TrimPrefix(m[1], "./")
		if seen[ref] || strings.ContainsAny(ref, "*{}$") {
			continue
		}
		seen[ref] = true
		known := false
		for _, p := range refPrefixes {
			if strings.HasPrefix(ref, p) {
				known = true
				break
			}
		}
		isDoc := docsindex.IsDocsReference(filepath.Join(root, "docs"), ref)
		if !known && !isDoc {
			continue
		}
		target := filepath.Join(root, filepath.FromSlash(ref))
		if isDoc && docRefs != nil {
			resolved, err := docRefs.Resolve(ref)
			if err == nil {
				target = resolved
			} else if _, e := os.Stat(target); e != nil {
				out = append(out, Issue{"error", "dead-reference", source, err.Error()})
				continue
			}
		}
		if _, err := os.Stat(target); err != nil {
			out = append(out, Issue{"error", "dead-reference", source,
				fmt.Sprintf("references missing `%s`", ref)})
		}
	}
	for _, m := range linkedMarkdown.FindAllStringSubmatch(body, -1) {
		ref, err := url.Parse(m[1])
		if err != nil || ref.IsAbs() || ref.Host != "" || strings.HasPrefix(ref.Path, "/") {
			continue
		}
		target := filepath.Join(root, filepath.Dir(source), filepath.FromSlash(ref.Path))
		if _, err := os.Stat(target); err != nil {
			out = append(out, Issue{"error", "dead-reference", source,
				fmt.Sprintf("links to missing `%s`", m[1])})
		}
	}
	return out
}
