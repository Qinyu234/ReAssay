package eh

import (
	"sort"
	"strings"
	"testing"
)

// memTreeStore is an in-memory TreeLoader for fixtures.
type memTreeStore struct {
	trees map[Hash][]Entry
}

func newMemTreeStore() *memTreeStore {
	return &memTreeStore{trees: make(map[Hash][]Entry)}
}

// PutTree stores a tree under its canonical hash and returns that hash.
func (m *memTreeStore) PutTree(t Tree) Hash {
	canonical := Tree{Entries: CanonicalEntries(t.Entries)}
	h := canonical.Hash()
	m.trees[h] = append([]Entry(nil), canonical.Entries...)
	return h
}

// LoadTree implements TreeLoader.
func (m *memTreeStore) LoadTree(h Hash) ([]Entry, error) {
	e, ok := m.trees[h]
	if !ok {
		return nil, ErrMissingHistory
	}
	return append([]Entry(nil), e...), nil
}

// memBlobs is an in-memory BlobReader.
type memBlobs struct {
	data map[Hash][]byte
}

func newMemBlobs() *memBlobs { return &memBlobs{data: make(map[Hash][]byte)} }

// Put stores content and returns its digest.
func (m *memBlobs) Put(b []byte) Hash {
	h := HashOf(b)
	m.data[h] = append([]byte(nil), b...)
	return h
}

// ReadBlob implements BlobReader.
func (m *memBlobs) ReadBlob(h Hash) ([]byte, error) {
	b, ok := m.data[h]
	if !ok {
		return nil, ErrMissingHistory
	}
	return append([]byte(nil), b...), nil
}

// buildSnapshot stages a file set into the fixture stores and returns the root
// tree hash.
//
// Directory entries are derived from the file paths themselves: a parent's
// listing is its own direct files plus a child entry for every immediate
// subdirectory. Building it the other way round — only adding a child when the
// child directory happened to contain a file — silently drops empty-but-present
// subtrees, which is the bug this helper is written to avoid.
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
		// Register every intermediate directory as a child of its parent.
		for i := 0; i < len(segs)-1; i++ {
			parent := strings.Join(segs[:i], "/")
			if _, ok := subdirs[parent]; !ok {
				subdirs[parent] = map[string]struct{}{}
			}
			subdirs[parent][segs[i]] = struct{}{}
		}
	}

	// Every directory that exists: those with direct files, plus every
	// intermediate directory that only holds subdirectories.
	allDirs := map[string]struct{}{"": {}}
	for d := range filesByDir {
		allDirs[d] = struct{}{}
	}
	for parent := range subdirs {
		allDirs[parent] = struct{}{}
	}

	// Depth-descending order guarantees a child's hash exists before its parent
	// needs it. Depth is the segment count, so "" (zero segments) always sorts
	// last — a plain strings.Count("/") metric would tie "" with "dir" and leave
	// the root's ordering to map iteration.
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

// dirDepth is the number of path segments in dir; the root is 0.
func dirDepth(dir string) int {
	if dir == "" {
		return 0
	}
	return strings.Count(dir, "/") + 1
}
