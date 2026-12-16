package docsindex

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type docReferenceEntry struct {
	path  string
	parts []string
	areas map[string]bool
	dir   bool
}
type DocReferenceIndex struct {
	root    string
	entries []docReferenceEntry
}

// Layout prefixes describe areas, not aliases for individual features. The
// index derives every candidate from the selected checkout's current folders.
var docLayoutAreas = map[string]bool{"feature": true, "core": true, "front": true, "back": true, "content": true, "contents": true}

func referenceParts(address string) ([]string, map[string]bool) {
	address = strings.TrimPrefix(address, "docs/")
	parts := strings.Split(address, "/")
	areas := map[string]bool{}
	var result []string
	for i := 0; i < len(parts); i++ {
		part := parts[i]
		if part == ".todo" && i+1 < len(parts) && isTodoStatus(parts[i+1]) {
			i++
			continue
		}
		if i < len(parts)-1 && docLayoutAreas[part] {
			areas[part] = true
			continue
		}
		result = append(result, strings.Split(part, "_")...)
	}
	return result, areas
}

func BuildDocReferenceIndex(docsRoot string) (*DocReferenceIndex, error) {
	root, err := filepath.Abs(docsRoot)
	if err != nil {
		return nil, err
	}
	x := &DocReferenceIndex{root: root}
	err = filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if path == root {
			return nil
		}
		if d.IsDir() && d.Name() == ".chat" {
			return filepath.SkipDir
		}
		if d.IsDir() && isTodoStatus(d.Name()) && filepath.Base(filepath.Dir(path)) == ".todo" {
			return nil
		}
		rel := relDocs(root, path)
		parts, areas := referenceParts(rel)
		x.entries = append(x.entries, docReferenceEntry{path, parts, areas, d.IsDir()})
		return nil
	})
	return x, err
}

// Resolve accepts legacy area addresses without rewriting their source. Exact
// matches win; otherwise the longest shared slug suffix must select one target.
// A filename alone is never enough to infer a moved document.
func (x *DocReferenceIndex) Resolve(address string) (string, error) {
	path, err := DocsAddressPath(x.root, address)
	if err != nil {
		return "", err
	}
	if _, err = os.Stat(path); err == nil {
		if docsContains(x.root, path) {
			return path, nil
		}
		return "", fmt.Errorf("reference escapes this checkout's docs: %s", address)
	}
	rel := relDocs(x.root, path)
	parts, areas := referenceParts(rel)
	best := 0
	var matches []string
	for _, candidate := range x.entries {
		i, j, n := len(parts)-1, len(candidate.parts)-1, 0
		for i >= 0 && j >= 0 && parts[i] == candidate.parts[j] {
			n++
			i--
			j--
		}
		if n < 2 && !(candidate.dir && n == 1) {
			continue
		}
		score := n * 10
		for area := range areas {
			if area != "feature" && candidate.areas[area] {
				score++
			}
		}
		if score > best {
			best = score
			matches = nil
		}
		if score == best {
			matches = append(matches, candidate.path)
		}
	}
	sort.Strings(matches)
	if len(matches) == 1 {
		if docsContains(x.root, matches[0]) {
			return matches[0], nil
		}
		return "", fmt.Errorf("reference escapes this checkout's docs: %s", address)
	}
	if len(matches) > 1 {
		return "", fmt.Errorf("ambiguous docs reference %s: %s", address, strings.Join(matches, ", "))
	}
	return "", fmt.Errorf("unresolved docs reference: %s", address)
}

// ResolveReference preserves old document spellings as compatibility inputs.
// Normal docs-root addresses keep precedence; context is used only for legacy
// document-local links, and every result must remain inside this checkout.
func (x *DocReferenceIndex) ResolveReference(source, address string) (string, error) {
	clean := address
	for strings.HasPrefix(clean, "../") || strings.HasPrefix(clean, "./") {
		if strings.HasPrefix(clean, "../") {
			clean = strings.TrimPrefix(clean, "../")
		} else {
			clean = strings.TrimPrefix(clean, "./")
		}
	}
	path, err := x.Resolve(clean)
	if err == nil {
		return path, nil
	}
	if strings.HasPrefix(clean, "docs/") || strings.HasPrefix(clean, "feature/") {
		return "", err
	}
	if filepath.IsAbs(source) {
		candidate := filepath.Join(filepath.Dir(source), address)
		if _, e := os.Stat(candidate); e == nil && docsContains(x.root, candidate) {
			return candidate, nil
		}
		if epic, _, ok := strings.Cut(relDocs(x.root, source), "/.todo/"); ok {
			if candidate, e := x.Resolve(epic + "/" + clean); e == nil {
				return candidate, nil
			}
		}
		for dir := filepath.Dir(source); dir != x.root && dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
			if IsEpicRoot(dir) {
				candidate := filepath.Join(dir, clean)
				if _, e := os.Stat(candidate); e == nil && docsContains(x.root, candidate) {
					return candidate, nil
				}
				break
			}
		}
	}
	if !strings.Contains(clean, "/") && clean != "feature.md" && clean != "task.md" && clean != "plan.md" && clean != "status.md" && clean != "README.md" {
		var found []string
		for _, entry := range x.entries {
			if !entry.dir && filepath.Base(entry.path) == clean {
				found = append(found, entry.path)
			}
		}
		if len(found) == 1 && docsContains(x.root, found[0]) {
			return found[0], nil
		}
	}
	return "", err
}
