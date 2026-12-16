package kanban

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// BoardGoals is checkbox progress: completed over total.
type BoardGoals struct {
	Done  int `json:"done"`
	Total int `json:"total"`
}

// BoardTask is one .todo card enriched for a board consumer: the column comes
// from the folder path, and the body contributes title, excerpt and progress.
type BoardTask struct {
	ID         string     `json:"id"`
	Slug       string     `json:"slug"`
	Title      string     `json:"title"`
	Status     string     `json:"status"`
	Area       string     `json:"area"`
	EpicPath   string     `json:"epicPath"`
	EpicTitle  string     `json:"epicTitle"`
	Goals      BoardGoals `json:"goals"`
	Needs      []string   `json:"needs,omitempty"`
	Claim      string     `json:"claim,omitempty"`
	NeedsHuman bool       `json:"needsHuman,omitempty"`
	UpdatedAt  int64      `json:"updatedAt"`
	Excerpt    string     `json:"excerpt,omitempty"`
	Path       string     `json:"path"`
	RelDocs    string     `json:"relDocs"`
}

// BoardEpic is a docs epic with its role files and task rollup.
type BoardEpic struct {
	Path        string          `json:"path"`
	Area        string          `json:"area"`
	Name        string          `json:"name"`
	Title       string          `json:"title"`
	Roles       map[string]bool `json:"roles"`
	NeedsHuman  bool            `json:"needsHuman"`
	HumanReport string          `json:"humanReport,omitempty"`
	UpdatedAt   int64           `json:"updatedAt"`
	Tasks       int             `json:"tasks"`
	Open        int             `json:"open"`
	Done        int             `json:"done"`
}

// BoardPhase is one phase-like heading in an epic plan and its checkbox count.
type BoardPhase struct {
	Title string `json:"title"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

// BoardRoadmap is an epic-level plan.md outside .todo.
type BoardRoadmap struct {
	Path      string       `json:"path"`
	Area      string       `json:"area"`
	Name      string       `json:"name"`
	Title     string       `json:"title"`
	Status    string       `json:"status,omitempty"`
	Updated   string       `json:"updated,omitempty"`
	UpdatedAt int64        `json:"updatedAt"`
	Phases    []BoardPhase `json:"phases,omitempty"`
	Progress  BoardGoals   `json:"progress"`
}

// BoardCounts is the board rollup.
type BoardCounts struct {
	Tasks        int            `json:"tasks"`
	Epics        int            `json:"epics"`
	Roadmaps     int            `json:"roadmaps"`
	HumanReports int            `json:"humanReports"`
	ByStatus     map[string]int `json:"byStatus"`
}

// BoardSnapshot is the whole machine-readable docs board: tasks by column,
// epics, and epic-level roadmaps. It is the single JSON a UI or agent needs
// instead of walking docs/ and re-parsing the layout.
type BoardSnapshot struct {
	Root           string         `json:"root"`
	DocsRoot       string         `json:"docsRoot"`
	GeneratedAt    int64          `json:"generatedAt"`
	DurationMs     int64          `json:"durationMs"`
	Statuses       []string       `json:"statuses"`
	ActiveStatuses []string       `json:"activeStatuses"`
	Counts         BoardCounts    `json:"counts"`
	Tasks          []BoardTask    `json:"tasks"`
	Epics          []BoardEpic    `json:"epics"`
	Roadmaps       []BoardRoadmap `json:"roadmaps"`
}

var (
	boardGoalsFileRe   = regexp.MustCompile(`^\.goals\.(\d+)\.(\d+)$`)
	boardClaimFileRe   = regexp.MustCompile(`^\.claim\.(.+)\.(\d+)$`)
	boardPhaseHeading  = regexp.MustCompile(`^#{2,3}\s+(.+?)\s*$`)
	boardPhaseName     = regexp.MustCompile(`(?i)^(phase|stage|step|milestone)\b|^p[0-9]+\b`)
	boardCheckbox      = regexp.MustCompile(`^\s*[-*+]\s+\[([ xX])\]\s+`)
	boardOutcome       = regexp.MustCompile(`(?s)\*\*Outcome:\*\*\s*(.*?)(?:\n\s*\n|$)`)
	boardSkipLine      = regexp.MustCompile(`^\s*\*\*(Descends from|Suggested runner|Depends on):\*\*`)
	boardMarkdownLink  = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	boardMarkdownImage = regexp.MustCompile(`!\[[^\]]*\]\([^)]*\)`)
)

