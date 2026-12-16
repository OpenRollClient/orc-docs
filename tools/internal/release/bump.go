package release

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"ogt/internal/docsindex"
)

var semverRe = regexp.MustCompile(`^(\d+)\.(\d+)\.(\d+)$`)

// ParseSemver parses X.Y.Z.
func ParseSemver(s string) (x, y, z int, err error) {
	s = strings.TrimSpace(s)
	// strip +build metadata
	if i := strings.IndexByte(s, '+'); i >= 0 {
		s = s[:i]
	}
	m := semverRe.FindStringSubmatch(s)
	if m == nil {
		return 0, 0, 0, fmt.Errorf("invalid semver %q", s)
	}
	x, _ = strconv.Atoi(m[1])
	y, _ = strconv.Atoi(m[2])
	z, _ = strconv.Atoi(m[3])
	return x, y, z, nil
}

// FormatSemver formats X.Y.Z.
func FormatSemver(x, y, z int) string {
	return fmt.Sprintf("%d.%d.%d", x, y, z)
}

// FullVersion builds X.Y.Z+YYYYMMDD[rev].
func FullVersion(semver, day, rev string) string {
	v := semver + "+" + day
	if rev != "" {
		v += rev
	}
	return v
}

// CDNPrefix builds vX.Y.Z-YYYYMMDD[rev].
func CDNPrefix(semver, day, rev string) string {
	p := "v" + semver + "-" + day
	if rev != "" {
		p += rev
	}
	return p
}

// GitTag builds annotated-tag name vX.Y.Z-YYYYMMDD[rev] (no +).
func GitTag(semver, day, rev string) string {
	return CDNPrefix(semver, day, rev)
}

// VersionSlug is X.Y.Z-YYYYMMDD[rev] (no leading v, no +) for branch paths.
func VersionSlug(semver, day, rev string) string {
	return strings.TrimPrefix(GitTag(semver, day, rev), "v")
}

// ReleaseBranch builds the version history branch: releases/X.Y.Z-YYYYMMDD[rev].
// Live production pointer stays on branch "releases/release".
func ReleaseBranch(semver, day, rev string) string {
	return "releases/" + VersionSlug(semver, day, rev)
}

// WorktreePathForReleaseBranch maps releases/foo → .worktrees/releases/foo
// (nested dir under monorepo .worktrees, not on the shared master checkout).
func WorktreePathForReleaseBranch(orcRoot, branch string) string {
	// branch "releases/release" → .worktrees/releases/release
	// branch "releases/staging" → .worktrees/releases/staging
	// branch "releases/1.2.3-20260807" → .worktrees/releases/1.2.3-20260807
	if strings.HasPrefix(branch, "releases/") {
		return filepath.Join(orcRoot, ".worktrees", filepath.FromSlash(branch))
	}
	return filepath.Join(orcRoot, ".worktrees", strings.ReplaceAll(branch, "/", "-"))
}

// BumpSeverity ranks bump strings.
func BumpSeverity(b string) int {
	switch b {
	case "major":
		return 3
	case "minor":
		return 2
	case "patch":
		return 1
	default:
		return 0
	}
}

// MaxBump returns the highest severity among events.
func MaxBump(events []ShipEvent) string {
	best := "none"
	for _, e := range events {
		if BumpSeverity(e.Bump) > BumpSeverity(best) {
			best = e.Bump
		}
	}
	if best == "none" && len(events) > 0 {
		return "patch"
	}
	return best
}

// ApplyBump applies major/minor/patch to semver.
func ApplyBump(semver, bump string) (string, error) {
	x, y, z, err := ParseSemver(semver)
	if err != nil {
		return "", err
	}
	switch bump {
	case "major":
		x++
		y, z = 0, 0
	case "minor":
		y++
		z = 0
	case "patch", "none", "":
		if bump == "none" || bump == "" {
			// still allow build-only; leave triple
			break
		}
		z++
	default:
		return "", fmt.Errorf("unknown bump %q", bump)
	}
	return FormatSemver(x, y, z), nil
}

// EpicDepthAndBump computes area, depth under area, and default bump from epic path
// relative to docs/ (e.g. core/board/main-menu).
func EpicDepthAndBump(epicRelDocs string) (area string, depth int, bump string) {
	epicRelDocs = strings.Trim(filepath.ToSlash(epicRelDocs), "/")
	parts := strings.Split(epicRelDocs, "/")
	if len(parts) == 0 || parts[0] == "" || parts[0] == "." {
		return "unknown", 0, "patch"
	}
	area = parts[0]
	// depth under area: core/board = 1, core/board/main-menu = 2
	depth = len(parts) - 1
	if depth < 1 {
		depth = 1
	}
	switch area {
	case "core":
		if depth == 1 {
			bump = "major"
		} else if depth == 2 {
			bump = "minor"
		} else {
			bump = "patch"
		}
	case "front":
		if depth == 1 {
			bump = "minor"
		} else {
			bump = "patch"
		}
	default:
		bump = "patch"
	}
	return area, depth, bump
}

