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
	maxWorldFile = 256 * 1024

	maxWorldKeys = 8
)

type World struct {
	Store *Store
	Dir   string
	Files map[string]string
	mu    sync.RWMutex
}

func (w *World) setFiles(files map[string]string) {
	w.mu.Lock()
	w.Files = files
	w.mu.Unlock()
}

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
	return &World{Store: store, Dir: dir}, nil
}

func (w *World) Keys() ([]string, error) {
	if w.Dir == "" {
		w.mu.RLock()
		defer w.mu.RUnlock()
		return sortedKeys(w.Files), nil
	}

	entries, err := os.ReadDir(w.Dir)
	if err != nil {
		return nil, err
	}
	keys := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || entry.Type()&os.ModeSymlink != 0 || !worldKeyAllowed(entry.Name()) {
			continue
		}
		keys = append(keys, normalizePath(entry.Name()))
	}
	sort.Strings(keys)
	if len(keys) > maxWorldKeys {
		keys = keys[:maxWorldKeys]
	}
	return keys, nil
}

func (w *World) Current() (map[string]string, error) {
	keys, err := w.Keys()
	if err != nil {
		return nil, err
	}

	files := w.files()
	current := make(map[string]string, len(keys))
	for _, key := range keys {
		if w.Dir == "" {
			if blob, ok := files[key]; ok {
				current[key] = blob
			}
			continue
		}
		body, ok, err := readTextFile(filepath.Join(w.Dir, filepath.FromSlash(key)))
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		blob, err := w.Store.Put(body)
		if err != nil {
			return nil, err
		}
		current[key] = blob
	}
	return current, nil
}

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
		return InputSet{}, fmt.Errorf("world has no readable text file; explore mode has nothing to acquire")
	}
	return InputSet{Origin: OriginAcquire, Obs: observations}, nil
}

func worldKeyAllowed(name string) bool {
	if name == "" || strings.HasPrefix(name, ".") {
		return false
	}
	return !strings.ContainsAny(name, "/\\\x00") && !strings.Contains(name, "..")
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

func SeedDemoGrants(journal *Journal, checkpointAt, now int64) error {
	for _, name := range VariantNames() {
		variant, err := LookupVariant(name)
		if err != nil {
			return err
		}
		grant := Grant{
			V:          FormatVersion,
			Kind:       KindGrant,
			GrantID:    "g-" + name,
			Capability: variant.Capability,
			Version:    variant.Name,
			Paths:      []string{"**"},
			IssuedBy:   "human:local",
			IssuedAt:   checkpointAt - 1,
			ExpiresAt:  0,
		}
		if err := journal.Append(grant); err != nil {
			return err
		}
	}
	return nil
}
