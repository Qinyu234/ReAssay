package eh

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
)

// Tree-entry and reconstruction constants.
const (
	// MaxReconstructFileBytes caps a single reconstructed file, per
	// api_contract.md §1.2 ("eh.reconstruct(file) caps at 2 MiB").
	MaxReconstructFileBytes = 2 << 20
	// KindFile and KindDir are the only entry kinds a snapshot tree may carry.
	KindFile = "file"
	KindDir  = "dir"
	// maxTreeDepth bounds recursion so a cyclic or absurdly deep tree fails
	// loudly instead of exhausting the stack.
	maxTreeDepth = 128
)

// Entry is one snapshot tree entry: a single path segment pointing at a blob
// (KindFile) or a subtree (KindDir).
//
// It is defined here rather than imported from cas so eh stays free of the
// storage package's concerns; the gateway maps one to the other at its boundary.
// The field set matches cas.Entry because both project file_trees.entries_json.
type Entry struct {
	Name string
	Kind string
	Exec bool
	Hash Hash
}

// Tree is an ordered directory listing. Entries are canonically sorted by
// SortKey.
type Tree struct {
	Entries []Entry
}

// SortKey returns the Git tree-entry comparison key: directories compare as if
// their name had a trailing slash (schema_and_contracts.md §1.2).
func (e Entry) SortKey() string {
	if e.Kind == KindDir {
		return e.Name + "/"
	}
	return e.Name
}

// CanonicalEntries returns entries sorted by SortKey.
func CanonicalEntries(entries []Entry) []Entry {
	out := append([]Entry(nil), entries...)
	sortSlice(out, func(a, b Entry) bool { return a.SortKey() < b.SortKey() })
	return out
}

// Tree hash encoding constants, mirroring cas: "<mode> <name>\x00<digest>" per
// entry, wrapped in the Git object header "tree <len>\x00".
const (
	modeTree     = "40000"
	modeFile     = "100644"
	modeExecFile = "100755"
	digestLen    = 32
)

// Mode returns the canonical Git mode string for the entry.
func (e Entry) Mode() string {
	switch {
	case e.Kind == KindDir:
		return modeTree
	case e.Exec:
		return modeExecFile
	}
	return modeFile
}

// Bytes serializes the tree in Git's canonical form.
//
// It is duplicated from cas rather than shared because eh must stay independent
// of the storage package (style.md §3's one-way dependency rule): eh is below
// the gateway and above nothing. The fuzz target in cas pins the encoding, and
// the diff/reconstruct tests here pin that this copy agrees with the same rule.
func (t Tree) Bytes() []byte {
	var buf []byte
	for _, e := range t.Entries {
		buf = append(buf, e.Mode()...)
		buf = append(buf, ' ')
		buf = append(buf, e.Name...)
		buf = append(buf, 0)
		buf = append(buf, e.Hash[:]...)
	}
	return buf
}

// Hash returns the tree's object id: SHA-256 over "tree <len>\x00" + Bytes().
func (t Tree) Hash() Hash {
	body := t.Bytes()
	header := "tree " + itoa(len(body)) + "\x00"
	return HashOf(append([]byte(header), body...))
}

// itoa renders a non-negative int without importing strconv into hot paths.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

// Hash is the snapshot-layer object id, structurally identical to cas.Hash.
type Hash = [32]byte

// HashOf is the digest constructor, aliased so fixtures read naturally.
func HashOf(b []byte) Hash { return sha256.Sum256(b) }

// TreeLoader loads a directory listing by tree hash.
//
// It is the only way eh reaches snapshot bytes, which is what keeps this package
// pure: the gateway supplies an implementation backed by file_trees and a test
// supplies a map.
type TreeLoader interface {
	LoadTree(h Hash) ([]Entry, error)
}

// BlobReader loads file content by blob hash.
type BlobReader interface {
	ReadBlob(h Hash) ([]byte, error)
}

