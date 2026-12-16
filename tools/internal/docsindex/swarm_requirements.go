package docsindex

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SwarmRequirements returns the .requires slugs that cannot yet be scheduled.
// NextAll checks that a reference resolves. Writers additionally need an accepted
// task, or a nonempty epic whose tasks are all accepted. Never choose between
// ambiguous targets. A local target takes precedence over other epics.
func SwarmRequirements(docsRoot, taskDir string) ([]string, error) {
	entries, err := os.ReadDir(taskDir)
	if err != nil {
		return nil, err
	}
	var waiting []string
	for _, entry := range entries {
		kind, slots, ok := parseCoordName(entry.Name())
		if !ok || kind != CoordRequires {
			continue
		}
		if len(slots) != 1 || !validSlug(slots[0]) || !entry.Type().IsRegular() {
			return nil, fmt.Errorf("invalid dependency marker %s", entry.Name())
		}
		slug := slots[0]
		matches, ready, err := swarmTarget(filepath.Dir(filepath.Dir(filepath.Dir(taskDir))), slug)
		if err != nil {
			return nil, err
		}
		if matches == 0 {
			matches, ready, err = swarmTarget(docsRoot, slug)
			if err != nil {
				return nil, err
			}
		}
		if matches != 1 || !ready {
			waiting = append(waiting, slug)
		}
	}
	return waiting, nil
}

func swarmTarget(scope, slug string) (int, bool, error) {
	matches := 0
	accepted := false
	err := filepath.WalkDir(scope, func(p string, e os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if e.IsDir() && (e.Name() == "node_modules" || e.Name() == ".git") {
			return filepath.SkipDir
		}
		if !e.Type().IsRegular() || filepath.Base(filepath.Dir(p)) != slug {
			return nil
		}
		switch e.Name() {
		case TaskRequired:
			matches++
			accepted = swarmAcceptedTask(p)
		case "feature.md":
			matches++
			tasks := 0
			complete := true
			err := filepath.WalkDir(filepath.Dir(p), func(child string, entry os.DirEntry, err error) error {
				if err != nil {
					return err
				}
				if entry.Name() == TaskRequired && entry.Type().IsRegular() && strings.Contains(filepath.ToSlash(child), "/.todo/") {
					tasks++
					complete = complete && swarmAcceptedTask(child)
				}
				return nil
			})
			if err != nil {
				return err
			}
			accepted = tasks > 0 && complete
		}
		return nil
	})
	return matches, accepted, err
}

func swarmAcceptedTask(p string) bool {
	col := filepath.Dir(filepath.Dir(p))
	if filepath.Base(filepath.Dir(col)) != ".todo" {
		return false
	}
	status := filepath.Base(col)
	return status == "done" || status == "done-and-shipped"
}
