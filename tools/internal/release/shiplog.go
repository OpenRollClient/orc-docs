// Package release implements ship ledger, version bumps, and changelog skeleton.
package release

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ShipLogRel is the append-only ledger under the monorepo root.
const ShipLogRel = "docs/project/release/ship-log.jsonl"

// CurrentJSONRel is the last cut pointer.
const CurrentJSONRel = "docs/project/release/current.json"

// VERSIONRel is the stamped product version file.
const VERSIONRel = "VERSION"

// ShipEvent is one ledger line. A task ship leaves Kind empty. A promoted
// build uses Kind "build" and does not carry a task path.
type ShipEvent struct {
	Kind            string `json:"kind,omitempty"` // "" ship, "build" promoted build
	At              string `json:"at"`
	Task            string `json:"task,omitempty"` // repo-relative path to task dir
	Slug            string `json:"slug,omitempty"`
	Epic            string `json:"epic,omitempty"`
	EpicFeature     string `json:"epicFeature,omitempty"`
	Area            string `json:"area,omitempty"`
	Depth           int    `json:"depth,omitempty"`
	Bump            string `json:"bump,omitempty"` // major|minor|patch|none
	Title           string `json:"title,omitempty"`
	Commit          string `json:"commit,omitempty"`
	Actor           string `json:"actor,omitempty"`
	ReleaseID       string `json:"releaseId,omitempty"` // empty until cut
	Environment     string `json:"environment,omitempty"`
	Target          string `json:"target,omitempty"`
	BuildID         string `json:"buildId,omitempty"`
	ReleaseVersion  string `json:"releaseVersion,omitempty"`
	GitSha          string `json:"gitSha,omitempty"`
	PreviousBuildID string `json:"previousBuildId,omitempty"`
}

// Current is the last cut metadata.
type Current struct {
	Version   string `json:"version"`   // full X.Y.Z+YYYYMMDD[rev]
	Semver    string `json:"semver"`    // X.Y.Z
	Build     string `json:"build"`     // YYYYMMDD
	Rev       string `json:"rev"`       // "" or "b"
	CDNPrefix string `json:"cdnPrefix"` // vX.Y.Z-YYYYMMDD[rev]
	GitTag    string `json:"gitTag"`
	ShippedAt string `json:"shippedAt"`
}

// ShipLogPath returns absolute path to ship-log.jsonl.
func ShipLogPath(orcRoot string) string {
	return filepath.Join(orcRoot, filepath.FromSlash(ShipLogRel))
}

// EnsureReleaseDir creates docs/project/release if needed.
func EnsureReleaseDir(orcRoot string) error {
	return os.MkdirAll(filepath.Join(orcRoot, "docs", "project", "release"), 0o755)
}

// AppendShip appends one event (creates file if needed).
func AppendShip(orcRoot string, ev ShipEvent) error {
	if err := EnsureReleaseDir(orcRoot); err != nil {
		return err
	}
	if ev.At == "" {
		ev.At = time.Now().UTC().Format(time.RFC3339)
	}
	b, err := json.Marshal(ev)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(ShipLogPath(orcRoot), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(append(b, '\n'))
	return err
}

// ReadShips loads all events from the ledger.
func ReadShips(orcRoot string) ([]ShipEvent, error) {
	p := ShipLogPath(orcRoot)
	f, err := os.Open(p)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}
	defer f.Close()
	var out []ShipEvent
	sc := bufio.NewScanner(f)
	// ship lines can be long
	buf := make([]byte, 0, 64*1024)
	sc.Buffer(buf, 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		var ev ShipEvent
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			return out, fmt.Errorf("ship-log parse: %w", err)
		}
		out = append(out, ev)
	}
	return out, sc.Err()
}

// UnreleasedShips returns events with empty releaseId.
func UnreleasedShips(orcRoot string) ([]ShipEvent, error) {
	all, err := ReadShips(orcRoot)
	if err != nil {
		return nil, err
	}
	var out []ShipEvent
	for _, e := range all {
		if !e.isShip() || e.ReleaseID != "" {
			continue
		}
		out = append(out, e)
	}
	return out, nil
}

func (e ShipEvent) isShip() bool {
	return e.Kind != "build" && e.Task != ""
}

// MarkReleased rewrites the log setting releaseId on matching unreleased tasks.
func MarkReleased(orcRoot, releaseID string, taskRels []string) error {
	all, err := ReadShips(orcRoot)
	if err != nil {
		return err
	}
	want := map[string]bool{}
	for _, t := range taskRels {
		want[filepath.ToSlash(t)] = true
	}
	for i := range all {
		if !all[i].isShip() || all[i].ReleaseID != "" {
			continue
		}
		if len(want) == 0 || want[filepath.ToSlash(all[i].Task)] {
			all[i].ReleaseID = releaseID
		}
	}
	return writeAllShips(orcRoot, all)
}

func writeAllShips(orcRoot string, events []ShipEvent) error {
	if err := EnsureReleaseDir(orcRoot); err != nil {
		return err
	}
	var b strings.Builder
	for _, ev := range events {
		line, err := json.Marshal(ev)
		if err != nil {
			return err
		}
		b.Write(line)
		b.WriteByte('\n')
	}
	return os.WriteFile(ShipLogPath(orcRoot), []byte(b.String()), 0o644)
}

// ReadCurrent loads current.json if present.
func ReadCurrent(orcRoot string) (Current, error) {
	p := filepath.Join(orcRoot, filepath.FromSlash(CurrentJSONRel))
	b, err := os.ReadFile(p)
	if err != nil {
		if os.IsNotExist(err) {
			return Current{Semver: "0.0.0"}, nil
		}
		return Current{}, err
	}
	var c Current
	if err := json.Unmarshal(b, &c); err != nil {
		return Current{}, err
	}
	if c.Semver == "" {
		c.Semver = "0.0.0"
	}
	return c, nil
}

// WriteCurrent writes current.json and VERSION.
func WriteCurrent(orcRoot string, c Current) error {
	if err := EnsureReleaseDir(orcRoot); err != nil {
		return err
	}
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	if err := os.WriteFile(filepath.Join(orcRoot, filepath.FromSlash(CurrentJSONRel)), b, 0o644); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(orcRoot, VERSIONRel), []byte(c.Version+"\n"), 0o644)
}

// ProductVersion reads the VERSION file a cut wrote. Empty when no cut has
// landed. ogt builds seal uses this when --release-version is omitted, so
// build.json releaseVersion matches the train stamp.
func ProductVersion(orcRoot string) string {
	b, err := os.ReadFile(filepath.Join(orcRoot, VERSIONRel))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// TaskAlreadyLogged reports whether any ledger line exists for this task path
// (released or not). Sync must not re-append the same task after a cut.
func TaskAlreadyLogged(orcRoot, taskRel string) (bool, error) {
	all, err := ReadShips(orcRoot)
	if err != nil {
		return false, err
	}
	taskRel = filepath.ToSlash(taskRel)
	for _, e := range all {
		if !e.isShip() {
			continue
		}
		if filepath.ToSlash(e.Task) == taskRel {
			return true, nil
		}
	}
	return false, nil
}