// Snapshot is one point in history: a root tree plus its provenance.
type Snapshot struct {
	SnapID     string
	ParentSnap string
	RootTree   Hash
	HlcWallMs  int64
	HlcCounter uint32
}

// Errors for the reconstruction and history layers.
var (
	// ErrMissingHistory reports a snapshot, tree or blob the stores do not
	// have. docs/execution_history.md §2 requires eh to fail closed with this
	// error rather than reconstruct a partial view.
	ErrMissingHistory = errors.New("eh: missing history")
	// ErrNotADirectory reports a path walk that tried to descend into a file.
	ErrNotADirectory = errors.New("eh: path component is not a directory")
	// ErrPathNotFound reports a path absent from a snapshot.
	ErrPathNotFound = errors.New("eh: path not found in snapshot")
	// ErrFileTooLarge reports a file over MaxReconstructFileBytes.
	ErrFileTooLarge = errors.New("eh: file exceeds the reconstruct size cap")
	// ErrAmbiguousHlc reports an HLC matching more than one commit.
	ErrAmbiguousHlc = errors.New("eh: ambiguous hlc")
	// ErrCrossesIrreversible reports a rollback crossing an irreversible
	// boundary. api_contract.md §1.2 pins it as a confirmation-required signal,
	// not a refusal.
	ErrCrossesIrreversible = errors.New("eh: rollback crosses an irreversible commit")
	// ErrStaleBranch reports a branch head that moved under the caller.
	ErrStaleBranch = errors.New("eh: stale branch head")
)

// FlattenTree walks a tree and returns every file path -> blob hash.
//
// Paths are slash-joined and relative to the snapshot root, matching the
// entries_json shape and the UI's mount-relative view. An empty tree yields an
// empty map, never nil, so callers can range over it unconditionally.
func FlattenTree(loader TreeLoader, root Hash) (map[string]Hash, error) {
	out := make(map[string]Hash)
	if err := walkTree(loader, root, "", out, 0); err != nil {
		return nil, err
	}
	return out, nil
}

// walkTree accumulates files under prefix.
func walkTree(loader TreeLoader, root Hash, prefix string, out map[string]Hash, depth int) error {
	if depth > maxTreeDepth {
		return fmt.Errorf("%w: tree nesting deeper than %d", ErrMissingHistory, maxTreeDepth)
	}
	entries, err := loader.LoadTree(root)
	if err != nil {
		return fmt.Errorf("%w: tree %x: %v", ErrMissingHistory, root, err)
	}
	for _, e := range entries {
		path := e.Name
		if prefix != "" {
			path = prefix + "/" + e.Name
		}
		switch e.Kind {
		case KindDir:
			if err := walkTree(loader, e.Hash, path, out, depth+1); err != nil {
				return err
			}
		case KindFile:
			out[path] = e.Hash
		default:
			// An unknown kind is an internal invariant breach: cas rejects any
			// other kind at its parse boundary before eh ever sees it.
			panic("eh: unknown entry kind " + e.Kind)
		}
	}
	return nil
}

// ReconstructTree returns the directory listing at path ("" for the root).
func ReconstructTree(loader TreeLoader, root Hash, path string) ([]Entry, error) {
	if path == "" {
		return loader.LoadTree(root)
	}
	segments := strings.Split(path, "/")
	cur := root
	for i, seg := range segments {
		entries, err := loader.LoadTree(cur)
		if err != nil {
			return nil, fmt.Errorf("%w: tree %x: %v", ErrMissingHistory, cur, err)
		}
		found, ok := findEntry(entries, seg)
		if !ok {
			return nil, fmt.Errorf("%w: %s", ErrPathNotFound, strings.Join(segments[:i+1], "/"))
		}
		if found.Kind != KindDir {
			return nil, fmt.Errorf("%w: %s", ErrNotADirectory, strings.Join(segments[:i+1], "/"))
		}
		cur = found.Hash
	}
	return loader.LoadTree(cur)
}

