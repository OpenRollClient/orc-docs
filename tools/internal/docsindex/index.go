// Package docsindex walks docs/ for epics (feature.md) and in-folder .todo boards.
package docsindex

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	kanban "github.com/OpenRollClient/markdown-kanban"
)

// AreaRoots are stable top-level docs/ directories (atlas — rarely change).
var AreaRoots = []string{
	"business", "core", "feature", "front", "glossary", "guides", "legal",
	"marketing", "project", "rules", "skills", "teams", "technical",
	"agents", "fondoaudiovisual", "resources",
}

// TodoStatuses and ActiveTodoStatuses share the standalone board workflow.
var TodoStatuses = kanban.ColumnNames(kanban.DefaultColumns(), false)
var ActiveTodoStatuses = kanban.ColumnNames(kanban.DefaultColumns(), true)

// RoleFiles are product-role filenames at an epic root.
var RoleFiles = kanban.RoleFiles()

// TaskRequired is the only required file inside a task folder.
const TaskRequired = kanban.TaskFilename

// Epic is a feature root (folder with feature.md or other epic marker).
type Epic struct {
	Path       string          `json:"path"` // relative to docs/ or absolute display path
	RelDocs    string          `json:"relDocs"`
	HasFeature bool            `json:"hasFeature"`
	Roles      map[string]bool `json:"roles"`
	HasTodo    bool            `json:"hasTodo"`
	TodoCounts map[string]int  `json:"todoCounts,omitempty"`
}

// Task is one .todo/<status>/<slug>/ issue.
type Task struct {
	Path        string   `json:"path"`
	RelDocs     string   `json:"relDocs"`
	Status      string   `json:"status"`
	Slug        string   `json:"slug"`
	HasTask     bool     `json:"hasTaskMd"`
	Files       []string `json:"files,omitempty"`
	HasAssets   bool     `json:"hasAssets"`
	HasRefs     bool     `json:"hasReferences"`
	Title       string   `json:"title,omitempty"`
	Description string   `json:"description,omitempty"`
}

