// Package docsindex provides markdown Kanban report generation for docs epics and .todo tasks.
package docsindex

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// ReportOptions controls Markdown report rendering.
type ReportOptions struct {
	Title      string
	IncludeAll bool
	UseFileURI bool // format links as file://... instead of relative links
}

// StatusDisplayLabels map internal status to emoji badges.
var StatusDisplayLabels = map[string]string{
	"blocked":          "🚫 Blocked",
	"in-progress":      "🚧 In Progress",
	"done-in-review":   "🔍 Done in Review",
	"pending":          "⏳ Pending",
	"done-and-shipped": "🚀 Done & Shipped",
	"done":             "✅ Done",
	"draft":            "📝 Draft / Backlog",
	"rejected":         "❌ Rejected",
	"closed":           "🔒 Closed",
	"archived":         "📦 Archived",
}

// StatusReportOrder defines the priority column sequence.
var StatusReportOrder = []string{
	"blocked",
	"in-progress",
	"done-in-review",
	"pending",
	"done-and-shipped",
	"done",
	"draft",
	"rejected",
	"closed",
	"archived",
}

// StatusExplanations describe the intent of each status column.
var StatusExplanations = map[string]string{
	"blocked":          "Impeded by architectural decisions, external dependencies, or missing hardware",
	"in-progress":      "Under active implementation",
	"done-in-review":   "Implementation complete and evidence recorded; awaiting the human's review and approval",
	"pending":          "Human-approved and ready to execute; task.md is sealed from here",
	"done-and-shipped": "Released to user surfaces and recorded in the ship-log",
	"done":             "Human-approved; committed, rebased and PR open against master",
	"draft":            "AI-authored proposal awaiting human approval; not yet executable",
	"rejected":         "Investigated and declined / retired as obsolete",
	"closed":           "Finished and formally closed",
	"archived":         "Preserved for historical context",
}

// GetDomainForRelDocs returns the epic name and functional domain for a relative path.
func GetDomainForRelDocs(relDocs string) (epic string, domain string) {
	parts := strings.Split(relDocs, "/.todo/")
	epic = parts[0]
	// Group directly by the first folder below feature/, or the non-coding area.
	identity := strings.TrimPrefix(epic, "feature/")
	domain = strings.Split(identity, "/")[0]
	if domain == "" {
		domain = "docs"
	}
	return epic, domain
}

