package docsindex

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// GuardIssue is one structural or policy finding.
type GuardIssue struct {
	Severity string `json:"severity"` // error | warning
	Path     string `json:"path"`
	Code     string `json:"code"`
	Message  string `json:"message"`
}

// GuardStructure walks docs for .todo shape issues.
func GuardStructure(docsRoot string) ([]GuardIssue, error) {
	var issues []GuardIssue
	var taskPaths []string
	err := filepath.WalkDir(docsRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		name := d.Name()
		// skip heavy/irrelevant
		if name == "node_modules" || name == ".git" {
			return filepath.SkipDir
		}
		if name != ".todo" {
			return nil
		}
		// path is .../.todo
		entries, err := os.ReadDir(path)
		if err != nil {
			return nil
		}
		seenSlugs := map[string]string{}
		for _, e := range entries {
			if !e.IsDir() || strings.HasPrefix(e.Name(), ".") {
				continue
			}
			col := e.Name()
			colPath := filepath.Join(path, col)
			rel := relDocs(docsRoot, colPath)
			if !isTodoStatus(col) {
				issues = append(issues, GuardIssue{
					Severity: "error",
					Path:     rel,
					Code:     "unknown_status",
					Message:  fmt.Sprintf("unknown .todo status column %q", col),
				})
				continue
			}
			tasks, err := os.ReadDir(colPath)
			if err != nil {
				continue
			}
			for _, t := range tasks {
				if !t.IsDir() || strings.HasPrefix(t.Name(), ".") {
					continue
				}
				taskDir := filepath.Join(colPath, t.Name())
				trel := relDocs(docsRoot, taskDir)
				if first, ok := seenSlugs[t.Name()]; ok {
					issues = append(issues, GuardIssue{Severity: "error", Path: trel, Code: "duplicate_task_slug", Message: "task identity also exists in " + first})
				} else {
					seenSlugs[t.Name()] = trel
				}
				if !fileExists(filepath.Join(taskDir, TaskRequired)) {
					issues = append(issues, GuardIssue{
						Severity: "error",
						Path:     trel,
						Code:     "missing_task_md",
						Message:  "task folder missing required task.md",
					})
				} else {
					taskPaths = append(taskPaths, taskDir)
				}
				// subtask anti-pattern: files named sub-task*, subtask*
				files, _ := os.ReadDir(taskDir)
				for _, f := range files {
					if f.IsDir() {
						continue
					}
					fn := strings.ToLower(f.Name())
					if strings.HasPrefix(fn, "sub-task") || strings.HasPrefix(fn, "subtask") ||
						strings.HasPrefix(fn, "sub_task") {
						issues = append(issues, GuardIssue{
							Severity: "warning",
							Path:     relDocs(docsRoot, filepath.Join(taskDir, f.Name())),
							Code:     "subtask_file",
							Message:  "looks like a subtask file — split into a new .todo/<status>/<slug>/ instead",
						})
					}
				}
				// nested .todo under a task
				if isDir(filepath.Join(taskDir, ".todo")) {
					issues = append(issues, GuardIssue{
						Severity: "error",
						Path:     trel + "/.todo",
						Code:     "nested_todo_under_task",
						Message:  "do not nest .todo under a task; use nested feature.md epics",
					})
				}
			}
		}
		return filepath.SkipDir // don't walk into .todo children as separate .todo roots incorrectly — we handled it
	})
	if err != nil {
		return issues, err
	}
	indexed, err := ListTasksRecursive(docsRoot, docsRoot, nil, true, 0)
	if err != nil {
		return issues, err
	}
	visible := map[string]bool{}
	for _, task := range indexed {
		visible[filepath.Clean(task.Path)] = true
	}
	for _, path := range taskPaths {
		if !visible[filepath.Clean(path)] {
			issues = append(issues, GuardIssue{Severity: "error", Path: relDocs(docsRoot, path), Code: "task_not_discoverable", Message: "task exists but is missing from recursive docs discovery"})
		}
	}
	reports, err := GuardHumanReports(docsRoot)
	if err != nil {
		return issues, err
	}
	issues = append(issues, reports...)
	return issues, nil
}

