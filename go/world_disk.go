package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// The disk side of the world. Reads still come from the journal's projection;
// these are the two places the directory is consulted or written:
//
//	snapshotTree  the directory -> what should be in history
//	writeFrame    a committed frame -> the directory
//
// Both are deliberate and narrow. Nothing else in the runtime opens the root.

// snapshotTree walks the root and returns key -> blob for every text file that
// is addressable as a world key.
//
// Skipped, and for stated reasons: hidden names (the door refuses them, so a
// hidden file could never be read or written anyway), .gitignore matches, files
// over maxWorldFile, and anything that is not regular text. A skipped file is not
// an error: a project has binaries and build output, and refusing to start over
// them would make the runtime unusable.
func (w *World) snapshotTree() (map[string]string, error) {
	if w.Root == "" {
		return nil, fmt.Errorf("%w: no root is set", ErrNoImport)
	}
	files := map[string]string{}
	var rules []ignoreRule
	err := filepath.WalkDir(w.Root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(w.Root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel == "." {
			rules = append(rules, readIgnore(path, "")...)
			return nil
		}
		if strings.HasPrefix(entry.Name(), ".") {
			if entry.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if entry.IsDir() {
			if ignored(rules, rel, true) {
				return fs.SkipDir
			}
			rules = append(rules, readIgnore(path, rel)...)
			return nil
		}
		if ignoredTree(rules, rel) || checkWorldPath(rel) != nil {
			return nil
		}
		return w.importFile(rel, path, files)
	})
	if err != nil {
		return nil, err
	}
	return files, nil
}

// importFile puts one candidate file into the table, or leaves it out when it is
// not something the door could ever address.
func (w *World) importFile(rel, path string, files map[string]string) error {
	body, ok, err := readTextFile(path)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	blob, err := w.Store.Put(body)
	if err != nil {
		return err
	}
	files[rel] = blob
	return nil
}

// writeFrame lands a committed frame on disk and returns how to take it back.
// The undo is only used when the journal refuses the frame: the log is the
// authority, so a change it did not accept must not be left behind on disk.
func (w *World) writeFrame(frame SnapshotRecord) (func(), error) {
	if w.Root == "" || frame.Files != nil {
		// A full frame is a snapshot of what the directory already holds; a
		// memory-only world has nowhere to write.
		return func() {}, nil
	}
	done := make([]Change, 0, len(frame.Forward))
	for _, change := range frame.Forward {
		if err := w.checkUnchanged(change); err != nil {
			for i := len(done) - 1; i >= 0; i-- {
				_ = w.applyChange(done[i].Invert())
			}
			return nil, err
		}
		if err := w.applyChange(change); err != nil {
			for i := len(done) - 1; i >= 0; i-- {
				_ = w.applyChange(done[i].Invert())
			}
			return nil, err
		}
		done = append(done, change)
	}
	return func() {
		for i := len(done) - 1; i >= 0; i-- {
			_ = w.applyChange(done[i].Invert())
		}
	}, nil
}

// checkUnchanged refuses to write over a file whose bytes are not the ones the
// frame says it is replacing. Without it, an edit made in an editor between two
// instructions would be silently overwritten by a runtime that never saw it:
// the runtime would be right about its own history and wrong about the disk.
func (w *World) checkUnchanged(change Change) error {
	path, err := w.diskPath(change.Path)
	if err != nil {
		return err
	}
	body, err := os.ReadFile(path)
	have := ""
	if err == nil {
		sum := sha256.Sum256(body)
		have = hex.EncodeToString(sum[:])
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if have != change.Before {
		return ConflictError{Path: change.Path, Want: change.Before, Have: have}
	}
	return nil
}

// applyChange makes one change true on disk. An empty After removes the name.
func (w *World) applyChange(change Change) error {
	target, err := w.diskPath(change.Path)
	if err != nil {
		return err
	}
	if change.After == "" {
		if err := os.Remove(target); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("remove %s: %w", change.Path, err)
		}
		return nil
	}
	body, err := w.Store.Get(change.After)
	if err != nil {
		return fmt.Errorf("read blob for %s: %w", change.Path, err)
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	// Write beside the target and rename: a crash leaves either the old file or
	// the new one, never half of either. The temporary name is hidden, so a
	// concurrent walk cannot mistake it for world content.
	tmp, err := os.CreateTemp(filepath.Dir(target), ".reassay-tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	if _, err := tmp.Write(body); err != nil {
		tmp.Close()
		os.Remove(name)
		return err
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return err
	}
	if err := os.Rename(name, target); err != nil {
		os.Remove(name)
		return err
	}
	return nil
}

// diskPath turns a world key into a path under the root, refusing anything that
// would climb out of it. checkWorldPath already refuses traversal; this is the
// second check, because the root join is where a mistake would become a file
// written somewhere it was never meant to go.
func (w *World) diskPath(key string) (string, error) {
	if err := checkWorldPath(key); err != nil {
		return "", err
	}
	target := filepath.Join(w.Root, filepath.FromSlash(key))
	rel, err := filepath.Rel(w.Root, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("%q resolves outside the world root", key)
	}
	return target, nil
}

// diffWorlds lists what would have to change for have to become want.
func diffWorlds(have, want map[string]string) []Change {
	keys := make([]string, 0, len(have)+len(want))
	for key := range have {
		keys = append(keys, key)
	}
	for key := range want {
		if _, ok := have[key]; !ok {
			keys = append(keys, key)
		}
	}
	sort.Strings(keys)
	var changes []Change
	for _, key := range keys {
		if have[key] != want[key] {
			changes = append(changes, Change{Path: key, Before: have[key], After: want[key]})
		}
	}
	return changes
}
