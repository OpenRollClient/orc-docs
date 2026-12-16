package release

import (
	"os"
	"path/filepath"
	"strings"

	"ogt/internal/docsindex"
)

// SyncDoneAndShipped walks docs for .todo/done-and-shipped/** and appends missing ledger lines.
func SyncDoneAndShipped(orcRoot, docsRoot string, actor string) (added int, events []ShipEvent, err error) {
	var found []string
	err = filepath.WalkDir(docsRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil || !d.IsDir() {
			return nil
		}
		// .../.todo/done-and-shipped/<slug>
		if filepath.Base(filepath.Dir(path)) != "done-and-shipped" {
			return nil
		}
		if filepath.Base(filepath.Dir(filepath.Dir(path))) != ".todo" {
			return nil
		}
		if !fileExists(filepath.Join(path, docsindex.TaskRequired)) {
			return nil
		}
		found = append(found, path)
		return nil
	})
	if err != nil {
		return 0, nil, err
	}
	for _, taskAbs := range found {
		ev, err := EventFromTaskDir(orcRoot, docsRoot, taskAbs, actor)
		if err != nil {
			continue
		}
		ok, err := TaskAlreadyLogged(orcRoot, ev.Task)
		if err != nil {
			return added, events, err
		}
		if ok {
			continue
		}
		if err := AppendShip(orcRoot, ev); err != nil {
			return added, events, err
		}
		added++
		events = append(events, ev)
	}
	return added, events, nil
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// EventFromTaskDir builds a ShipEvent for a task directory.
func EventFromTaskDir(orcRoot, docsRoot, taskAbs, actor string) (ShipEvent, error) {
	relTask, err := filepath.Rel(orcRoot, taskAbs)
	if err != nil {
		relTask = taskAbs
	}
	relTask = filepath.ToSlash(relTask)
	slug := filepath.Base(taskAbs)
	epicAbs, epicRel, feat, err := ResolveEpic(docsRoot, taskAbs)
	_ = epicAbs
	if err != nil {
		// still log with patch under unknown
		return ShipEvent{
			Task:  relTask,
			Slug:  slug,
			Epic:  "",
			Area:  "unknown",
			Depth: 0,
			Bump:  "patch",
			Title: TitleFromTaskMd(taskAbs),
			Actor: actor,
		}, nil
	}
	area, depth, bump := EpicDepthAndBump(epicRel)
	featRel, _ := filepath.Rel(orcRoot, feat)
	return ShipEvent{
		Task:        relTask,
		Slug:        slug,
		Epic:        "docs/" + strings.TrimPrefix(epicRel, "docs/"),
		EpicFeature: filepath.ToSlash(featRel),
		Area:        area,
		Depth:       depth,
		Bump:        bump,
		Title:       TitleFromTaskMd(taskAbs),
		Actor:       actor,
	}, nil
}

// RecordMoveToShipped records a ship if status is done-and-shipped.
func RecordMoveToShipped(orcRoot, docsRoot, taskAbs, actor string) error {
	st := filepath.Base(filepath.Dir(taskAbs))
	if st != "done-and-shipped" {
		return nil
	}
	ev, err := EventFromTaskDir(orcRoot, docsRoot, taskAbs, actor)
	if err != nil {
		return err
	}
	ok, err := TaskAlreadyLogged(orcRoot, ev.Task)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	return AppendShip(orcRoot, ev)
}
