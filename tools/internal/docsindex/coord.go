package docsindex

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	kanban "github.com/OpenRollClient/markdown-kanban"
)

// Agent coordination files — the local, gitignored layer beside task.md.
//
// Law: the folder path is the status. These files are coordination only and
// MUST NOT restate the column. See docs/skills/orc-docs/SKILL.md.
const (
	CoordClaim     = "claim"
	CoordShould    = "should"
	CoordNeeds     = "needs"
	CoordQuestions = "questions"
	CoordRequires  = "requires"
	CoordGoals     = "goals"
	CoordChat      = ".chat"
)

// ClaimTTL is how long an ownership claim is honoured before it is stale.
const ClaimTTL = 3 * time.Hour

// claimStale reports whether a claim epoch (ms) is older than ClaimTTL. A
// malformed epoch is treated as stale so it cannot block a card forever.
func claimStale(epoch string, now time.Time) bool {
	ms, err := strconv.ParseInt(epoch, 10, 64)
	if err != nil {
		return true
	}
	return now.Sub(time.UnixMilli(ms)) > ClaimTTL
}

var coordKinds = map[string]bool{
	CoordClaim: true, CoordShould: true, CoordNeeds: true,
	CoordQuestions: true, CoordRequires: true, CoordGoals: true,
}

// ShouldVerbs is the closed verb set an agent may be told to do.
var ShouldVerbs = []string{"continue", "check", "validate", "maketests", "review", "verify", "decide"}

// NeedTargets is who can unblock: a human, another named agent, or a non-agent action.
var NeedTargets = []string{"human", "agent", "action"}

// ChatTypes is the closed message-type set for .chat/.
var ChatTypes = []string{"note", "ask", "answer", "handoff", "blocker"}

var slugRe = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// coordEntry is one dotfile (or chat message) found inside a card folder.
type coordEntry struct {
	name    string
	path    string
	rel     string
	taskDir string
	status  string
	slug    string
}

// scanCoord walks docs/.todo boards and returns every dotfile entry inside a
// card folder (including .chat/ messages and unknown dotfiles, which guard
// rejects).
func scanCoord(docsRoot string) ([]coordEntry, error) {
	var out []coordEntry
	err := filepath.WalkDir(docsRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		if d.Name() == "node_modules" || d.Name() == ".git" {
			return filepath.SkipDir
		}
		if d.Name() != ".todo" {
			return nil
		}
		entries, _ := os.ReadDir(path)
		for _, col := range entries {
			if !col.IsDir() || !isTodoStatus(col.Name()) {
				continue
			}
			colPath := filepath.Join(path, col.Name())
			tasks, _ := os.ReadDir(colPath)
			for _, t := range tasks {
				if !t.IsDir() || strings.HasPrefix(t.Name(), ".") {
					continue
				}
				taskDir := filepath.Join(colPath, t.Name())
				out = append(out, collectTaskCoord(docsRoot, taskDir, col.Name(), t.Name())...)
			}
		}
		return filepath.SkipDir
	})
	return out, err
}

func collectTaskCoord(docsRoot, taskDir, status, slug string) []coordEntry {
	var out []coordEntry
	files, _ := os.ReadDir(taskDir)
	for _, f := range files {
		if f.IsDir() {
			if f.Name() == CoordChat {
				msgs, _ := os.ReadDir(filepath.Join(taskDir, CoordChat))
				for _, m := range msgs {
					if m.IsDir() {
						continue
					}
					out = append(out, coordEntry{
						name: filepath.ToSlash(filepath.Join(CoordChat, m.Name())), path: filepath.Join(taskDir, CoordChat, m.Name()),
						rel:     relDocs(docsRoot, filepath.Join(taskDir, CoordChat, m.Name())),
						taskDir: taskDir, status: status, slug: slug,
					})
				}
			}
			continue
		}
		if !strings.HasPrefix(f.Name(), ".") {
			continue
		}
		out = append(out, coordEntry{
			name: f.Name(), path: filepath.Join(taskDir, f.Name()),
			rel:     relDocs(docsRoot, filepath.Join(taskDir, f.Name())),
			taskDir: taskDir, status: status, slug: slug,
		})
	}
	return out
}

