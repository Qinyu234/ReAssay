package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

const (
	maxWorldFile = 1 << 20

	maxWorldKeys = 8
)

// World is the committed world: the file table the journal projects, and the
// only thing execution is allowed to read.
//
// A -world directory is a read-only import source, never the world itself
// (I-R5). Its contents enter history only through ImportSource, and only when
// a caller asks for them; nothing here polls the disk. External edits are
// therefore invisible by construction: whoever changed a file outside the
// journal cannot make their change look like something the journal recorded.
type World struct {
	Store *Store
	Imp   *ImportSource
	Files map[string]string
	mu    sync.RWMutex
}

// ImportSource is a read-only view of a directory mounted with -world.
type ImportSource struct {
	Dir   string
	Store *Store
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
	if err := j.Append(frame); err != nil {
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
	return &World{Store: store, Files: map[string]string{}, Imp: &ImportSource{Dir: dir, Store: store}}, nil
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

// Read reports what the import source currently holds, as blobs. It is a pure
// read: it changes no state and creates no frame. Callers that want these
// bytes to become the world must commit them as a frame.
func (w *World) Read() (map[string]string, error) {
	if w.Imp == nil {
		return nil, fmt.Errorf("%w: no -world directory is mounted", ErrNoImport)
	}
	return w.Imp.snapshot()
}

func (s *ImportSource) snapshot() (map[string]string, error) {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || !worldKeyAllowed(entry.Name()) {
			continue
		}
		names = append(names, normalizePath(entry.Name()))
	}
	sort.Strings(names)
	if len(names) > maxWorldKeys {
		names = names[:maxWorldKeys]
	}

	files := make(map[string]string, len(names))
	for _, key := range names {
		body, ok, err := readTextFile(filepath.Join(s.Dir, filepath.FromSlash(key)))
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		blob, err := s.Store.Put(body)
		if err != nil {
			return nil, err
		}
		files[key] = blob
	}
	return files, nil
}

// worldKeyAllowed is the import rule: one file name from the mount, so it is flat
// as well as safe. The traversal rule itself lives in checkWorldPath, shared with
// the text door so the two cannot drift apart.
func worldKeyAllowed(name string) bool {
	if name == "." || strings.Contains(name, "/") || strings.Contains(name, "..") {
		return false
	}
	return checkWorldPath(name) == nil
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