// Scan reads a Markdown board using the requested root and workflow.
func Scan(options Options) (*BoardSnapshot, error) {
	started := time.Now()
	root, docsRoot, err := resolveRoots(options.Root, options.DocsRoot)
	if err != nil {
		return nil, err
	}
	columns := options.Columns
	if columns == nil {
		columns = DefaultColumns()
	}
	if err := validateColumns(columns); err != nil {
		return nil, err
	}
	docsPrefix, err := filepath.Rel(root, docsRoot)
	if err != nil {
		docsPrefix = docsRoot
	}
	snapshot := &BoardSnapshot{
		Root:           root,
		DocsRoot:       docsRoot,
		Statuses:       ColumnNames(columns, false),
		ActiveStatuses: ColumnNames(columns, true),
		Counts:         BoardCounts{ByStatus: map[string]int{}},
		Tasks:          []BoardTask{},
		Epics:          []BoardEpic{},
		Roadmaps:       []BoardRoadmap{},
	}
	builder := &boardBuilder{docsPrefix: filepath.ToSlash(docsPrefix), snapshot: snapshot}
	builder.walk(docsRoot, "", "")
	linkBoard(snapshot, columns)
	snapshot.GeneratedAt = time.Now().UnixMilli()
	snapshot.DurationMs = time.Since(started).Milliseconds()
	return snapshot, nil
}

type boardBuilder struct {
	docsPrefix string
	snapshot   *BoardSnapshot
}

// walk visits one docs directory: epic root, epic-level plan, its .todo board,
// then nested directories.
func (b *boardBuilder) walk(dir, rel, parentEpic string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	files := map[string]bool{}
	var dirs []string
	for _, entry := range entries {
		if entry.IsDir() {
			dirs = append(dirs, entry.Name())
		} else {
			files[entry.Name()] = true
		}
	}

	epicRel := parentEpic
	if files["feature.md"] {
		epicRel = rel
		b.snapshot.Epics = append(b.snapshot.Epics, b.readEpic(dir, rel, files))
	}
	if files["plan.md"] && rel != "" {
		b.snapshot.Roadmaps = append(b.snapshot.Roadmaps, b.readRoadmap(dir, rel))
	}
	if containsName(dirs, ".todo") {
		b.readTasks(dir, rel, epicRel)
	}

	for _, name := range dirs {
		if name == ".todo" || strings.HasPrefix(name, ".") || skipBoardDir(name) {
			continue
		}
		b.walk(filepath.Join(dir, name), joinDocRel(rel, name), epicRel)
	}
}

func (b *boardBuilder) readEpic(dir, rel string, files map[string]bool) BoardEpic {
	segments := strings.Split(rel, "/")
	epic := BoardEpic{
		Path:  rel,
		Area:  segments[0],
		Name:  segments[len(segments)-1],
		Roles: map[string]bool{},
	}
	title := ""
	if files["feature.md"] {
		title = firstDocHeading(filepath.Join(dir, "feature.md"))
	}
	if title == "" {
		title = epic.Name
	}
	epic.Title = title
	for _, role := range RoleFiles() {
		epic.Roles[role] = files[role]
		if !files[role] {
			continue
		}
		if stamp := modTimeMillis(filepath.Join(dir, role)); stamp > epic.UpdatedAt {
			epic.UpdatedAt = stamp
		}
	}
	epic.NeedsHuman = files["human-report.md"]
	if epic.NeedsHuman {
		if report, err := os.ReadFile(filepath.Join(dir, "human-report.md")); err == nil {
			epic.HumanReport = boardPreview(string(report), 600)
		}
	}
	return epic
}

func (b *boardBuilder) readTasks(dir, rel, epicPath string) {
	todoRoot := filepath.Join(dir, ".todo")
	for _, status := range b.snapshot.Statuses {
		column := filepath.Join(todoRoot, status)
		entries, err := os.ReadDir(column)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
				continue
			}
			taskDir := filepath.Join(column, entry.Name())
			text, err := os.ReadFile(filepath.Join(taskDir, TaskFilename))
			if err != nil {
				continue
			}
			files, _ := os.ReadDir(taskDir)
			task := BoardTask{
				ID:       epicPath + "/" + status + "/" + entry.Name(),
				Slug:     entry.Name(),
				Title:    firstHeadingInText(string(text)),
				Status:   status,
				Area:     firstSegment(epicPath),
				EpicPath: epicPath,
				Path:     filepath.ToSlash(filepath.Join(b.docsPrefix, rel, ".todo", status, entry.Name(), TaskFilename)),
				RelDocs:  joinDocRel(joinDocRel(joinDocRel(rel, ".todo"), status), entry.Name()),
			}
			if task.Title == "" {
				task.Title = entry.Name()
			}
			task.Goals = boardGoalsFor(string(text), files)
			for _, file := range files {
				name := file.Name()
				if strings.HasPrefix(name, ".needs.") || strings.HasPrefix(name, ".should.") {
					task.Needs = append(task.Needs, strings.TrimPrefix(name, "."))
				}
				if match := boardClaimFileRe.FindStringSubmatch(name); match != nil {
					task.Claim = match[1]
				}
			}
			task.UpdatedAt = modTimeMillis(filepath.Join(taskDir, TaskFilename))
			task.Excerpt = boardExcerpt(string(text))
			b.snapshot.Tasks = append(b.snapshot.Tasks, task)
		}
	}
}

