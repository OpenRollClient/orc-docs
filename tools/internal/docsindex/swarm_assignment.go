package docsindex

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// A scoped assignment is a regular .should marker. Legacy hints have no scope.
type SwarmAssignment struct {
	Agent string   `json:"agent"`
	Verb  string   `json:"verb"`
	Paths []string `json:"paths"`
}

const assignmentPrefix = "ogt-swarm-v1\n"

func ReadAssignment(dir string) (*SwarmAssignment, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var found *SwarmAssignment
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), ".should.") {
			continue
		}
		if !e.Type().IsRegular() {
			return nil, fmt.Errorf("invalid assignment marker %s", e.Name())
		}
		data, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return nil, err
		}
		body, ok := strings.CutPrefix(string(data), assignmentPrefix)
		if !ok {
			continue
		}
		var a SwarmAssignment
		if err = json.Unmarshal([]byte(body), &a); err != nil {
			return nil, err
		}
		if found != nil || !validSlug(a.Agent) || !contains(ShouldVerbs, a.Verb) || e.Name() != ".should."+a.Agent+"."+a.Verb {
			return nil, fmt.Errorf("ambiguous or malformed scoped assignment in %s", dir)
		}
		if err = ValidateSwarmPaths(a.Paths); err != nil {
			return nil, err
		}
		slices.Sort(a.Paths)
		found = &a
	}
	return found, nil
}

func AssignSwarm(docs, dir string, a SwarmAssignment, write bool) error {
	if !validSlug(a.Agent) || !contains(ShouldVerbs, a.Verb) {
		return fmt.Errorf("expected a canonical agent and verb in %v", ShouldVerbs)
	}
	if err := ValidateSwarmPaths(a.Paths); err != nil {
		return err
	}
	unlock, err := swarmLocks(docs, dir, write)
	if err != nil {
		return err
	}
	defer unlock()
	status := filepath.Base(filepath.Dir(dir))
	if status != "pending" && status != "in-progress" {
		return fmt.Errorf("cannot assign %s", status)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, e := range entries {
		n := e.Name()
		if n == SwarmFile || strings.HasPrefix(n, ".claim.") || strings.HasPrefix(n, ".should.") || strings.HasPrefix(n, ".needs.") {
			return fmt.Errorf("cannot replace %s", n)
		}
	}
	for _, path := range a.Paths {
		if err = ValidateSwarmScope(filepath.Dir(docs), path); err != nil {
			return err
		}
	}
	if !write {
		return nil
	}
	a.Paths = slices.Sorted(slices.Values(a.Paths))
	data, err := json.Marshal(a)
	if err != nil {
		return err
	}
	return writeMarker(filepath.Join(dir, ".should."+a.Agent+"."+a.Verb), append([]byte(assignmentPrefix), data...))
}
