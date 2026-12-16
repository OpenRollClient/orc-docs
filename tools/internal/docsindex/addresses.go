package docsindex

import (
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var docLinkPattern = regexp.MustCompile(`\]\(([^)\n]+)\)`)
var docSpanPattern = regexp.MustCompile("`([^`\\n]+)`")

// GuardDocsAddresses rejects document/CWD-relative spelling. Docs namespaces
// always resolve against the selected checkout, independently of source location.
func GuardDocsAddresses(docsRoot string) ([]GuardIssue, error) {
	var issues []GuardIssue
	x, err := BuildTaskReferenceIndex(docsRoot)
	if err != nil {
		return nil, err
	}
	err = filepath.WalkDir(docsRoot, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".chat" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".md") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		seen := map[string]bool{}
		body := ReferenceValidationBody(string(data))
		for _, pattern := range []*regexp.Regexp{docLinkPattern, docSpanPattern} {
			for _, m := range pattern.FindAllStringSubmatch(body, -1) {
				ref, e := url.PathUnescape(m[1])
				if e != nil || seen[ref] {
					continue
				}
				seen[ref] = true
				if strings.HasPrefix(ref, TaskRefPrefix) {
					if ref == TaskRefPrefix || strings.ContainsAny(strings.TrimPrefix(ref, TaskRefPrefix), "<>*{}") {
						continue
					}
					if _, e := x.Resolve(path, ref); e != nil {
						issues = append(issues, GuardIssue{Severity: "error", Path: relDocs(docsRoot, path), Code: "unresolved_task_reference", Message: e.Error()})
					}
					continue
				}
				// Existing ordinary references are checked by the compatibility resolver;
				// their spelling never requires a bulk documentation rewrite.
			}
		}
		return nil
	})
	return issues, err
}
