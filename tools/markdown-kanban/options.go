package kanban

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// TaskFilename is the Markdown file required in a card directory.
const TaskFilename = "task.md"

// ColumnRollup determines how a column contributes to epic counts.
type ColumnRollup string

const (
	ColumnOpen   ColumnRollup = "open"
	ColumnDone   ColumnRollup = "done"
	ColumnClosed ColumnRollup = "closed"
)

// Column defines one .todo subdirectory in display order.
type Column struct {
	Name   string       `json:"name"`
	Active bool         `json:"active,omitempty"`
	Rollup ColumnRollup `json:"rollup,omitempty"`
}

// Options selects a root directory, its docs location, and workflow columns.
// Root defaults to the working directory and DocsRoot to "docs" under Root.
// A nil Columns slice selects the default workflow.
type Options struct {
	Root     string
	DocsRoot string
	Columns  []Column
}

// DefaultColumns returns a fresh copy of the original docs board workflow.
func DefaultColumns() []Column {
	return []Column{
		{Name: "draft", Active: true},
		{Name: "pending", Active: true},
		{Name: "blocked", Active: true},
		{Name: "in-progress", Active: true},
		{Name: "done-in-review", Active: true},
		{Name: "rejected", Rollup: ColumnClosed},
		{Name: "archived", Rollup: ColumnClosed},
		{Name: "done", Rollup: ColumnDone},
		{Name: "done-and-shipped", Rollup: ColumnDone},
		{Name: "closed", Rollup: ColumnClosed},
	}
}

// ColumnNames returns the requested column names in display order.
func ColumnNames(columns []Column, activeOnly bool) []string {
	names := make([]string, 0, len(columns))
	for _, column := range columns {
		if !activeOnly || column.Active {
			names = append(names, column.Name)
		}
	}
	return names
}

// RoleFiles returns the recognized filenames in an epic directory.
func RoleFiles() []string {
	return []string{
		"feature.md", "plan.md", "status.md", "pending.md", "human-report.md",
		"contracts.md", "verification.md", "README.md",
	}
}

var columnName = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

func validateColumns(columns []Column) error {
	if len(columns) == 0 {
		return fmt.Errorf("board workflow requires at least one column")
	}
	names := make(map[string]bool, len(columns))
	for _, column := range columns {
		if !columnName.MatchString(column.Name) || names[column.Name] {
			return fmt.Errorf("invalid or repeated column %q", column.Name)
		}
		switch column.Rollup {
		case "", ColumnOpen, ColumnDone, ColumnClosed:
		default:
			return fmt.Errorf("invalid rollup %q for column %q", column.Rollup, column.Name)
		}
		names[column.Name] = true
	}
	return nil
}

func resolveRoots(root, docsRoot string) (string, string, error) {
	if root == "" {
		root = "."
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		return "", "", err
	}
	if docsRoot == "" {
		docsRoot = "docs"
	}
	if !filepath.IsAbs(docsRoot) {
		docsRoot = filepath.Join(absolute, docsRoot)
	}
	docsRoot = filepath.Clean(docsRoot)
	info, err := os.Stat(docsRoot)
	if err != nil {
		return "", "", fmt.Errorf("open docs root: %w", err)
	}
	if !info.IsDir() {
		return "", "", fmt.Errorf("docs root is not a directory: %s", docsRoot)
	}
	return absolute, docsRoot, nil
}
