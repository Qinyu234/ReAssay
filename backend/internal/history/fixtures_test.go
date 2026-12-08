package history

import (
	"sort"
	"strings"
	"testing"
)

type memTreeStore struct {
	trees map[Hash][]Entry
}

func newMemTreeStore() *memTreeStore {
	return &memTreeStore{trees: make(map[Hash][]Entry)}
}

func (m *memTreeStore) PutTree(t Tree) Hash {
	canonical := Tree{Entries: CanonicalEntries(t.Entries)}
	h := canonical.Hash()
	m.trees[h] = append([]Entry(nil), canonical.Entries...)
	return h
}

func (m *memTreeStore) LoadTree(h Hash) ([]Entry, error) {
	e, ok := m.trees[h]
	if !ok {
		return nil, ErrMissingHistory
	}
	return append([]Entry(nil), e...), nil
}

type memBlobs struct {
	data map[Hash][]byte
}

func newMemBlobs() *memBlobs { return &memBlobs{data: make(map[Hash][]byte)} }

func (m *memBlobs) Put(b []byte) Hash {
	h := HashOf(b)
	m.data[h] = append([]byte(nil), b...)
	return h
}

func (m *memBlobs) ReadBlob(h Hash) ([]byte, error) {
	b, ok := m.data[h]
	if !ok {
		return nil, ErrMissingHistory
	}
	return append([]byte(nil), b...), nil
}

func buildSnapshot(t *testing.T, trees *memTreeStore, blobs *memBlobs, files map[string]string) Hash {
	t.Helper()

	filesByDir := map[string]map[string]string{"": {}}
	subdirs := map[string]map[string]struct{}{}

	for path, content := range files {
		segs := strings.Split(path, "/")
		dir := strings.Join(segs[:len(segs)-1], "/")
		if _, ok := filesByDir[dir]; !ok {
			filesByDir[dir] = map[string]string{}
		}
		filesByDir[dir][segs[len(segs)-1]] = content

		for i := 0; i < len(segs)-1; i++ {
			parent := strings.Join(segs[:i], "/")
			if _, ok := subdirs[parent]; !ok {
				subdirs[parent] = map[string]struct{}{}
			}
			subdirs[parent][segs[i]] = struct{}{}
		}
	}

	allDirs := map[string]struct{}{"": {}}
	for d := range filesByDir {
		allDirs[d] = struct{}{}
	}
	for parent := range subdirs {
		allDirs[parent] = struct{}{}
	}

	dirs := make([]string, 0, len(allDirs))
	for d := range allDirs {
		dirs = append(dirs, d)
	}
	sort.Slice(dirs, func(i, j int) bool {
		di, dj := dirDepth(dirs[i]), dirDepth(dirs[j])
		if di != dj {
			return di > dj
		}
		return dirs[i] < dirs[j]
	})

	hashes := make(map[string]Hash, len(dirs))
	for _, dir := range dirs {
		var entries []Entry
		for name, content := range filesByDir[dir] {
			entries = append(entries, Entry{Name: name, Kind: KindFile, Hash: blobs.Put([]byte(content))})
		}
		for sub := range subdirs[dir] {
			child := sub
			if dir != "" {
				child = dir + "/" + sub
			}
			h, ok := hashes[child]
			if !ok {
				t.Fatalf("buildSnapshot: directory %q not staged before its parent %q", child, dir)
			}
			entries = append(entries, Entry{Name: sub, Kind: KindDir, Hash: h})
		}
		hashes[dir] = trees.PutTree(Tree{Entries: entries})
	}
	return hashes[""]
}

func dirDepth(dir string) int {
	if dir == "" {
		return 0
	}
	return strings.Count(dir, "/") + 1
}
