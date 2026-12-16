package docsindex

import (
	"strings"
	"testing"
)

func TestParseTaskMarkdown(t *testing.T) {
	raw := `---
updated: 2026-08-19
owner: agent
---

# One adoption seam runs on every path that establishes a session

**Descends from:** work made signed out belongs to whoever signs in

## Why this exists
Adoption is implemented per-domain and called by name.
Every new domain that keeps anon state must re-derive a bucket key.

## What to build
- An adoption registry on the auth service.
`
	title, desc := ParseTaskMarkdown(raw, "fallback-slug")
	if title != "One adoption seam runs on every path that establishes a session" {
		t.Fatalf("unexpected title: %q", title)
	}
	if !strings.HasPrefix(desc, "Adoption is implemented per-domain") {
		t.Fatalf("unexpected desc: %q", desc)
	}
}

func TestCleanMarkdownCell(t *testing.T) {
	in := "First line\nSecond | with pipe | and   multiple spaces"
	out := CleanMarkdownCell(in, 40)
	if strings.Contains(out, "\n") {
		t.Errorf("expected no newlines in %q", out)
	}
	if !strings.Contains(out, "\\|") {
		t.Errorf("expected escaped pipes in %q", out)
	}
	if len(out) > 40 {
		t.Errorf("expected length <= 40, got %d: %q", len(out), out)
	}
}

func TestRenderMarkdownKanbanReport(t *testing.T) {
	tasks := []Task{
		{
			Path:        "/root/docs/core/board/.todo/in-progress/task-a",
			RelDocs:     "feature/board/.todo/in-progress/task-a",
			Status:      "in-progress",
			Slug:        "task-a",
			Title:       "Task Alpha",
			Description: "Alpha short description",
			HasTask:     true,
		},
		{
			Path:        "/root/docs/core/board/.todo/blocked/task-b",
			RelDocs:     "feature/board/.todo/blocked/task-b",
			Status:      "blocked",
			Slug:        "task-b",
			Title:       "Task Beta",
			Description: "Beta short description",
			HasTask:     true,
		},
		{
			Path:        "/root/docs/front/design_system/.todo/done/task-c",
			RelDocs:     "feature/front/design_system/.todo/done/task-c",
			Status:      "done",
			Slug:        "task-c",
			Title:       "Task Gamma",
			Description: "Gamma short description",
			HasTask:     true,
		},
	}

	report, err := RenderMarkdownKanbanReport("/root/docs", tasks, ReportOptions{
		Title:      "Test Kanban Report",
		IncludeAll: true,
		UseFileURI: true,
	})
	if err != nil {
		t.Fatalf("RenderMarkdownKanbanReport failed: %v", err)
	}

	if !strings.Contains(report, "# Test Kanban Report") {
		t.Errorf("missing header in report")
	}
	if !strings.Contains(report, "## 1. Executive Status Summary") {
		t.Errorf("missing summary in report")
	}
	if !strings.Contains(report, "## 2. Kanban Matrix by Functional Domain") {
		t.Errorf("missing matrix in report")
	}
	if !strings.Contains(report, "Task Alpha") || !strings.Contains(report, "Task Beta") || !strings.Contains(report, "Task Gamma") {
		t.Errorf("missing task titles in report")
	}
	if !strings.Contains(report, "file:///root/docs/core/board/.todo/in-progress/task-a/task.md") {
		t.Errorf("missing file URI link in report")
	}
}