// ReconstructFile returns a file's bytes at path.
//
// The 2 MiB cap yields a prefix plus truncated=true rather than an error:
// eh.reconstruct is a UI read, and a previewable prefix is more useful than a
// failure (api_contract.md §1.2 returns content_base64 with a truncated flag).
func ReconstructFile(blobs BlobReader, loader TreeLoader, root Hash, path string) (content []byte, truncated bool, err error) {
	h, err := ResolvePath(loader, root, path)
	if err != nil {
		return nil, false, err
	}
	raw, err := blobs.ReadBlob(h)
	if err != nil {
		return nil, false, fmt.Errorf("%w: blob %x: %v", ErrMissingHistory, h, err)
	}
	if len(raw) > MaxReconstructFileBytes {
		return raw[:MaxReconstructFileBytes], true, nil
	}
	return raw, false, nil
}

// ResolvePath resolves a file path to its blob hash.
func ResolvePath(loader TreeLoader, root Hash, path string) (Hash, error) {
	if path == "" {
		return Hash{}, fmt.Errorf("%w: empty path", ErrPathNotFound)
	}
	segments := strings.Split(path, "/")
	cur := root
	for i, seg := range segments {
		entries, err := loader.LoadTree(cur)
		if err != nil {
			return Hash{}, fmt.Errorf("%w: tree %x: %v", ErrMissingHistory, cur, err)
		}
		found, ok := findEntry(entries, seg)
		if !ok {
			return Hash{}, fmt.Errorf("%w: %s", ErrPathNotFound, strings.Join(segments[:i+1], "/"))
		}
		last := i == len(segments)-1
		switch {
		case last && found.Kind == KindFile:
			return found.Hash, nil
		case last:
			// The final segment exists but is a directory: a file read was
			// requested. Report that, rather than falling through to "not
			// found", which would misdescribe an existing path.
			return Hash{}, fmt.Errorf("%w: %s is a directory", ErrNotADirectory, path)
		case found.Kind != KindDir:
			return Hash{}, fmt.Errorf("%w: %s", ErrNotADirectory, strings.Join(segments[:i+1], "/"))
		}
		cur = found.Hash
	}
	return Hash{}, fmt.Errorf("%w: %s", ErrPathNotFound, path)
}

// findEntry looks up a single path segment.
func findEntry(entries []Entry, name string) (Entry, bool) {
	for _, e := range entries {
		if e.Name == name {
			return e, true
		}
	}
	return Entry{}, false
}

// SnapRef is api_contract.md §1.2's SnapRef: an id or a point in time.
type SnapRef struct {
	SnapID string `json:"snap_id,omitempty"`
	Hlc    Hlc    `json:"hlc,omitempty"`
}

// ResolveSnapRef resolves a SnapRef to a snapshot id.
//
// An HLC reference resolves against the linear history: an HLC naming no commit
// is ErrMissingHistory, and one naming several different commits is
// ErrAmbiguousHlc. tx_log's UNIQUE(hlc_wall_ms, hlc_counter) makes the ambiguous
// case impossible in a well-formed store, which is exactly why it must be
// reported rather than silently resolved to the first match.
func ResolveSnapRef(ref SnapRef, rows []TxLogRow) (string, error) {
	if ref.SnapID != "" {
		return ref.SnapID, nil
	}
	if ref.Hlc.IsZero() {
		return "", fmt.Errorf("%w: empty snapshot reference", ErrMissingHistory)
	}
	var found string
	for _, r := range rows {
		h := Hlc{WallMs: r.HlcWallMs, Counter: r.HlcCounter}
		if h.Compare(ref.Hlc) != 0 {
			continue
		}
		if found != "" && r.NewSnapID != found {
			return "", fmt.Errorf("%w: %d.%d names both %s and %s",
				ErrAmbiguousHlc, ref.Hlc.WallMs, ref.Hlc.Counter, found, r.NewSnapID)
		}
		found = r.NewSnapID
	}
	if found == "" {
		return "", fmt.Errorf("%w: no commit at %d.%d", ErrMissingHistory, ref.Hlc.WallMs, ref.Hlc.Counter)
	}
	return found, nil
}