func (b *boardBuilder) readRoadmap(dir, rel string) BoardRoadmap {
	text, _ := os.ReadFile(filepath.Join(dir, "plan.md"))
	body := stripDocFrontmatter(string(text))
	segments := strings.Split(rel, "/")
	roadmap := BoardRoadmap{
		Path:      rel,
		Area:      segments[0],
		Name:      segments[len(segments)-1],
		Title:     firstHeadingInText(body),
		UpdatedAt: modTimeMillis(filepath.Join(dir, "plan.md")),
		Phases:    parseBoardPhases(body),
		Progress:  countBoardCheckboxes(body),
	}
	roadmap.Status, roadmap.Updated = parseDocFrontmatter(string(text))
	if roadmap.Title == "" {
		roadmap.Title = roadmap.Name
	}
	return roadmap
}

// linkBoard attaches epic titles, human-report flags and rollups to tasks, then
// sorts every collection into a stable, display-ready order.
func linkBoard(snapshot *BoardSnapshot, columns []Column) {
	statusOrder := make(map[string]int, len(columns))
	for index, column := range columns {
		statusOrder[column.Name] = index
		snapshot.Counts.ByStatus[column.Name] = 0
	}
	epicsByPath := map[string]*BoardEpic{}
	for index := range snapshot.Epics {
		epicsByPath[snapshot.Epics[index].Path] = &snapshot.Epics[index]
	}
	for index := range snapshot.Tasks {
		task := &snapshot.Tasks[index]
		if epic, ok := epicsByPath[task.EpicPath]; ok {
			task.EpicTitle = epic.Title
			task.NeedsHuman = epic.NeedsHuman
			epic.Tasks++
			switch columns[statusOrder[task.Status]].Rollup {
			case ColumnDone:
				epic.Done++
			case ColumnOpen, "":
				epic.Open++
			}
		} else {
			task.EpicTitle = task.EpicPath
		}
	}

	sort.SliceStable(snapshot.Tasks, func(left, right int) bool {
		a, b := snapshot.Tasks[left], snapshot.Tasks[right]
		if statusOrder[a.Status] != statusOrder[b.Status] {
			return statusOrder[a.Status] < statusOrder[b.Status]
		}
		if a.UpdatedAt != b.UpdatedAt {
			return a.UpdatedAt > b.UpdatedAt
		}
		return a.Slug < b.Slug
	})
	sort.Slice(snapshot.Epics, func(left, right int) bool {
		return snapshot.Epics[left].Path < snapshot.Epics[right].Path
	})
	sort.Slice(snapshot.Roadmaps, func(left, right int) bool {
		return snapshot.Roadmaps[left].Path < snapshot.Roadmaps[right].Path
	})

	snapshot.Counts.Tasks = len(snapshot.Tasks)
	snapshot.Counts.Epics = len(snapshot.Epics)
	snapshot.Counts.Roadmaps = len(snapshot.Roadmaps)
	for _, task := range snapshot.Tasks {
		snapshot.Counts.ByStatus[task.Status]++
	}
	for _, epic := range snapshot.Epics {
		if epic.NeedsHuman {
			snapshot.Counts.HumanReports++
		}
	}
}

func boardGoalsFor(text string, files []os.DirEntry) BoardGoals {
	for _, file := range files {
		match := boardGoalsFileRe.FindStringSubmatch(file.Name())
		if match == nil {
			continue
		}
		done, doneErr := strconv.Atoi(match[1])
		total, totalErr := strconv.Atoi(match[2])
		if doneErr == nil && totalErr == nil {
			return BoardGoals{Done: done, Total: total}
		}
	}
	return CountTaskGoals(text)
}

func parseBoardPhases(body string) []BoardPhase {
	var phases []BoardPhase
	current := -1
	inFence := false
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
			inFence = !inFence
			continue
		}
		if inFence {
			continue
		}
		if match := boardPhaseHeading.FindStringSubmatch(line); match != nil {
			if boardPhaseName.MatchString(strings.TrimSpace(match[1])) {
				phases = append(phases, BoardPhase{Title: strings.TrimSpace(match[1])})
				current = len(phases) - 1
			} else {
				current = -1
			}
			continue
		}
		if current < 0 {
			continue
		}
		if match := boardCheckbox.FindStringSubmatch(line); match != nil {
			phases[current].Total++
			if strings.EqualFold(match[1], "x") {
				phases[current].Done++
			}
		}
	}
	return phases
}