// parseCoordName splits `.kind.slot.slot` into its kind and slots.
func parseCoordName(name string) (kind string, slots []string, ok bool) {
	if !strings.HasPrefix(name, ".") {
		return "", nil, false
	}
	parts := strings.Split(name, ".")
	if len(parts) < 2 {
		return "", nil, false
	}
	kind = parts[1]
	if !coordKinds[kind] {
		return "", nil, false
	}
	return kind, parts[2:], true
}

// parseChatName splits `<epochms>.<agent>.<type>.<slug>.md`.
func parseChatName(name string) (epoch, agent, typ, slug string, ok bool) {
	if !strings.HasSuffix(name, ".md") {
		return "", "", "", "", false
	}
	parts := strings.Split(strings.TrimSuffix(name, ".md"), ".")
	if len(parts) != 4 {
		return "", "", "", "", false
	}
	return parts[0], parts[1], parts[2], parts[3], true
}

func validSlug(s string) bool { return len(s) >= 1 && len(s) <= 40 && slugRe.MatchString(s) }

// resolveSlug accepts a unique epic/task leaf; ambiguous leaves never select an arbitrary owner.
func resolveSlug(docsRoot, slug string) bool {
	found := 0
	_ = filepath.WalkDir(docsRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if !d.IsDir() {
			return nil
		}
		switch d.Name() {
		case "node_modules", ".git":
			return filepath.SkipDir
		}
		if d.Name() == slug {
			if fileExists(filepath.Join(path, "feature.md")) ||
				fileExists(filepath.Join(path, "task.md")) {
				found++
			}
		}
		return nil
	})
	return found == 1
}

func resolveRequirement(docsRoot, taskDir, slug string) bool {
	epic := filepath.Dir(filepath.Dir(filepath.Dir(taskDir)))
	// A sibling task or child epic belongs to this epic before a global leaf lookup.
	if resolveSlug(epic, slug) {
		return true
	}
	return resolveSlug(docsRoot, slug)
}

// CountGoals returns done/total from the `- [ ]` checkboxes in task.md's
// acceptance criteria (all checkboxes if the section is absent).
func CountGoals(taskDir string) (done, total int, ok bool) {
	data, err := os.ReadFile(filepath.Join(taskDir, TaskRequired))
	if err != nil {
		return 0, 0, false
	}
	goals := kanban.CountTaskGoals(string(data))
	return goals.Done, goals.Total, goals.Total > 0
}

// GoalsFilename is the canonical `.goals.<done>.<total>` name for a count.
func GoalsFilename(done, total int) string {
	return fmt.Sprintf(".goals.%02d.%02d", done, total)
}

// ValidateCoord returns guard issues for every coordination dotfile under docs.
// agents, when non-empty, is the set of canonical agent IDs.
func ValidateCoord(docsRoot string, agents map[string]bool) ([]GuardIssue, error) {
	entries, err := scanCoord(docsRoot)
	if err != nil {
		return nil, err
	}
	var issues []GuardIssue
	goalCache := map[string][2]int{}
	for _, e := range entries {
		if e.name == SwarmFile {
			s, err := ReadSwarm(e.taskDir)
			if err != nil {
				issues = append(issues, coordIssue("error", e.rel, "coord_bad_swarm", err.Error()))
			} else if len(agents) > 0 && s != nil {
				for _, a := range s.Workers {
					if !agents[a] {
						issues = append(issues, coordIssue("error", e.rel, "coord_bad_agent", "unknown swarm worker "+a))
					}
				}
			}
			continue
		}
		if strings.HasPrefix(e.name, ".chat/") {
			issues = append(issues, validateChat(e, agents)...)
			continue
		}
		kind, slots, ok := parseCoordName(e.name)
		if !ok {
			base := strings.TrimPrefix(e.name, ".")
			first := strings.SplitN(base, ".", 2)[0]
			if isTodoStatus(first) {
				issues = append(issues, coordIssue("error", e.rel, "coord_status_mirror",
					"status is the folder path; do not mirror a column in a dotfile"))
				continue
			}
			if strings.HasPrefix(e.name, ".skill_") {
				issues = append(issues, coordIssue("error", e.rel, "coord_legacy_signal",
					".skill_* signals are retired; see docs/skills/orc-docs/SKILL.md"))
				continue
			}
			issues = append(issues, coordIssue("error", e.rel, "coord_unknown",
				fmt.Sprintf("unknown coordination dotfile %q (allowed: %s)", e.name, coordKindList())))
			continue
		}
		issues = append(issues, validateCoordSlots(e, kind, slots, agents, goalCache)...)
	}
	align, err := validateCoordAlignment(docsRoot)
	if err != nil {
		return nil, err
	}
	issues = append(issues, align...)
	return issues, nil
}

