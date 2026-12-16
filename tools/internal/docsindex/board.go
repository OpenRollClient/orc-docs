package docsindex

import kanban "github.com/OpenRollClient/markdown-kanban"

// BuildBoard keeps OGT checkout detection and delegates scanning to the board package.
func BuildBoard(repoRoot string) (*kanban.BoardSnapshot, error) {
	root, docsRoot, err := DetectRoots(repoRoot)
	if err != nil {
		return nil, err
	}
	return kanban.Scan(kanban.Options{Root: root, DocsRoot: docsRoot})
}

// BoardSummary renders the same snapshot for OGT's text output.
func BoardSummary(snapshot *kanban.BoardSnapshot) string {
	return kanban.BoardSummary(snapshot)
}