// DetectRoots finds monorepo root (directory containing docs/ and core/).
func DetectRoots(explicit string) (orcRoot, docsRoot string, err error) {
	if explicit != "" {
		root, err := filepath.Abs(explicit)
		if err != nil {
			return "", "", err
		}
		docs := filepath.Join(root, "docs")
		if isDir(docs) {
			return root, docs, nil
		}
		return "", "", fmt.Errorf("docs/ not found under --root %s", root)
	}
	wd, err := os.Getwd()
	if err != nil {
		return "", "", err
	}
	dir := wd
	for {
		docs := filepath.Join(dir, "docs")
		if _, boundary := os.Stat(filepath.Join(dir, ".git")); boundary == nil {
			if isDir(docs) {
				return dir, docs, nil
			}
			return "", "", fmt.Errorf("this checkout has no docs directory: %s; refusing to read an enclosing checkout", dir)
		}
		core := filepath.Join(dir, "core")
		if isDir(docs) && (isDir(core) || isDir(filepath.Join(dir, "tools"))) {
			return dir, docs, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", "", fmt.Errorf("could not find ORC root (need docs/); set --root")
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func isTodoStatus(name string) bool {
	for _, s := range TodoStatuses {
		if s == name {
			return true
		}
	}
	return false
}

// ListAreas returns area roots that exist under docs/.
func ListAreas(docsRoot string) []string {
	var out []string
	for _, a := range AreaRoots {
		if isDir(filepath.Join(docsRoot, a)) {
			out = append(out, a)
		}
	}
	// also pick up any other top-level dirs not in the atlas
	entries, err := os.ReadDir(docsRoot)
	if err != nil {
		return out
	}
	known := map[string]bool{}
	for _, a := range out {
		known[a] = true
	}
	for _, e := range entries {
		if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		if !known[e.Name()] {
			out = append(out, e.Name())
		}
	}
	sort.Strings(out)
	return out
}

// ResolvePath accepts docs-root addresses with an optional docs/ namespace.
// No scope is ever interpreted relative to the process working directory.
func ResolvePath(orcRoot, docsRoot, userPath string) (string, error) {
	p, err := DocsAddressPath(docsRoot, userPath)
	if err != nil {
		return "", err
	}
	if isDir(p) && docsContains(docsRoot, p) {
		return p, nil
	}
	x, err := BuildDocReferenceIndex(docsRoot)
	if err != nil {
		return "", err
	}
	p, err = x.Resolve(userPath)
	if err != nil {
		return "", err
	}
	if isDir(p) {
		return p, nil
	}
	return "", fmt.Errorf("docs path not found or outside docs/: %s", userPath)
}

// DocsAddressPath interprets every address inside the selected checkout's docs.
// It never searches a document parent, the process CWD, or the main checkout.
func DocsAddressPath(docsRoot, address string) (string, error) {
	root, err := filepath.Abs(docsRoot)
	if err != nil {
		return "", err
	}
	if address == "" || address == "docs" || address == "docs/" {
		return root, nil
	}
	if strings.Contains(address, "\\") {
		return "", fmt.Errorf("docs addresses use forward slashes: %s", address)
	}
	for _, part := range strings.Split(filepath.ToSlash(address), "/") {
		if part == "." || part == ".." {
			return "", fmt.Errorf("docs addresses cannot use dot-relative segments: %s", address)
		}
	}
	path := address
	if !filepath.IsAbs(path) {
		path = filepath.Join(root, filepath.FromSlash(strings.TrimPrefix(address, "docs/")))
	}
	rel, err := filepath.Rel(root, path)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("address is outside this checkout's docs: %s", address)
	}
	return path, nil
}

// IsDocsReference recognizes namespaces from actual docs folders, including new areas.
func IsDocsReference(docsRoot, reference string) bool {
	if strings.HasPrefix(reference, "docs/") {
		return true
	}
	first, _, hasSlash := strings.Cut(reference, "/")
	return hasSlash && !strings.HasPrefix(first, ".") && (docLayoutAreas[first] || isDir(filepath.Join(docsRoot, first)))
}

func docsContains(docsRoot, candidate string) bool {
	root, err := filepath.EvalSymlinks(docsRoot)
	if err != nil {
		return false
	}
	path, err := filepath.EvalSymlinks(candidate)
	if err != nil {
		return false
	}
	root, _ = filepath.Abs(root)
	path, _ = filepath.Abs(path)
	rel, err := filepath.Rel(root, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func relDocs(docsRoot, abs string) string {
	rel, err := filepath.Rel(docsRoot, abs)
	if err != nil {
		return abs
	}
	return filepath.ToSlash(rel)
}

// IsEpicRoot reports whether dir looks like a feature/epic root.
func IsEpicRoot(dir string) bool {
	if fileExists(filepath.Join(dir, "feature.md")) {
		return true
	}
	// has .todo board
	if isDir(filepath.Join(dir, ".todo")) {
		return true
	}
	// any other role file without being a pure support dir name
	base := filepath.Base(dir)
	if base == "assets" || base == "references" || base == "e2e" || strings.HasPrefix(base, ".") {
		return false
	}
	for _, r := range RoleFiles {
		if r == "feature.md" || r == "README.md" {
			continue
		}
		if fileExists(filepath.Join(dir, r)) {
			return true
		}
	}
	return false
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// ReadEpic fills role flags and optional todo counts.
func ReadEpic(docsRoot, abs string, withTodo bool) Epic {
	e := Epic{
		Path:       abs,
		RelDocs:    relDocs(docsRoot, abs),
		HasFeature: fileExists(filepath.Join(abs, "feature.md")),
		Roles:      map[string]bool{},
		HasTodo:    isDir(filepath.Join(abs, ".todo")),
	}
	for _, r := range RoleFiles {
		e.Roles[r] = fileExists(filepath.Join(abs, r))
	}
	if withTodo && e.HasTodo {
		e.TodoCounts = CountTodos(abs)
	}
	return e
}

// CountTodos returns counts per status column for an epic's .todo.
func CountTodos(epicAbs string) map[string]int {
	out := map[string]int{}
	todoRoot := filepath.Join(epicAbs, ".todo")
	for _, st := range TodoStatuses {
		dir := filepath.Join(todoRoot, st)
		if !isDir(dir) {
			continue
		}
		n := 0
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
				n++
			}
		}
		if n > 0 {
			out[st] = n
		}
	}
	return out
}

// ListProduct lists non-dot files and dirs at path (product surface).
func ListProduct(dir string) (files, dirs []string, err error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, nil, err
	}
	for _, e := range entries {
		name := e.Name()
		if strings.HasPrefix(name, ".") {
			continue
		}
		if e.IsDir() {
			dirs = append(dirs, name)
		} else {
			files = append(files, name)
		}
	}
	sort.Strings(files)
	sort.Strings(dirs)
	return files, dirs, nil
}

// WalkEpics finds epic roots under rootAbs (depth-limited).
func WalkEpics(docsRoot, rootAbs string, maxDepth int) ([]Epic, error) {
	var out []Epic
	var walk func(string, int) error
	walk = func(dir string, depth int) error {
		if maxDepth > 0 && depth > maxDepth {
			return nil
		}
		base := filepath.Base(dir)
		if base == ".todo" || ((base == "assets" || base == "references" || base == "e2e") && !IsEpicRoot(dir)) {
			return nil
		}
		if IsEpicRoot(dir) {
			out = append(out, ReadEpic(docsRoot, dir, true))
		}
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil
		}
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			name := e.Name()
			if (name == "assets" || name == "references" || name == "e2e") && !IsEpicRoot(filepath.Join(dir, name)) {
				continue
			}
			if err := walk(filepath.Join(dir, name), depth+1); err != nil {
				return err
			}
		}
		return nil
	}
	// if root itself is docs/, don't mark docs as epic
	if filepath.Clean(rootAbs) == filepath.Clean(docsRoot) {
		entries, err := os.ReadDir(rootAbs)
		if err != nil {
			return nil, err
		}
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			_ = walk(filepath.Join(rootAbs, e.Name()), 1)
		}
	} else {
		if err := walk(rootAbs, 0); err != nil {
			return nil, err
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].RelDocs < out[j].RelDocs })
	return out, nil
}