// walkTasks visits every .todo/<status>/<slug> card folder.
func walkTasks(docsRoot string, fn func(taskDir, status, slug string)) error {
	return filepath.WalkDir(docsRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if d.Name() == "node_modules" || d.Name() == ".git" {
			return filepath.SkipDir
		}
		if d.Name() != ".todo" {
			return nil
		}
		cols, _ := os.ReadDir(path)
		for _, col := range cols {
			if !col.IsDir() || !isTodoStatus(col.Name()) {
				continue
			}
			colPath := filepath.Join(path, col.Name())
			tasks, _ := os.ReadDir(colPath)
			for _, t := range tasks {
				if !t.IsDir() || strings.HasPrefix(t.Name(), ".") {
					continue
				}
				fn(filepath.Join(colPath, t.Name()), col.Name(), t.Name())
			}
		}
		return filepath.SkipDir
	})
}

// validateCoordAlignment checks that the markers agree with the column — the part
// of "alignment" that is deterministic and does not need a model. It is scoped to
// cards that already use coordination, so legacy cards migrate without noise.
func validateCoordAlignment(docsRoot string) ([]GuardIssue, error) {
	var issues []GuardIssue
	err := walkTasks(docsRoot, func(taskDir, status, slug string) {
		files, _ := os.ReadDir(taskDir)
		var anyDot, hasNeeds, hasClaim, hasShould, hasQuestions, hasGoals bool
		var goalsDone, goalsTotal int
		for _, f := range files {
			if f.IsDir() {
				continue
			}
			kind, slots, ok := parseCoordName(f.Name())
			if !ok {
				continue
			}
			anyDot = true
			switch kind {
			case CoordNeeds:
				hasNeeds = true
			case CoordClaim:
				hasClaim = true
			case CoordShould:
				hasShould = true
			case CoordQuestions:
				hasQuestions = true
			case CoordGoals:
				if len(slots) == 2 {
					goalsDone, _ = strconv.Atoi(slots[0])
					goalsTotal, _ = strconv.Atoi(slots[1])
					hasGoals = true
				}
			case CoordRequires:
				if len(slots) == 1 && !resolveRequirement(docsRoot, taskDir, slots[0]) {
					issues = append(issues, coordIssue("error",
						relDocs(docsRoot, filepath.Join(taskDir, f.Name())), "coord_requires_unresolved",
						fmt.Sprintf(".requires.%s is missing or ambiguous in this epic and the docs tree", slots[0])))
				}
			}
		}
		rel := relDocs(docsRoot, taskDir)
		if TerminalStatus(status) {
			if hasClaim || hasShould || hasQuestions {
				issues = append(issues, coordIssue("error", rel, "coord_terminal_marker",
					"terminal column must not carry .claim/.should/.questions — strip them"))
			}
			if hasNeeds {
				issues = append(issues, coordIssue("warning", rel, "coord_terminal_needs",
					"terminal column carries a .needs marker; the work is closed"))
			}
		}
		// Progress vs column: a card that reports unfinished criteria cannot be
		// under review, and cannot be finished.
		if hasGoals && goalsDone < goalsTotal {
			switch {
			case TerminalStatus(status):
				issues = append(issues, coordIssue("error", rel, "coord_terminal_unfinished",
					fmt.Sprintf("%s card reports %d/%d acceptance criteria met", status, goalsDone, goalsTotal)))
			case status == "done-in-review":
				issues = append(issues, coordIssue("warning", rel, "coord_review_unfinished",
					fmt.Sprintf("done-in-review card reports %d/%d acceptance criteria met", goalsDone, goalsTotal)))
			}
		}
		// Draft is the AI authoring window, not an execution lane: the human
		// approves a draft into pending before it can be claimed or assigned.
		if status == "draft" && (hasClaim || hasShould) {
			issues = append(issues, coordIssue("error", rel, "coord_draft_marker",
				"draft cards are proposals; the human approves into pending before a claim or assignment (.needs.human.<slug> is the draft signal)"))
		}
		if status == "blocked" && anyDot && !hasNeeds {
			issues = append(issues, coordIssue("error", rel, "coord_blocked_no_needs",
				"a blocked card using coordination must name its blocker: .needs.human|agent|action.<slug>"))
		}
	})
	return issues, err
}

