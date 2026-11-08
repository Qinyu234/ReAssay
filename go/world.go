package main

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
)

const maxWorldFile = 4 << 20

// World is the committed world: the file table the journal projects, and the
// only thing execution is allowed to read.
//
// A Root makes the world a real directory. The file table is still the truth for
// reads and for replay; Root is where a committed change lands, so the directory
// an operator sees is the world the journal projects. A World with no Root is
// memory-only, which is what tests and the built-in demo use.
//
// Reads never touch the disk. That is what keeps a replay reproducible: it
// compares recorded bytes, not whatever happens to be at that path today.
type World struct {
	Store *Store
	Root  string
	Files map[string]string
	mu    sync.RWMutex
}

func (w *World) setFiles(files map[string]string) {
	w.mu.Lock()
	w.Files = files
	w.mu.Unlock()
}

// commitFrame appends a world-changing frame and repoints the committed world
// at the journal's projection. Every frame goes through here so the in-memory
// table can never drift from the journal that defines it.
func (w *World) commitFrame(j *Journal, frame SnapshotRecord) error {
	if frame.Files == nil {
		// A diff frame replaces a value it has already seen. If that value is not
		// what is there now, the frame was computed against a world that moved,
		// and committing it would silently drop somebody else's change.
		current := j.Projected()
		for _, change := range frame.Forward {
			if have := current[change.Path]; have != change.Before {
				return ConflictError{Path: change.Path, Want: change.Before, Have: have}
			}
		}
	}
	// The directory is written before the frame is appended, and taken back if
	// the append fails: history must never claim a change the disk does not have.
	undo, err := w.writeFrame(frame)
	if err != nil {
		return err
	}
	if err := j.Append(frame); err != nil {
		undo()
		return err
	}
	w.setFiles(j.Projected())
	return nil
}

// ConflictError means the change was computed against a world that has moved:
// the value it expects to replace is not the value that is there. It is reported
// rather than retried here, because who re-drives it depends on whether the
// change can be taken back.
type ConflictError struct {
	Path string
	Want string
	Have string
}

func (e ConflictError) Error() string {
	return fmt.Sprintf("%s: %s changed under the call (expected %s, found %s)",
		CodeConflict, e.Path, ShortID(e.Want), ShortID(e.Have))
}

func (e ConflictError) Kind() string { return CodeConflict }

func (w *World) files() map[string]string {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return copyFiles(w.Files)
}

func OpenWorld(store *Store, dir string) (*World, error) {
	if dir == "" {
		return &World{Store: store, Files: map[string]string{}}, nil
	}
	info, err := os.Stat(dir)
	if err != nil {
		return nil, fmt.Errorf("world dir: %w", err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("world dir %q is not a directory", dir)
	}
	return &World{Store: store, Root: dir, Files: map[string]string{}}, nil
}

// Keys lists the committed world, never the import source.
func (w *World) Keys() ([]string, error) {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return sortedKeys(w.Files), nil
}

// Current returns the committed world. It never reads the disk.
func (w *World) Current() (map[string]string, error) { return w.files(), nil }

// Acquire pins the committed world as explore-mode inputs. It writes nothing
// and produces no frame: an observation is not a commit (I-R5).
func (w *World) Acquire() (InputSet, error) {
	current, err := w.Current()
	if err != nil {
		return InputSet{}, err
	}
	keys := make([]string, 0, len(current))
	for key := range current {
		keys = append(keys, key)
	}
	sort.Strings(keys)

	observations := make([]Observation, 0, len(keys))
	for _, key := range keys {
		observations = append(observations, Observation{Key: key, In: current[key]})
	}
	if len(observations) == 0 {
		return InputSet{}, fmt.Errorf("committed world has no readable text file; explore mode has nothing to acquire")
	}
	return InputSet{Origin: OriginAcquire, Obs: observations}, nil
}

// Read reports what the directory currently holds, as blobs. It is a pure read:
// it changes no state and creates no frame. Callers that want these bytes to
// become the world must commit them as a frame.
func (w *World) Read() (map[string]string, error) {
	if w.Root == "" {
		return nil, fmt.Errorf("%w: no directory is mounted", ErrNoImport)
	}
	return w.snapshotTree()
}

func readTextFile(path string) ([]byte, bool, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, false, err
	}
	if !info.Mode().IsRegular() || info.Size() > maxWorldFile {
		return nil, false, nil
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return nil, false, err
	}
	if strings.IndexByte(string(body), 0) >= 0 {
		return nil, false, nil
	}
	return body, true, nil
}

var demoFiles = map[string]string{
	"a.md": "alpha line one\nalpha line two\n",
	"b.md": "beta\n",
	"c.md": "gamma\n",
}

func SeedDemo(store *Store, journal *Journal, now int64) (SnapshotRecord, error) {
	files := make(map[string]string, len(demoFiles))
	for key, text := range demoFiles {
		blob, err := store.Put([]byte(text))
		if err != nil {
			return SnapshotRecord{}, err
		}
		files[key] = blob
	}

	snapshot := SnapshotRecord{
		V:      FormatVersion,
		Kind:   KindSnapshot,
		ID:     SnapshotID("", files),
		Parent: "",
		At:     now,
		Origin: "seed",
		Files:  files,
	}
	if err := journal.Append(snapshot); err != nil {
		return SnapshotRecord{}, err
	}

	baseline, err := LookupVariant(BaselineVariant)
	if err != nil {
		return SnapshotRecord{}, err
	}
	tool := baseline.Build()

	observations := make([]Observation, 0, len(files))
	for _, key := range sortedKeys(files) {
		in, err := store.Get(files[key])
		if err != nil {
			return SnapshotRecord{}, err
		}
		out, err := tool.Run(in)
		if err != nil {
			return SnapshotRecord{}, err
		}
		outBlob, err := store.Put(out)
		if err != nil {
			return SnapshotRecord{}, err
		}
		observations = append(observations, Observation{Key: key, In: files[key], Out: outBlob})
	}

	run := RunRecord{
		V:           FormatVersion,
		Kind:        KindRun,
		RunID:       "seed-baseline",
		Checkpoint:  snapshot.ID,
		Arm:         ArmBaseline,
		Tool:        tool.Name(),
		Capability:  tool.Capability(),
		Mode:        ModeReplay,
		InputOrigin: OriginPin,
		Samples:     observations,
		At:          now,
	}
	if err := journal.Append(run); err != nil {
		return SnapshotRecord{}, err
	}
	return snapshot, nil
}

// SeedDemoGrants grants the local user every capability this build can run. The
// demo world belongs to the person running it, so nothing shipped is held back;
// a mounted deployment issues no grants at all, which is the restricted case.
func SeedDemoGrants(journal *Journal, checkpointAt, now int64) error {
	all, err := preManifests.All()
	if err != nil {
		return err
	}
	sort.Slice(all, func(i, j int) bool { return all[i].ID < all[j].ID })
	for _, manifest := range all {
		if manifest.Tombstone || manifest.Body.Kind != "atomic" {
			continue
		}
		if _, err := CapabilityFor(manifest.Body.Impl); err != nil {
			// Declared but not runnable: there is nothing to grant.
			continue
		}
		grant := Grant{
			V:          FormatVersion,
			Kind:       KindGrant,
			GrantID:    "g-" + manifest.ID,
			User:       "local",
			Capability: capabilityOfManifest(manifest),
			Version:    manifest.ID,
			Paths:      []string{"**"},
			IssuedBy:   "human:local",
			IssuedAt:   checkpointAt,
			ExpiresAt:  0,
		}
		if err := journal.Append(grant); err != nil {
			return err
		}
	}
	return nil
}