// ListTasks lists tasks under epicAbs/.todo for given statuses (empty = active set).
func ListTasks(docsRoot, epicAbs string, statuses []string, includeAll bool) ([]Task, error) {
	todoRoot := filepath.Join(epicAbs, ".todo")
	if !isDir(todoRoot) {
		return nil, nil
	}
	if includeAll {
		statuses = TodoStatuses
	} else if len(statuses) == 0 {
		statuses = ActiveTodoStatuses
	}
	var out []Task
	for _, st := range statuses {
		if !isTodoStatus(st) {
			continue
		}
		col := filepath.Join(todoRoot, st)
		if !isDir(col) {
			continue
		}
		entries, err := os.ReadDir(col)
		if err != nil {
			continue
		}
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			taskDir := filepath.Join(col, e.Name())
			t := readTask(docsRoot, taskDir, st, e.Name())
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Status != out[j].Status {
			return out[i].Status < out[j].Status
		}
		return out[i].Slug < out[j].Slug
	})
	return out, nil
}

// ListTasksRecursive walks epics under path and collects todos.
func ListTasksRecursive(docsRoot, rootAbs string, statuses []string, includeAll bool, maxDepth int) ([]Task, error) {
	epics, err := WalkEpics(docsRoot, rootAbs, maxDepth)
	if err != nil {
		return nil, err
	}
	// also include root if it is an epic
	if IsEpicRoot(rootAbs) {
		found := false
		rel := relDocs(docsRoot, rootAbs)
		for _, e := range epics {
			if e.RelDocs == rel {
				found = true
				break
			}
		}
		if !found {
			epics = append([]Epic{ReadEpic(docsRoot, rootAbs, false)}, epics...)
		}
	}
	var out []Task
	seen := map[string]bool{}
	for _, e := range epics {
		tasks, err := ListTasks(docsRoot, e.Path, statuses, includeAll)
		if err != nil {
			continue
		}
		for _, t := range tasks {
			if seen[t.Path] {
				continue
			}
			seen[t.Path] = true
			out = append(out, t)
		}
	}
	return out, nil
}