// ClaimInfo is one live ownership claim.
type ClaimInfo struct {
	Task       string      `json:"task"`
	Rel        string      `json:"rel"` // docs-relative card path
	Status     string      `json:"status"`
	Agent      string      `json:"agent"`
	ClaimedAt  int64       `json:"claimedAtMs"`
	AgeSeconds int64       `json:"ageSeconds"`
	Stale      bool        `json:"stale"`
	Swarm      *SwarmLease `json:"swarm,omitempty"`
	file       string
}

// ListClaims returns every .claim.<agent>.<epoch> card under docs, ordered by path.
func ListClaims(docsRoot string, now time.Time) ([]ClaimInfo, error) {
	var out []ClaimInfo
	var scanErr error
	err := walkTasks(docsRoot, func(taskDir, status, slug string) {
		if scanErr != nil {
			return
		}
		s, err := ReadSwarm(taskDir)
		if err != nil {
			scanErr = fmt.Errorf("%s: %w", taskDir, err)
			return
		}
		files, _ := os.ReadDir(taskDir)
		for _, f := range files {
			if f.IsDir() {
				continue
			}
			kind, slots, ok := parseCoordName(f.Name())
			if !ok || kind != CoordClaim || len(slots) != 2 {
				continue
			}
			ms, _ := strconv.ParseInt(slots[1], 10, 64)
			out = append(out, ClaimInfo{
				Task: slug, Rel: relDocs(docsRoot, taskDir), Status: status, Agent: slots[0],
				ClaimedAt:  ms,
				AgeSeconds: int64(now.Sub(time.UnixMilli(ms)).Seconds()),
				Stale:      s == nil && claimStale(slots[1], now), Swarm: s,
				file: f.Name(),
			})
		}
	})
	if scanErr != nil {
		return nil, scanErr
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Rel < out[j].Rel })
	return out, err
}

// ReapClaims returns stale claims, deleting them when write is true (dry-run
// otherwise). Used by the orchestrator to reclaim a card whose agent vanished.
func ReapClaims(docsRoot string, now time.Time, write bool) ([]ClaimInfo, error) {
	all, err := ListClaims(docsRoot, now)
	if err != nil {
		return nil, err
	}
	var reaped []ClaimInfo
	for _, c := range all {
		if !c.Stale {
			continue
		}
		reaped = append(reaped, c)
		if write {
			dir := filepath.Join(docsRoot, filepath.FromSlash(c.Rel))
			unlock, err := lockCoord(dir)
			if err != nil {
				return nil, err
			}
			err = denySwarm(dir)
			if err == nil {
				err = os.Remove(filepath.Join(dir, c.file))
			}
			unlock()
			if err != nil {
				return nil, err
			}
		}
	}
	return reaped, nil
}

