package docsindex

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// FindTaskDir resolves a docs-root address or a task slug under its owning epic.
func FindTaskDir(docsRoot, epicAbs, taskRef string) (taskAbs string, status, slug string, err error) {
	if taskRef == "" {
		return "", "", "", fmt.Errorf("task path is required")
	}
	// Full addresses are anchored at docs; a bare leaf is a task identifier in this epic.
	var candidates []string
	if !strings.ContainsAny(taskRef, "/\\") && taskRef != "." && taskRef != ".." {
		for _, st := range TodoStatuses {
			candidates = append(candidates, filepath.Join(epicAbs, ".todo", st, taskRef))
		}
	} else {
		path, e := ResolvePath(filepath.Dir(docsRoot), docsRoot, taskRef)
		if e != nil {
			return "", "", "", e
		}
		candidates = []string{path}
	}
	var matches []string
	seen := map[string]bool{}
	for _, c := range candidates {
		c, _ = filepath.Abs(c)
		if seen[c] || !docsContains(docsRoot, c) {
			continue
		}
		seen[c] = true
		if isDir(c) && fileExists(filepath.Join(c, TaskRequired)) {
			status, slug, err = parseTaskPath(c)
			if err == nil {
				matches = append(matches, c)
			}
			continue
		}
		// allow move of incomplete tasks (dir exists without task.md)
		if isDir(c) {
			status, slug, err = parseTaskPath(c)
			if err == nil {
				matches = append(matches, c)
			}
		}
	}
	if len(matches) > 1 {
		return "", "", "", fmt.Errorf("ambiguous task %q: %v; use its full docs path", taskRef, matches)
	}
	if len(matches) == 1 {
		status, slug, err = parseTaskPath(matches[0])
		return matches[0], status, slug, err
	}
	return "", "", "", fmt.Errorf("task not found: %s", taskRef)
}

func parseTaskPath(taskAbs string) (status, slug string, err error) {
	// .../.todo/<status>/<slug>
	slug = filepath.Base(taskAbs)
	statusDir := filepath.Dir(taskAbs)
	status = filepath.Base(statusDir)
	todoDir := filepath.Dir(statusDir)
	if filepath.Base(todoDir) != ".todo" {
		return "", "", fmt.Errorf("not under .todo/: %s", taskAbs)
	}
	if !isTodoStatus(status) {
		return "", "", fmt.Errorf("unknown status column %q", status)
	}
	return status, slug, nil
}

// MoveTask moves a task folder to a new status column (same slug).
func MoveTask(taskAbs, newStatus string, dryRun bool) (from, to string, err error) {
	if !isTodoStatus(newStatus) {
		return "", "", fmt.Errorf("unknown status %q (want one of %v)", newStatus, TodoStatuses)
	}
	oldStatus, slug, err := parseTaskPath(taskAbs)
	if err != nil {
		return "", "", err
	}
	if oldStatus == newStatus {
		return taskAbs, taskAbs, fmt.Errorf("already in status %s", newStatus)
	}
	todoRoot := filepath.Dir(filepath.Dir(taskAbs))
	destDir := filepath.Join(todoRoot, newStatus)
	dest := filepath.Join(destDir, slug)
	if isDir(dest) {
		return taskAbs, dest, fmt.Errorf("destination already exists: %s", dest)
	}
	if dryRun {
		return taskAbs, dest, denySwarm(taskAbs)
	}
	unlock, err := lockCoord(taskAbs)
	if err != nil {
		return taskAbs, dest, err
	}
	defer func() { unlock() }()
	if err = denySwarm(taskAbs); err != nil {
		return taskAbs, dest, err
	}
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return taskAbs, dest, err
	}
	if err := os.Rename(taskAbs, dest); err != nil {
		return taskAbs, dest, err
	}
	// The temporary lock directory moved with the task.
	unlock = func() { _ = os.Remove(filepath.Join(dest, ".swarm.lock")) }
	// prune empty old status dir (best effort)
	_ = os.Remove(filepath.Dir(taskAbs))
	return taskAbs, dest, nil
}

// moveTransitions is the allowed task-column transition map. The lifecycle is
// draft -> pending (human approval) -> in-progress -> done-in-review ->
// done (human approval) -> done-and-shipped. blocked is reachable from every
// active column and returns to pending/in-progress. Terminal dispositions are
// exits for the human.
var moveTransitions = map[string][]string{
	"draft":            {"pending", "rejected", "archived"},
	"pending":          {"in-progress", "blocked", "done-in-review", "draft", "rejected", "archived"},
	"blocked":          {"pending", "in-progress", "rejected", "archived"},
	"in-progress":      {"done-in-review", "blocked", "pending", "rejected", "archived"},
	"done-in-review":   {"in-progress", "blocked", "done", "pending", "rejected", "archived"},
	"done":             {"done-and-shipped", "in-progress", "pending", "closed", "rejected", "archived"},
	"done-and-shipped": {"closed", "archived"},
	"rejected":         {"draft", "archived"},
	"closed":           {"archived"},
	"archived":         {},
}

// humanOnlyTransitions are transitions only the human performs (or orders).
// Any transition to rejected/archived/closed is human-only regardless of this
// map; the map holds the non-terminal human gates.
var humanOnlyTransitions = map[string]map[string]bool{
	"draft":            {"pending": true},
	"pending":          {"draft": true},
	"blocked":          {},
	"in-progress":      {"pending": true},
	"done-in-review":   {"done": true, "pending": true},
	"done":             {"done-and-shipped": true, "in-progress": true, "pending": true},
	"done-and-shipped": {},
	"rejected":         {"draft": true},
	"closed":           {},
	"archived":         {},
}

// ValidateTransition checks the lifecycle map before a column move. approved
// records that the human performed or ordered a human-only transition; the
// tool cannot verify the actor, so the docs, guard and verifier carry that law.
func ValidateTransition(from, to string, approved bool) error {
	targets, ok := moveTransitions[from]
	if !ok {
		return fmt.Errorf("unknown current status %q", from)
	}
	allowed := false
	for _, t := range targets {
		if t == to {
			allowed = true
			break
		}
	}
	if !allowed {
		return fmt.Errorf("cannot move %s -> %s (allowed from %s: %s)", from, to, from, strings.Join(targets, ", "))
	}
	if humanOnly(from, to) && !approved {
		return fmt.Errorf("moving %s -> %s is a human decision; human moves it, or an agent re-runs with --approved after the human ordered it", from, to)
	}
	return nil
}

func humanOnly(from, to string) bool {
	if to == "rejected" || to == "archived" || to == "closed" {
		return true
	}
	if set, ok := humanOnlyTransitions[from]; ok {
		return set[to]
	}
	return false
}
