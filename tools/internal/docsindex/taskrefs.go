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

const TaskRefPrefix = "<task>/"

// TaskReferenceIndex is derived from current task folders, never a maintained registry.
type TaskReferenceIndex struct {
	DocsRoot   string
	Tasks      []Task
	bySlug     map[string][]Task
	byIdentity map[string][]Task
}

func BuildTaskReferenceIndex(docsRoot string) (*TaskReferenceIndex, error) {
	root, err := filepath.Abs(docsRoot)
	if err != nil {
		return nil, err
	}
	tasks, err := ListTasksRecursive(root, root, nil, true, 0)
	if err != nil {
		return nil, err
	}
	x := &TaskReferenceIndex{DocsRoot: root, Tasks: tasks, bySlug: map[string][]Task{}, byIdentity: map[string][]Task{}}
	for _, task := range tasks {
		epic, _, _ := strings.Cut(task.RelDocs, "/.todo/")
		id := epic + "/" + task.Slug
		x.bySlug[task.Slug] = append(x.bySlug[task.Slug], task)
		x.byIdentity[id] = append(x.byIdentity[id], task)
	}
	return x, nil
}

func taskEpic(task Task) string { epic, _, _ := strings.Cut(task.RelDocs, "/.todo/"); return epic }

func (x *TaskReferenceIndex) sourceEpic(source string) string {
	if !filepath.IsAbs(source) {
		path, err := DocsAddressPath(x.DocsRoot, source)
		if err != nil {
			return ""
		}
		source = path
	}
	rel, err := filepath.Rel(x.DocsRoot, source)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return ""
	}
	if epic, _, ok := strings.Cut(filepath.ToSlash(rel), "/.todo/"); ok {
		return epic
	}
	for dir := filepath.Dir(source); dir != x.DocsRoot && dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		if IsEpicRoot(dir) {
			return relDocs(x.DocsRoot, dir)
		}
	}
	return ""
}

func oneTask(matches []Task, ref string) (Task, error) {
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) == 0 {
		return Task{}, fmt.Errorf("task not found: %s", ref)
	}
	paths := []string{}
	for _, task := range matches {
		paths = append(paths, task.RelDocs)
	}
	sort.Strings(paths)
	return Task{}, fmt.Errorf("ambiguous task reference %s: %s", ref, strings.Join(paths, ", "))
}

func (x *TaskReferenceIndex) selectTask(source, body string) (Task, string, error) {
	// Qualified form: <task>/<docs-relative-epic>/<slug>/<companion>.
	qualified := ""
	for id := range x.byIdentity {
		if strings.HasPrefix(body, id+"/") && len(id) > len(qualified) {
			qualified = id
		}
	}
	if qualified != "" {
		task, err := oneTask(x.byIdentity[qualified], qualified)
		return task, strings.TrimPrefix(body, qualified+"/"), err
	}
	slug, companion, ok := strings.Cut(body, "/")
	if !ok {
		companion = TaskRequired
	}
	if epic := x.sourceEpic(source); epic != "" {
		if local := x.byIdentity[epic+"/"+slug]; len(local) > 0 {
			task, err := oneTask(local, slug)
			return task, companion, err
		}
	}
	task, err := oneTask(x.bySlug[slug], slug)
	return task, companion, err
}