func coordKindList() string {
	ks := []string{CoordClaim, CoordShould, CoordNeeds, CoordQuestions, CoordRequires, CoordGoals}
	sort.Strings(ks)
	return "." + strings.Join(ks, ".*, .")
}

func validateCoordSlots(e coordEntry, kind string, slots []string, agents map[string]bool, goals map[string][2]int) []GuardIssue {
	bad := func(code, msg string) []GuardIssue {
		return []GuardIssue{coordIssue("error", e.rel, code, msg)}
	}
	checkAgent := func(s string) bool {
		if !validSlug(s) {
			return false
		}
		if len(agents) == 0 {
			return true
		}
		return agents[s]
	}
	switch kind {
	case CoordClaim:
		if len(slots) != 2 {
			return bad("coord_bad_claim", "claim must be .claim.<agent>.<epochms>")
		}
		if !checkAgent(slots[0]) {
			return bad("coord_bad_agent", fmt.Sprintf("%q is not a canonical agent (ogt agents list)", slots[0]))
		}
		if _, err := strconv.ParseInt(slots[1], 10, 64); err != nil {
			return bad("coord_bad_claim", "claim epoch must be milliseconds")
		}
		if claimStale(slots[1], time.Now()) && !swarmPresent(e.taskDir) {
			return []GuardIssue{coordIssue("warning", e.rel, "coord_claim_stale",
				"claim older than 3h — re-claim or release it (ogt docs claim/release)")}
		}
	case CoordShould:
		if len(slots) != 2 || !checkAgent(slots[0]) {
			return bad("coord_bad_should", "should must be .should.<agent>.<verb> with a canonical agent")
		}
		if !contains(ShouldVerbs, slots[1]) {
			return bad("coord_bad_verb", fmt.Sprintf("verb %q not in %v", slots[1], ShouldVerbs))
		}
	case CoordNeeds:
		if len(slots) < 2 || !contains(NeedTargets, slots[0]) {
			return bad("coord_bad_needs", fmt.Sprintf("needs must be .needs.<%s>.<...>", strings.Join(NeedTargets, "|")))
		}
		if slots[0] == "agent" {
			if len(slots) != 3 || !checkAgent(slots[1]) {
				return bad("coord_bad_needs", "needs.agent must be .needs.agent.<agent>.<slug> with a canonical agent")
			}
			if !validSlug(slots[2]) {
				return bad("coord_bad_slug", "reason slug must be [a-z0-9-]{1,40}")
			}
		} else if len(slots) != 2 || !validSlug(slots[1]) {
			return bad("coord_bad_needs", "needs must end in a reason slug [a-z0-9-]{1,40}")
		}
	case CoordQuestions:
		if len(slots) != 3 || !validSlug(slots[0]) {
			return bad("coord_bad_questions", "questions must be .questions.<from>.<to>.<slug>")
		}
		if slots[1] != "human" && !checkAgent(slots[1]) {
			return bad("coord_bad_agent", fmt.Sprintf("%q is neither human nor a canonical agent", slots[1]))
		}
		if !validSlug(slots[2]) {
			return bad("coord_bad_slug", "question slug must be [a-z0-9-]{1,40}")
		}
	case CoordRequires:
		if len(slots) != 1 || !validSlug(slots[0]) {
			return bad("coord_bad_requires", "requires must be .requires.<slug> (a task or epic slug)")
		}
	case CoordGoals:
		if len(slots) != 2 {
			return bad("coord_bad_goals", "goals must be .goals.<done>.<total>")
		}
		done, err1 := strconv.Atoi(slots[0])
		total, err2 := strconv.Atoi(slots[1])
		if err1 != nil || err2 != nil {
			return bad("coord_bad_goals", "goals counts must be integers")
		}
		counts, seen := goals[e.taskDir]
		if !seen {
			d, t, _ := CountGoals(e.taskDir)
			counts = [2]int{d, t}
			goals[e.taskDir] = counts
		}
		if counts[1] == 0 {
			return []GuardIssue{coordIssue("warning", e.rel, "coord_goals_no_criteria",
				"goals file present but task.md has no acceptance checkboxes")}
		}
		if done != counts[0] || total != counts[1] {
			return bad("coord_goals_stale", fmt.Sprintf("goals say %d/%d but task.md has %d/%d — write %s (ogt docs goals --write)",
				done, total, counts[0], counts[1], GoalsFilename(counts[0], counts[1])))
		}
	}
	return nil
}