func readTask(docsRoot, taskDir, status, slug string) Task {
	t := Task{
		Path:      taskDir,
		RelDocs:   relDocs(docsRoot, taskDir),
		Status:    status,
		Slug:      slug,
		HasTask:   fileExists(filepath.Join(taskDir, TaskRequired)),
		HasAssets: isDir(filepath.Join(taskDir, "assets")),
		HasRefs:   isDir(filepath.Join(taskDir, "references")),
	}
	entries, err := os.ReadDir(taskDir)
	if err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				t.Files = append(t.Files, e.Name())
			}
		}
		sort.Strings(t.Files)
	}
	return t
}

// ValidTodoStatus reports whether s is a known column.
func ValidTodoStatus(s string) bool {
	return isTodoStatus(s)
}

// JSON helpers for CLI.
func EncodeJSON(v any) ([]byte, error) {
	return json.MarshalIndent(v, "", "  ")
}

var (
	titleRegex    = regexp.MustCompile(`(?m)^#\s+(.+)$`)
	whyRegex      = regexp.MustCompile(`(?s)## Why this exists\s+([^\n#]+)`)
	outcomeRegex  = regexp.MustCompile(`(?m)\*\*Outcome:\*\*\s+([^\n]+)`)
	descendsRegex = regexp.MustCompile(`(?m)\*\*Descends from:\*\*\s+([^\n]+)`)
	whatRegex     = regexp.MustCompile(`(?s)## What to build\s+([^\n#]+)`)
	spacesRegex   = regexp.MustCompile(`\s+`)
)

// CleanMarkdownCell sanitizes a string for display in Markdown table cells.
func CleanMarkdownCell(text string, maxLen int) string {
	if text == "" {
		return ""
	}
	text = strings.ReplaceAll(text, "\r", " ")
	text = strings.ReplaceAll(text, "\n", " ")
	text = strings.ReplaceAll(text, "|", "\\|")
	text = spacesRegex.ReplaceAllString(text, " ")
	text = strings.TrimSpace(text)
	if maxLen > 0 && len(text) > maxLen {
		if maxLen > 3 {
			text = text[:maxLen-3] + "..."
		} else {
			text = text[:maxLen]
		}
	}
	return text
}

// ParseTaskMarkdown extracts a Title and short Description from task.md content.
func ParseTaskMarkdown(content, fallbackSlug string) (title, desc string) {
	if m := titleRegex.FindStringSubmatch(content); len(m) > 1 {
		title = CleanMarkdownCell(m[1], 0)
	} else {
		title = fallbackSlug
	}

	if m := whyRegex.FindStringSubmatch(content); len(m) > 1 && len(strings.TrimSpace(m[1])) > 15 {
		desc = m[1]
	} else if m := outcomeRegex.FindStringSubmatch(content); len(m) > 1 && len(strings.TrimSpace(m[1])) > 15 {
		desc = m[1]
	} else if m := descendsRegex.FindStringSubmatch(content); len(m) > 1 && len(strings.TrimSpace(m[1])) > 15 {
		desc = m[1]
	} else if m := whatRegex.FindStringSubmatch(content); len(m) > 1 && len(strings.TrimSpace(m[1])) > 15 {
		desc = m[1]
	} else {
		lines := strings.Split(content, "\n")
		inFm := false
		for _, line := range lines {
			trimmed := strings.TrimSpace(line)
			if trimmed == "---" {
				inFm = !inFm
				continue
			}
			if inFm || trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			if strings.HasPrefix(trimmed, "updated:") || strings.HasPrefix(trimmed, "owner:") {
				continue
			}
			desc = trimmed
			break
		}
	}

	desc = CleanMarkdownCell(desc, 175)
	return title, desc
}

// LoadDetails reads task.md and populates Title and Description.
func (t *Task) LoadDetails() {
	if !t.HasTask {
		t.Title = t.Slug
		return
	}
	content, err := os.ReadFile(filepath.Join(t.Path, TaskRequired))
	if err != nil {
		t.Title = t.Slug
		return
	}
	t.Title, t.Description = ParseTaskMarkdown(string(content), t.Slug)
}

// LoadAllTaskDetails populates Title and Description for a slice of tasks.
func LoadAllTaskDetails(tasks []Task) {
	for i := range tasks {
		tasks[i].LoadDetails()
	}
}
