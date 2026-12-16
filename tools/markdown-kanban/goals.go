package kanban

import "strings"

// CountTaskGoals returns checkbox progress, using the task acceptance section when present.
func CountTaskGoals(text string) BoardGoals {
	var done, total int
	lines := strings.Split(text, "\n")
	inSection := false
	anySection := false
	for _, line := range lines {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "## ") {
			low := strings.ToLower(t)
			inSection = strings.Contains(low, "acceptance")
			if inSection {
				anySection = true
			}
			continue
		}
		if anySection && !inSection {
			continue
		}
		switch {
		case strings.HasPrefix(t, "- [ ]"), strings.HasPrefix(t, "* [ ]"):
			total++
		case strings.HasPrefix(t, "- [x]"), strings.HasPrefix(t, "- [X]"),
			strings.HasPrefix(t, "* [x]"), strings.HasPrefix(t, "* [X]"):
			total++
			done++
		}
	}
	return BoardGoals{Done: done, Total: total}
}