func validateChat(e coordEntry, agents map[string]bool) []GuardIssue {
	_, agent, typ, slug, ok := parseChatName(filepath.Base(e.name))
	if !ok {
		return []GuardIssue{coordIssue("error", e.rel, "coord_bad_chat",
			"chat message must be .chat/<epochms>.<agent>.<type>.<slug>.md")}
	}
	if !contains(ChatTypes, typ) {
		return []GuardIssue{coordIssue("error", e.rel, "coord_bad_chat", fmt.Sprintf("chat type %q not in %v", typ, ChatTypes))}
	}
	if !validSlug(slug) {
		return []GuardIssue{coordIssue("error", e.rel, "coord_bad_slug", "chat slug must be [a-z0-9-]{1,40}")}
	}
	if len(agents) > 0 && agent != "human" && !agents[agent] {
		return []GuardIssue{coordIssue("error", e.rel, "coord_bad_agent", fmt.Sprintf("%q is not a canonical agent", agent))}
	}
	return nil
}

func coordIssue(sev, rel, code, msg string) GuardIssue {
	return GuardIssue{Severity: sev, Path: rel, Code: code, Message: msg}
}

// NextItem is a task an agent could pick up.
type NextItem struct {
	Task       string              `json:"task"` // task slug
	Rel        string              `json:"rel"`  // docs-relative path
	Status     string              `json:"status"`
	Title      string              `json:"title"`
	Should     map[string][]string `json:"shouldByAgent,omitempty"` // agent -> verbs
	Verbs      []string            `json:"verbs,omitempty"`         // this agent's verbs (Next)
	Needs      []string            `json:"needs,omitempty"`         // .needs.* filenames
	Claimed    string              `json:"claimedBy,omitempty"`     // live claim by another agent
	StaleClaim string              `json:"staleClaim,omitempty"`    // claim past ClaimTTL; not blocking
	Goals      string              `json:"goals,omitempty"`         // .goals.* filename if present
	Requires   []string            `json:"requires,omitempty"`      // unresolved .requires slugs
}

var columnRank = map[string]int{
	"in-progress": 0, "done-in-review": 1, "pending": 2, "blocked": 3, "draft": 4,
	"rejected": 5, "archived": 6, "done": 7, "done-and-shipped": 8, "closed": 9,
}

// TerminalStatus reports whether a column is finished, so work stops there.
func TerminalStatus(s string) bool {
	switch s {
	case "done", "done-and-shipped", "closed", "archived", "rejected":
		return true
	}
	return false
}

// Next lists actionable work for one agent under epicAbs (docs/ when empty):
// cards with a .should.<agent> verb or a .needs for this agent, not claimed by
// another agent, with no unresolved .requires, ordered by column then slug.
func Next(docsRoot, epicAbs, agent string) ([]NextItem, error) {
	byTask, err := collectNext(docsRoot, epicAbs)
	if err != nil {
		return nil, err
	}
	out := make([]NextItem, 0, len(byTask))
	for _, it := range byTask {
		verbs := it.Should[agent]
		var needs []string
		for _, n := range it.Needs {
			_, slots, ok := parseCoordName(n)
			if !ok || len(slots) < 2 {
				continue
			}
			if slots[0] != "agent" || slots[1] == agent {
				needs = append(needs, n)
			}
		}
		if len(verbs) == 0 && len(needs) == 0 {
			continue
		}
		if it.Claimed != "" && it.Claimed != agent || swarmPresent(filepath.Join(docsRoot, filepath.FromSlash(it.Rel))) {
			continue
		}
		if len(it.Requires) > 0 {
			continue
		}
		cp := *it
		cp.Verbs = verbs
		cp.Needs = needs
		out = append(out, cp)
	}
	sortNext(out)
	return out, nil
}