// ProtectedPath reports whether a repo-relative path is a sealed card.
// Draft cards are the AI authoring window: task.md is editable there and
// sealed from pending onward. feature.md stays protected at every depth.
func ProtectedPath(rel string) bool {
	rel = filepath.ToSlash(rel)
	base := filepath.Base(rel)
	if base == "feature.md" {
		return strings.HasPrefix(rel, "docs/")
	}
	if base == "task.md" {
		if !strings.Contains(rel, "/.todo/") {
			return false
		}
		return !strings.Contains(rel, "/.todo/draft/")
	}
	return false
}

// GuardHumanReports validates epic-level human-report.md files. The file lives
// beside feature.md, is written by the AI, and is deleted or rewritten once
// the human resolves it. An empty report is a resolved report that was not
// removed; a task-level copy is the wrong level.
func GuardHumanReports(docsRoot string) ([]GuardIssue, error) {
	var issues []GuardIssue
	err := filepath.WalkDir(docsRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			if d.Name() == "node_modules" || d.Name() == ".git" {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Name() != "human-report.md" {
			return nil
		}
		rel := relDocs(docsRoot, path)
		if !fileExists(filepath.Join(filepath.Dir(path), "feature.md")) {
			issues = append(issues, GuardIssue{Severity: "error", Path: rel, Code: "human_report_wrong_level",
				Message: "human-report.md lives beside an epic's feature.md; per-card needs belong in the card companions"})
			return nil
		}
		if data, e := os.ReadFile(path); e == nil && strings.TrimSpace(string(data)) == "" {
			issues = append(issues, GuardIssue{Severity: "error", Path: rel, Code: "human_report_empty",
				Message: "human-report.md carries no pending question or blocker; delete it once nothing needs the human"})
		}
		return nil
	})
	return issues, err
}

// GuardDiff lists protected files changed in git (against ref, default HEAD).
// If allowPlanning is true, issues are warnings only.
func GuardDiff(orcRoot, ref string, allowPlanning bool) ([]GuardIssue, error) {
	if ref == "" {
		ref = "HEAD"
	}
	// staged + unstaged against ref
	cmd := exec.Command("git", "diff", "--name-only", "--diff-filter=ACMR", ref)
	cmd.Dir = orcRoot
	out, err := cmd.Output()
	if err != nil {
		// try without ref (working tree only vs index+worktree vs HEAD)
		cmd = exec.Command("git", "diff", "--name-only", "--diff-filter=ACMR", "HEAD")
		cmd.Dir = orcRoot
		out, err = cmd.Output()
		if err != nil {
			return nil, fmt.Errorf("git diff: %w", err)
		}
	}
	// also staged
	cmd2 := exec.Command("git", "diff", "--cached", "--name-only", "--diff-filter=ACMR")
	cmd2.Dir = orcRoot
	out2, _ := cmd2.Output()

	seen := map[string]bool{}
	var issues []GuardIssue
	scan := func(b []byte) {
		sc := bufio.NewScanner(strings.NewReader(string(b)))
		for sc.Scan() {
			rel := filepath.ToSlash(strings.TrimSpace(sc.Text()))
			if rel == "" || seen[rel] {
				continue
			}
			seen[rel] = true
			if !ProtectedPath(rel) {
				continue
			}
			sev := "error"
			msg := "protected card modified — requires human co-planning (set ORC_DOCS_PLANNING=1 or pass --allow-planning)"
			if allowPlanning {
				sev = "warning"
				msg = "protected card modified (planning mode allowed)"
			}
			issues = append(issues, GuardIssue{
				Severity: sev,
				Path:     rel,
				Code:     "protected_edit",
				Message:  msg,
			})
		}
	}
	scan(out)
	scan(out2)
	return issues, nil
}

// PlanningAllowed is true when env ORC_DOCS_PLANNING is 1/true/yes.
func PlanningAllowed() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("ORC_DOCS_PLANNING")))
	return v == "1" || v == "true" || v == "yes"
}