// ResolveEpic walks up from taskAbs to find nearest feature.md; returns epic abs and docs-relative.
func ResolveEpic(docsRoot, taskAbs string) (epicAbs, epicRel string, featurePath string, err error) {
	dir := taskAbs
	// if under .todo, jump to epic root first
	for {
		if filepath.Base(dir) == ".todo" {
			dir = filepath.Dir(dir)
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	// walk up looking for feature.md
	for {
		feat := filepath.Join(dir, "feature.md")
		if st, e := os.Stat(feat); e == nil && !st.IsDir() {
			rel, e := filepath.Rel(docsRoot, dir)
			if e != nil {
				return dir, filepath.ToSlash(dir), feat, nil
			}
			return dir, filepath.ToSlash(rel), feat, nil
		}
		if filepath.Clean(dir) == filepath.Clean(docsRoot) {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", "", "", fmt.Errorf("no feature.md epic above %s", taskAbs)
}

// TitleFromTaskMd reads first markdown H1 from task.md.
func TitleFromTaskMd(taskDir string) string {
	b, err := os.ReadFile(filepath.Join(taskDir, docsindex.TaskRequired))
	if err != nil {
		return filepath.Base(taskDir)
	}
	for _, line := range strings.Split(string(b), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "# ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "# "))
		}
	}
	return filepath.Base(taskDir)
}

// NextRev returns next letter rev for this semver+day given existing full versions.
// Empty current rev means first is ""; next rebuild is "b", then "c"...
func NextRev(existingFull []string, semver, day string, reuse bool) string {
	if reuse {
		// find max rev already used for this semver+day
		prefix := semver + "+" + day
		max := ""
		for _, v := range existingFull {
			if v == prefix {
				if max == "" {
					max = "" // bare is "first"
				}
				continue
			}
			if strings.HasPrefix(v, prefix) {
				suf := strings.TrimPrefix(v, prefix)
				if isRevSuffix(suf) && suf > max {
					max = suf
				}
			}
		}
		return max // reuse same (including "")
	}
	// auto-increment: if bare exists or any rev, next free letter starting b
	prefix := semver + "+" + day
	used := map[string]bool{"": false}
	hasBare := false
	for _, v := range existingFull {
		if v == prefix {
			hasBare = true
			used[""] = true
			continue
		}
		if strings.HasPrefix(v, prefix) {
			suf := strings.TrimPrefix(v, prefix)
			if isRevSuffix(suf) {
				used[suf] = true
			}
		}
	}
	if !hasBare && len(used) <= 1 {
		// no prior cut today for this triple → no letter
		// but used only has "" false
		any := false
		for k, v := range used {
			if k != "" && v {
				any = true
			}
		}
		if !any {
			return ""
		}
	}
	// start from b
	for c := 'b'; c <= 'z'; c++ {
		s := string(c)
		if !used[s] {
			return s
		}
	}
	// overflow numeric
	for n := 2; n < 1000; n++ {
		s := fmt.Sprintf(".%d", n)
		if !used[s] {
			return s
		}
	}
	return ".x"
}

func isRevSuffix(s string) bool {
	if s == "" {
		return true
	}
	if len(s) == 1 && s[0] >= 'a' && s[0] <= 'z' {
		return true
	}
	if strings.HasPrefix(s, ".") {
		_, err := strconv.Atoi(s[1:])
		return err == nil
	}
	return false
}

// UTCDay returns YYYYMMDD UTC now.
func UTCDay() string {
	return time.Now().UTC().Format("20060102")
}

// CollectExistingVersions scans VERSION, current.json, and ship-log releaseIds.
func CollectExistingVersions(orcRoot string) []string {
	var out []string
	if c, err := ReadCurrent(orcRoot); err == nil && c.Version != "" {
		out = append(out, c.Version)
	}
	if b, err := os.ReadFile(filepath.Join(orcRoot, VERSIONRel)); err == nil {
		out = append(out, strings.TrimSpace(string(b)))
	}
	if ships, err := ReadShips(orcRoot); err == nil {
		for _, e := range ships {
			if e.ReleaseID != "" {
				out = append(out, e.ReleaseID)
			}
		}
	}
	return out
}