// NextAll returns every assigned card regardless of agent — including claimed
// and human-blocked ones — so an orchestrator can see the whole assignment board.
func NextAll(docsRoot, epicAbs string) ([]NextItem, error) {
	byTask, err := collectNext(docsRoot, epicAbs)
	if err != nil {
		return nil, err
	}
	out := make([]NextItem, 0, len(byTask))
	for _, it := range byTask {
		out = append(out, *it)
	}
	sortNext(out)
	return out, nil
}

func sortNext(out []NextItem) {
	sort.Slice(out, func(i, j int) bool {
		ri, rj := columnRank[out[i].Status], columnRank[out[j].Status]
		if ri != rj {
			return ri < rj
		}
		if out[i].Task == out[j].Task {
			return out[i].Rel < out[j].Rel
		}
		return out[i].Task < out[j].Task
	})
}

// collectNext builds an item for every participating card in scope.
func collectNext(docsRoot, epicAbs string) (map[string]*NextItem, error) {
	scope := epicAbs
	if scope == "" {
		scope = docsRoot
	}
	byTask := map[string]*NextItem{}
	err := filepath.WalkDir(scope, func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		if d.Name() == "node_modules" || d.Name() == ".git" {
			return filepath.SkipDir
		}
		if d.Name() != ".todo" {
			return nil
		}
		entries, _ := os.ReadDir(path)
		for _, col := range entries {
			if !col.IsDir() || !isTodoStatus(col.Name()) || TerminalStatus(col.Name()) {
				continue
			}
			colPath := filepath.Join(path, col.Name())
			tasks, _ := os.ReadDir(colPath)
			for _, t := range tasks {
				if !t.IsDir() || strings.HasPrefix(t.Name(), ".") {
					continue
				}
				taskDir := filepath.Join(colPath, t.Name())
				if item := buildNextItem(docsRoot, taskDir, col.Name(), t.Name()); item != nil {
					byTask[taskDir] = item
				}
			}
		}
		return filepath.SkipDir
	})
	return byTask, err
}

// buildNextItem returns nil unless the card carries any assignment (.should or
// .needs); a card that participates but is assigned to nobody does not surface.
func buildNextItem(docsRoot, taskDir, status, slug string) *NextItem {
	files, _ := os.ReadDir(taskDir)
	item := &NextItem{Task: slug, Status: status, Rel: relDocs(docsRoot, taskDir), Should: map[string][]string{}}
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		kind, slots, ok := parseCoordName(f.Name())
		if !ok {
			continue
		}
		switch kind {
		case CoordClaim:
			if len(slots) == 2 {
				if claimStale(slots[1], time.Now()) && !swarmPresent(taskDir) {
					item.StaleClaim = slots[0]
				} else {
					item.Claimed = slots[0]
				}
			}
		case CoordShould:
			if len(slots) == 2 {
				item.Should[slots[0]] = append(item.Should[slots[0]], slots[1])
			}
		case CoordNeeds:
			if len(slots) >= 2 {
				item.Needs = append(item.Needs, f.Name())
			}
		case CoordRequires:
			if len(slots) == 1 && !resolveRequirement(docsRoot, taskDir, slots[0]) {
				item.Requires = append(item.Requires, slots[0])
			}
		case CoordGoals:
			item.Goals = f.Name()
		}
	}
	if len(item.Should) == 0 && len(item.Needs) == 0 {
		return nil
	}
	item.Title, _ = ParseTaskMarkdown(readFileOr(taskDir, TaskRequired), slug)
	return item
}

func readFileOr(dir, name string) string {
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return ""
	}
	return string(b)
}

