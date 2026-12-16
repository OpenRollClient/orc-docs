package docsindex

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// SwarmFile is the task-local companion to a regular .claim marker.
// Presence pins the claim until a matching agent and run explicitly release it.
const SwarmFile = ".swarm.json"

type SwarmLease struct {
	Owner         string            `json:"owner"`
	Agent         string            `json:"agent"`
	RunID         string            `json:"runId"`
	ParentSession string            `json:"parentSession"`
	Workers       map[string]string `json:"workers"` // worker session ID -> canonical agent
	Paths         []string          `json:"paths"`   // repo-relative paths, reserving entire subtrees
	Claim         string            `json:"claim,omitempty"`
}

var swarmID = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,127}$`)

// ValidateSwarmPaths keeps reservations literal and comparable on all hosts.
func ValidateSwarmPaths(paths []string) error {
	if len(paths) == 0 {
		return fmt.Errorf("at least one reserved path is required")
	}
	for i, p := range paths {
		if p == "." || !fs.ValidPath(p) || strings.ContainsAny(p, "\\:*?[]\x00\r\n") || p != strings.TrimSpace(p) || slices.Contains(paths[:i], p) {
			return fmt.Errorf("invalid or duplicate checkout path %q", p)
		}
	}
	return nil
}

// SwarmOverlap includes file-vs-directory and whole-directory conflicts.
func SwarmOverlap(a, b []string) bool {
	for _, x := range a {
		for _, y := range b {
			if x == y || strings.HasPrefix(x, y+"/") || strings.HasPrefix(y, x+"/") {
				return true
			}
		}
	}
	return false
}

func (s SwarmLease) validate() error {
	if !validSlug(s.Agent) || !swarmID.MatchString(s.Owner) || !swarmID.MatchString(s.RunID) || !swarmID.MatchString(s.ParentSession) || len(s.Workers) == 0 {
		return fmt.Errorf("swarm requires owner, agent, runId, parentSession and workers")
	}
	for id, agent := range s.Workers {
		if !swarmID.MatchString(id) || id == s.ParentSession || !validSlug(agent) {
			return fmt.Errorf("invalid worker identity for %q", id)
		}
	}
	return ValidateSwarmPaths(s.Paths)
}

// ReadSwarm returns nil only if there is no swarm metadata. A broken pair
// requires explicit reconciliation, never an automatic takeover.
func ReadSwarm(taskDir string) (*SwarmLease, error) {
	file := filepath.Join(taskDir, SwarmFile)
	info, err := os.Lstat(file)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("invalid swarm metadata %s", file)
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, err
	}
	var s SwarmLease
	d := json.NewDecoder(bytes.NewReader(data))
	d.DisallowUnknownFields()
	if err = d.Decode(&s); err != nil {
		return nil, err
	}
	if d.Decode(new(any)) != io.EOF {
		return nil, fmt.Errorf("trailing data in %s", file)
	}
	if err = s.validate(); err != nil {
		return nil, err
	}
	k, slots, ok := parseCoordName(s.Claim)
	if !ok || k != CoordClaim || len(slots) != 2 || slots[0] != s.Agent || !digitsOnly.MatchString(slots[1]) {
		return nil, fmt.Errorf("invalid claim in %s", file)
	}
	entries, err := os.ReadDir(taskDir)
	if err != nil {
		return nil, err
	}
	matched := false
	for _, entry := range entries {
		if !strings.HasPrefix(entry.Name(), ".claim.") {
			continue
		}
		if entry.Name() != s.Claim || !entry.Type().IsRegular() {
			return nil, fmt.Errorf("conflicting claim in %s", taskDir)
		}
		matched = true
	}
	if !matched {
		return nil, fmt.Errorf("missing claim in %s", taskDir)
	}
	return &s, nil
}

var digitsOnly = regexp.MustCompile(`^[0-9]{1,18}$`)

func swarmPresent(dir string) bool {
	_, err := os.Lstat(filepath.Join(dir, SwarmFile))
	return !errors.Is(err, fs.ErrNotExist)
}

func denySwarm(dir string) error {
	if swarmPresent(dir) {
		return fmt.Errorf("swarm reservation held, release with matching agent and run ID first")
	}
	return nil
}

// mkdir is atomic across OGT processes. Never steal a stale lock. If a
// writer was interrupted, first reconcile the task's pair of dotfiles.
func lockCoord(dir string) (func(), error) {
	lock := filepath.Join(dir, ".swarm.lock")
	if err := os.Mkdir(lock, 0700); err != nil {
		return nil, fmt.Errorf("coordination lock: %w", err)
	}
	return func() { _ = os.Remove(lock) }, nil
}

// ValidateSwarmScope enforces checkout-relative literal scopes. A reserved path can be newly
// created but no existing component may be a symlink to a different scope.
func ValidateSwarmScope(root, rel string) error {
	current := root
	for _, part := range strings.Split(rel, "/") {
		current = filepath.Join(current, part)
		info, err := os.Lstat(current)
		if errors.Is(err, fs.ErrNotExist) {
			break
		}
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("symlink in scope %s", current)
		}
	}
	return nil
}

func swarmLocks(docsRoot, taskDir string, write bool) (func(), error) {
	rel, err := filepath.Rel(docsRoot, taskDir)
	if err != nil || !filepath.IsLocal(rel) || filepath.Base(filepath.Dir(filepath.Dir(taskDir))) != ".todo" {
		return nil, fmt.Errorf("expected card directory under checkout docs")
	}
	if err = ValidateSwarmScope(docsRoot, filepath.ToSlash(filepath.Join(rel, TaskRequired))); err != nil {
		return nil, err
	}
	info, err := os.Stat(filepath.Join(taskDir, TaskRequired))
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("not a task file")
	}
	if !write {
		return func() {}, nil
	}
	releaseRoot, err := lockCoord(docsRoot)
	if err != nil {
		return nil, err
	}
	releaseCard, err := lockCoord(taskDir)
	if err != nil {
		releaseRoot()
		return nil, err
	}
	return func() { releaseCard(); releaseRoot() }, nil
}

// Ensure the scan and acquisition are serialized at the checkout root.
// Any unreadable path or invalid lease prevents assigning new work.
func checkReservations(docsRoot string, lease SwarmLease) error {
	return filepath.WalkDir(docsRoot, func(file string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() != SwarmFile {
			return nil
		}
		other, err := ReadSwarm(filepath.Dir(file))
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		if other == nil {
			return fmt.Errorf("missing swarm metadata %s", file)
		}
		if other.RunID == lease.RunID || SwarmOverlap(other.Paths, lease.Paths) {
			return fmt.Errorf("conflicting reservation held by %s at %s", other.RunID, file)
		}
		return nil
	})
}

func AcquireSwarm(docsRoot, taskDir string, lease SwarmLease, write bool) (SwarmLease, error) {
	var empty SwarmLease
	if err := lease.validate(); err != nil {
		return empty, err
	}
	if lease.Claim != "" {
		return empty, fmt.Errorf("claim is assigned by OGT")
	}
	lease.Paths = slices.Clone(lease.Paths)
	slices.Sort(lease.Paths)
	unlock, err := swarmLocks(docsRoot, taskDir, write)
	if err != nil {
		return empty, err
	}
	defer unlock()
	status := filepath.Base(filepath.Dir(taskDir))
	if status != "pending" && status != "in-progress" {
		return empty, fmt.Errorf("cannot claim %s card", status)
	}
	entries, err := os.ReadDir(taskDir)
	if err != nil {
		return empty, err
	}
	for _, e := range entries {
		if e.Name() == SwarmFile || strings.HasPrefix(e.Name(), ".claim.") || strings.HasPrefix(e.Name(), ".needs.") {
			return empty, fmt.Errorf("cannot claim card with %s", e.Name())
		}
	}
	req, err := SwarmRequirements(docsRoot, taskDir)
	if err != nil {
		return empty, err
	}
	if len(req) > 0 {
		return empty, fmt.Errorf("unmet dependencies: %v", req)
	}
	assignment, err := ReadAssignment(taskDir)
	if err != nil {
		return empty, err
	}
	if assignment != nil && (assignment.Agent != lease.Agent || !slices.Equal(assignment.Paths, lease.Paths)) {
		return empty, fmt.Errorf("claim differs from scoped assignment")
	}
	for _, p := range lease.Paths {
		if err = ValidateSwarmScope(filepath.Dir(docsRoot), p); err != nil {
			return empty, err
		}
	}
	if err = checkReservations(docsRoot, lease); err != nil {
		return empty, err
	}
	if !write {
		return lease, nil
	}
	lease.Claim = fmt.Sprintf(".claim.%s.%d", lease.Agent, time.Now().UnixMilli())
	data, err := json.MarshalIndent(lease, "", "  ")
	if err != nil {
		return empty, err
	}
	file := filepath.Join(taskDir, SwarmFile)
	if err = writeMarker(file, append(data, '\n')); err != nil {
		return empty, err
	}
	if err = writeMarker(filepath.Join(taskDir, lease.Claim), []byte(lease.Agent+"\n")); err != nil {
		return empty, errors.Join(err, os.Remove(file))
	}
	return lease, nil
}

func writeMarker(name string, data []byte) error {
	f, err := os.OpenFile(name, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err = errors.Join(err, f.Close()); err != nil {
		return errors.Join(err, os.Remove(name))
	}
	return nil
}

func ReleaseSwarm(docsRoot, taskDir, agent, runID string, write bool) (SwarmLease, error) {
	var empty SwarmLease
	unlock, err := swarmLocks(docsRoot, taskDir, write)
	if err != nil {
		return empty, err
	}
	defer unlock()
	s, err := ReadSwarm(taskDir)
	if err != nil {
		return empty, err
	}
	if s == nil || s.Agent != agent || s.RunID != runID {
		return empty, fmt.Errorf("swarm agent and run must match the held claim")
	}
	if write {
		if err = os.Remove(filepath.Join(taskDir, s.Claim)); err != nil {
			return empty, err
		}
		if err = os.Remove(filepath.Join(taskDir, SwarmFile)); err != nil {
			return empty, err
		}
	}
	return *s, nil
}