func countBoardCheckboxes(body string) BoardGoals {
	goals := BoardGoals{}
	for _, line := range strings.Split(body, "\n") {
		match := boardCheckbox.FindStringSubmatch(line)
		if match == nil {
			continue
		}
		goals.Total++
		if strings.EqualFold(match[1], "x") {
			goals.Done++
		}
	}
	return goals
}

func parseDocFrontmatter(text string) (status, updated string) {
	if !strings.HasPrefix(text, "---") {
		return "", ""
	}
	end := strings.Index(text[3:], "\n---")
	if end < 0 {
		return "", ""
	}
	block := text[3 : 3+end]
	for _, line := range strings.Split(block, "\n") {
		line = strings.TrimSpace(line)
		if value, ok := strings.CutPrefix(line, "status:"); ok {
			status = trimDocValue(value)
		}
		if value, ok := strings.CutPrefix(line, "updated:"); ok {
			updated = trimDocValue(value)
		}
	}
	return status, updated
}

func stripDocFrontmatter(text string) string {
	if !strings.HasPrefix(text, "---") {
		return text
	}
	end := strings.Index(text[3:], "\n---")
	if end < 0 {
		return text
	}
	return text[3+end+4:]
}

func trimDocValue(value string) string {
	return strings.Trim(strings.TrimSpace(value), `"'`)
}

func firstDocHeading(path string) string {
	text, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return firstHeadingInText(stripDocFrontmatter(string(text)))
}

func firstHeadingInText(text string) string {
	for _, line := range strings.Split(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(trimmed, "# "))
		}
	}
	return ""
}

// boardExcerpt returns the outcome sentence when a card carries one, otherwise
// the first plain paragraph after the bookkeeping lines.
func boardExcerpt(text string) string {
	body := stripDocFrontmatter(text)
	body = regexp.MustCompile("(?s)```.*?```").ReplaceAllString(body, " ")
	if match := boardOutcome.FindStringSubmatch(body); match != nil {
		body = match[1]
	} else {
		var kept []string
		for _, line := range strings.Split(body, "\n") {
			if boardSkipLine.MatchString(line) {
				continue
			}
			kept = append(kept, line)
		}
		body = strings.Join(kept, "\n")
	}
	var plain []string
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		plain = append(plain, trimmed)
	}
	body = strings.Join(plain, " ")
	body = boardMarkdownImage.ReplaceAllString(body, " ")
	body = boardMarkdownLink.ReplaceAllString(body, "$1")
	body = strings.NewReplacer("*", "", "_", "", "`", "", ">", "", "|", "").Replace(body)
	body = strings.Join(strings.Fields(body), " ")
	const limit = 240
	if len(body) <= limit {
		return body
	}
	return strings.TrimSpace(body[:limit-1]) + "…"
}

// boardPreview is a compact plain-text preview, keeping no markup.
func boardPreview(text string, max int) string {
	body := stripDocFrontmatter(text)
	body = boardMarkdownImage.ReplaceAllString(body, " ")
	body = boardMarkdownLink.ReplaceAllString(body, "$1")
	var kept []string
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "#") {
			continue
		}
		kept = append(kept, trimmed)
	}
	body = strings.Join(strings.Fields(strings.Join(kept, " ")), " ")
	if len(body) <= max {
		return body
	}
	return strings.TrimSpace(body[:max-1]) + "…"
}

func modTimeMillis(path string) int64 {
	stats, err := os.Stat(path)
	if err != nil {
		return 0
	}
	return stats.ModTime().UnixMilli()
}

func joinDocRel(base, name string) string {
	if base == "" {
		return name
	}
	return base + "/" + name
}

func firstSegment(rel string) string {
	if index := strings.Index(rel, "/"); index >= 0 {
		return rel[:index]
	}
	return rel
}

func skipBoardDir(name string) bool {
	return name == "assets" || name == "references" || name == "e2e" || name == "node_modules"
}

func containsName(names []string, want string) bool {
	for _, name := range names {
		if name == want {
			return true
		}
	}
	return false
}

// BoardSummary renders the human one-screen summary used by `ogt docs board`.
func BoardSummary(snapshot *BoardSnapshot) string {
	var builder strings.Builder
	fmt.Fprintf(&builder, "docs board — %d tasks · %d epics · %d roadmaps · %d need human\n",
		snapshot.Counts.Tasks, snapshot.Counts.Epics, snapshot.Counts.Roadmaps, snapshot.Counts.HumanReports)
	for _, status := range snapshot.Statuses {
		count := snapshot.Counts.ByStatus[status]
		if count == 0 {
			continue
		}
		fmt.Fprintf(&builder, "  %-16s %d\n", status, count)
	}
	return builder.String()
}