// Claim writes a new claim without replacing a live owner.
func Claim(taskDir, agent string) (string, error) {
	if !validSlug(agent) {
		return "", fmt.Errorf("invalid claim agent %q", agent)
	}
	unlock, err := lockCoord(taskDir)
	if err != nil {
		return "", err
	}
	defer unlock()
	if err = denySwarm(taskDir); err != nil {
		return "", err
	}
	files, err := os.ReadDir(taskDir)
	if err != nil {
		return "", err
	}
	now := time.Now()
	for _, f := range files {
		kind, slots, ok := parseCoordName(f.Name())
		if ok && kind == CoordClaim && (len(slots) != 2 || !claimStale(slots[1], now)) {
			return "", fmt.Errorf("card already held by %s", f.Name())
		}
	}
	for _, f := range files {
		if kind, _, ok := parseCoordName(f.Name()); ok && kind == CoordClaim {
			if err = os.Remove(filepath.Join(taskDir, f.Name())); err != nil {
				return "", err
			}
		}
	}
	name := fmt.Sprintf(".claim.%s.%d", agent, now.UnixMilli())
	if err = writeMarker(filepath.Join(taskDir, name), []byte(agent+"\n")); err != nil {
		return "", err
	}
	return name, nil
}

// Release removes the agent's claim from a task folder.
func Release(taskDir, agent string) (bool, error) {
	unlock, err := lockCoord(taskDir)
	if err != nil {
		return false, err
	}
	defer unlock()
	if err = denySwarm(taskDir); err != nil {
		return false, err
	}
	files, err := os.ReadDir(taskDir)
	if err != nil {
		return false, err
	}
	removed := false
	for _, f := range files {
		kind, slots, ok := parseCoordName(f.Name())
		if !ok || kind != CoordClaim || len(slots) != 2 || slots[0] != agent {
			continue
		}
		if err := os.Remove(filepath.Join(taskDir, f.Name())); err != nil {
			return removed, err
		}
		removed = true
	}
	return removed, nil
}

// AppendChat writes one chat message and returns its repo-docs-relative path.
func AppendChat(docsRoot, dir, agent, typ, slug, body string) (string, error) {
	chatDir := filepath.Join(dir, CoordChat)
	if err := os.MkdirAll(chatDir, 0o755); err != nil {
		return "", err
	}
	name := fmt.Sprintf("%d.%s.%s.%s.md", time.Now().UnixMilli(), agent, typ, slug)
	if err := os.WriteFile(filepath.Join(chatDir, name), []byte(body), 0o644); err != nil {
		return "", err
	}
	return relDocs(docsRoot, filepath.Join(chatDir, name)), nil
}

// ChatMessage is one coordination message.
type ChatMessage struct {
	File  string `json:"file"`
	Agent string `json:"agent"`
	Type  string `json:"type"`
	Slug  string `json:"slug"`
}

// ListChat returns the chat messages in a card or epic folder, oldest first.
func ListChat(dir string) []ChatMessage {
	entries, _ := os.ReadDir(filepath.Join(dir, CoordChat))
	var out []ChatMessage
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		_, agent, typ, slug, ok := parseChatName(e.Name())
		if !ok {
			continue
		}
		out = append(out, ChatMessage{File: e.Name(), Agent: agent, Type: typ, Slug: slug})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].File < out[j].File })
	return out
}

// WriteGoals rewrites .goals.<done>.<total> from the acceptance checkboxes,
// removing any stale goals files, and returns the new file name.
func WriteGoals(taskDir string) (name string, done, total int, err error) {
	done, total, ok := CountGoals(taskDir)
	if !ok {
		return "", 0, 0, fmt.Errorf("no acceptance checkboxes in task.md")
	}
	entries, _ := os.ReadDir(taskDir)
	for _, e := range entries {
		if k, _, ok := parseCoordName(e.Name()); ok && k == CoordGoals {
			_ = os.Remove(filepath.Join(taskDir, e.Name()))
		}
	}
	name = GoalsFilename(done, total)
	if err := os.WriteFile(filepath.Join(taskDir, name), nil, 0o644); err != nil {
		return "", done, total, err
	}
	return name, done, total, nil
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