// Resolve supports a short slug and, when needed, an epic-qualified identity.
func (x *TaskReferenceIndex) Resolve(source, reference string) (string, error) {
	ref, err := url.PathUnescape(reference)
	if err != nil {
		return "", err
	}
	ref, _, _ = strings.Cut(ref, "#")
	if !strings.HasPrefix(ref, TaskRefPrefix) {
		return "", fmt.Errorf("not a task reference: %s", reference)
	}
	task, companion, err := x.selectTask(source, strings.TrimPrefix(ref, TaskRefPrefix))
	if err != nil {
		return "", err
	}
	if companion == "" || filepath.IsAbs(companion) || strings.Contains(companion, "\\") {
		return "", fmt.Errorf("invalid task companion: %s", companion)
	}
	for _, part := range strings.Split(companion, "/") {
		if part == ".." {
			return "", fmt.Errorf("task reference escapes its folder: %s", reference)
		}
	}
	target := filepath.Join(task.Path, filepath.FromSlash(companion))
	if _, err := os.Stat(target); err != nil {
		return "", fmt.Errorf("missing task companion %s at %s", reference, target)
	}
	resolved, err := filepath.EvalSymlinks(target)
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(task.Path, resolved)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("task companion resolves outside its folder: %s", reference)
	}
	return target, nil
}

func (x *TaskReferenceIndex) canonical(source string, task Task, companion string) string {
	ref := TaskRefPrefix + task.Slug + "/" + companion
	selected, _, err := x.selectTask(source, task.Slug+"/"+companion)
	if err == nil && selected.Path == task.Path {
		return ref
	}
	return TaskRefPrefix + taskEpic(task) + "/" + task.Slug + "/" + companion
}

// Rewrite replaces status-bearing addresses or old task-leaf addresses only when
// the current task and requested companion resolve unambiguously.
func (x *TaskReferenceIndex) Rewrite(source, reference string) (string, bool, error) {
	ref, err := url.PathUnescape(reference)
	if err != nil {
		return reference, false, err
	}
	plain, anchor, _ := strings.Cut(ref, "#")
	clean := strings.TrimPrefix(plain, "./")
	var task Task
	var companion string
	if strings.HasPrefix(plain, TaskRefPrefix) {
		return reference, false, nil
	}
	if before, after, ok := strings.Cut(clean, ".todo/"); ok {
		parts := strings.Split(after, "/")
		if len(parts) < 3 {
			return reference, false, nil
		}
		companion = strings.Join(parts[2:], "/")
		epic := strings.TrimSuffix(strings.TrimPrefix(before, "docs/"), "/")
		if epic == "" {
			epic = x.sourceEpic(source)
		}
		task, err = oneTask(x.byIdentity[epic+"/"+parts[1]], parts[1])
	} else {
		slug, rest, ok := strings.Cut(clean, "/")
		if !ok || len(x.bySlug[slug]) == 0 {
			return reference, false, nil
		}
		task, companion, err = x.selectTask(source, slug+"/"+rest)
	}
	if err != nil {
		return reference, false, err
	}
	newRef := x.canonical(source, task, companion)
	if _, err = x.Resolve(source, newRef); err != nil {
		return reference, false, err
	}
	if anchor != "" {
		newRef += "#" + anchor
	}
	return newRef, newRef != reference, nil
}

// BrokenTaskReferences is shared by harness validators, so task refs are checked,
// not excluded as template text merely because they contain angle brackets.
func BrokenTaskReferences(root, source, body string) (map[string]string, error) {
	body = ReferenceValidationBody(body)
	bad := map[string]string{}
	if !strings.Contains(body, TaskRefPrefix) && !strings.Contains(strings.ToLower(body), "%3ctask%3e/") {
		return bad, nil
	}
	x, err := BuildTaskReferenceIndex(filepath.Join(root, "docs"))
	if err != nil {
		return nil, err
	}
	for _, pattern := range []*regexp.Regexp{docLinkPattern, docSpanPattern} {
		for _, m := range pattern.FindAllStringSubmatch(body, -1) {
			ref, err := url.PathUnescape(m[1])
			if err != nil || !strings.HasPrefix(ref, TaskRefPrefix) || ref == TaskRefPrefix {
				continue
			}
			if strings.ContainsAny(strings.TrimPrefix(ref, TaskRefPrefix), "<>*{}") {
				continue
			}
			if _, err = x.Resolve(source, ref); err != nil {
				bad[ref] = err.Error()
			}
		}
	}
	return bad, nil
}