// RenderMarkdownKanbanReport generates a comprehensive markdown Kanban board from tasks.
func RenderMarkdownKanbanReport(docsRoot string, tasks []Task, opts ReportOptions) (string, error) {
	var sb strings.Builder

	title := opts.Title
	if title == "" {
		title = "OpenRollClient (ORC) — Overall Project Status Kanban"
	}

	totalTasks := len(tasks)
	sb.WriteString(fmt.Sprintf("# %s\n\n", title))
	sb.WriteString("> **Source of Truth**: Procedural index generated via `ogt docs todo`.\n")
	sb.WriteString(fmt.Sprintf("> **Generated**: %s | **Tasks Tracked**: %d\n\n", time.Now().Format("2006-01-02 15:04:05"), totalTasks))

	if totalTasks == 0 {
		sb.WriteString("No tasks found matching current filter criteria.\n")
		return sb.String(), nil
	}

	// Status breakdown
	stCounts := make(map[string]int)
	for _, t := range tasks {
		stCounts[t.Status]++
	}

	sb.WriteString("## 1. Executive Status Summary\n\n")
	sb.WriteString("| Status Column | Count | Share | Description |\n")
	sb.WriteString("| :--- | :---: | :---: | :--- |\n")
	for _, st := range StatusReportOrder {
		cnt := stCounts[st]
		if cnt == 0 && !opts.IncludeAll {
			continue
		}
		pct := float64(0)
		if totalTasks > 0 {
			pct = (float64(cnt) / float64(totalTasks)) * 100
		}
		badge := StatusDisplayLabels[st]
		if badge == "" {
			badge = st
		}
		desc := StatusExplanations[st]
		sb.WriteString(fmt.Sprintf("| **%s** | **%d** | %.1f%% | %s |\n", badge, cnt, pct, desc))
	}
	sb.WriteString(fmt.Sprintf("| **Total** | **%d** | **100.0%%** | Comprehensive task census |\n\n", totalTasks))

	// Group tasks by domain
	tasksByDomain := make(map[string][]Task)
	domainCounts := make(map[string]map[string]int)
	var discoveredDomains []string
	seenDomains := make(map[string]bool)

	for _, t := range tasks {
		_, dom := GetDomainForRelDocs(t.RelDocs)
		tasksByDomain[dom] = append(tasksByDomain[dom], t)
		if domainCounts[dom] == nil {
			domainCounts[dom] = make(map[string]int)
		}
		domainCounts[dom][t.Status]++
		if !seenDomains[dom] {
			seenDomains[dom] = true
			discoveredDomains = append(discoveredDomains, dom)
		}
	}

	sort.Strings(discoveredDomains)
	activeDomainOrder := discoveredDomains

	// Kanban Matrix
	sb.WriteString("## 2. Kanban Matrix by Functional Domain\n\n")
	sb.WriteString("| Functional Domain | 🚫 Blocked | 🚧 In Progress | 🔍 Done in Review | ⏳ Pending | ✅ Done / Shipped | 📝 Draft | Total | % Complete* |\n")
	sb.WriteString("| :--- | :---: | :---: | :---: | :---: | :---: | :---: | :---: | :---: |\n")

	for _, dom := range activeDomainOrder {
		dTasks := tasksByDomain[dom]
		dc := domainCounts[dom]
		doneCnt := dc["done"] + dc["done-and-shipped"] + dc["closed"]
		domTotal := len(dTasks)
		pct := float64(0)
		if domTotal > 0 {
			pct = (float64(doneCnt) / float64(domTotal)) * 100
		}
		sb.WriteString(fmt.Sprintf("| **%s** | %d | %d | %d | %d | %d | %d | %d | **%.1f%%** |\n",
			dom, dc["blocked"], dc["in-progress"], dc["done-in-review"], dc["pending"], doneCnt, dc["draft"], domTotal, pct))
	}
	sb.WriteString("\n*\\*Note: % Complete counts `done` + `done-and-shipped` + `closed`.*\n\n")

	// Detailed task boards
	sb.WriteString("## 3. Detailed Kanban Boards Grouped by Category & Status\n\n")

	for _, dom := range activeDomainOrder {
		domTasks := tasksByDomain[dom]
		sb.WriteString(fmt.Sprintf("---\n\n### %s\n\n", dom))

		for _, st := range StatusReportOrder {
			var stRecs []Task
			for _, t := range domTasks {
				if t.Status == st {
					stRecs = append(stRecs, t)
				}
			}
			if len(stRecs) == 0 {
				continue
			}

			badge := StatusDisplayLabels[st]
			if badge == "" {
				badge = st
			}
			sb.WriteString(fmt.Sprintf("#### %s (%d)\n\n", badge, len(stRecs)))
			sb.WriteString("| Epic | Task / Link | Title | Short Description |\n")
			sb.WriteString("| :--- | :--- | :--- | :--- |\n")

			for _, r := range stRecs {
				epic, _ := GetDomainForRelDocs(r.RelDocs)
				epicShort := epic

				taskMdPath := filepath.Join(r.Path, TaskRequired)
				linkTarget := taskMdPath
				if opts.UseFileURI {
					linkTarget = "file://" + filepath.ToSlash(taskMdPath)
				}

				titleText := r.Title
				if titleText == "" {
					titleText = r.Slug
				}
				descText := r.Description

				sb.WriteString(fmt.Sprintf("| `%s` | [%s](%s) | **%s** | %s |\n",
					epicShort, r.Slug, linkTarget, titleText, descText))
			}
			sb.WriteString("\n")
		}
	}

	return sb.String(), nil
}
