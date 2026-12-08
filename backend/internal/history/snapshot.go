package history

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"strings"
)

const (
	MaxReconstructFileBytes = 2 << 20

	KindFile = "file"
	KindDir  = "dir"

	maxTreeDepth = 128
)

type Entry struct {
	Name string
	Kind string
	Exec bool
	Hash Hash
}

type Tree struct {
	Entries []Entry
}

func (e Entry) SortKey() string {
	if e.Kind == KindDir {
		return e.Name + "/"
	}
	return e.Name
}

func CanonicalEntries(entries []Entry) []Entry {
	out := append([]Entry(nil), entries...)
	sortSlice(out, func(a, b Entry) bool { return a.SortKey() < b.SortKey() })
	return out
}

const (
	modeTree     = "40000"
	modeFile     = "100644"
	modeExecFile = "100755"
	digestLen    = 32
)

func (e Entry) Mode() string {
	switch {
	case e.Kind == KindDir:
		return modeTree
	case e.Exec:
		return modeExecFile
	}
	return modeFile
}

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

func (t Tree) Hash() Hash {
	body := t.Bytes()
	header := "tree " + itoa(len(body)) + "\x00"
	return HashOf(append([]byte(header), body...))
}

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

type Hash = [32]byte

func HashOf(b []byte) Hash { return sha256.Sum256(b) }

type TreeLoader interface {
	LoadTree(h Hash) ([]Entry, error)
}

type BlobReader interface {
	ReadBlob(h Hash) ([]byte, error)
}

type Snapshot struct {
	SnapID     string
	ParentSnap string
	RootTree   Hash
	HlcWallMs  int64
	HlcCounter uint32
}

var (
	ErrMissingHistory = errors.New("history: missing history")

	ErrNotADirectory = errors.New("history: path component is not a directory")

	ErrPathNotFound = errors.New("history: path not found in snapshot")

	ErrFileTooLarge = errors.New("history: file exceeds the reconstruct size cap")

	ErrAmbiguousHlc = errors.New("history: ambiguous hlc")

	ErrCrossesIrreversible = errors.New("history: rollback crosses an irreversible commit")

	ErrStaleBranch = errors.New("history: stale branch head")
)

func FlattenTree(loader TreeLoader, root Hash) (map[string]Hash, error) {
	out := make(map[string]Hash)
	if err := walkTree(loader, root, "", out, 0); err != nil {
		return nil, err
	}
	return out, nil
}

func walkTree(loader TreeLoader, root Hash, prefix string, out map[string]Hash, depth int) error {
	if depth > maxTreeDepth {
		return fmt.Errorf("%w: tree nesting deeper than %d", ErrMissingHistory, maxTreeDepth)
	}
	entries, err := loader.LoadTree(root)
	if err != nil {
		return fmt.Errorf("%w: tree %x: %w", ErrMissingHistory, root, err)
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

			panic("history: unknown entry kind " + e.Kind)
		}
	}
	return nil
}

func ReconstructTree(loader TreeLoader, root Hash, path string) ([]Entry, error) {
	if path == "" {
		return loader.LoadTree(root)
	}
	segments := strings.Split(path, "/")
	cur := root
	for i, seg := range segments {
		entries, err := loader.LoadTree(cur)
		if err != nil {
			return nil, fmt.Errorf("%w: tree %x: %w", ErrMissingHistory, cur, err)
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

func ReconstructFile(blobs BlobReader, loader TreeLoader, root Hash, path string) (content []byte, truncated bool, err error) {
	h, err := ResolvePath(loader, root, path)
	if err != nil {
		return nil, false, err
	}
	raw, err := blobs.ReadBlob(h)
	if err != nil {
		return nil, false, fmt.Errorf("%w: blob %x: %w", ErrMissingHistory, h, err)
	}
	if len(raw) > MaxReconstructFileBytes {
		return raw[:MaxReconstructFileBytes], true, nil
	}
	return raw, false, nil
}

func ResolvePath(loader TreeLoader, root Hash, path string) (Hash, error) {
	if path == "" {
		return Hash{}, fmt.Errorf("%w: empty path", ErrPathNotFound)
	}
	segments := strings.Split(path, "/")
	cur := root
	for i, seg := range segments {
		entries, err := loader.LoadTree(cur)
		if err != nil {
			return Hash{}, fmt.Errorf("%w: tree %x: %w", ErrMissingHistory, cur, err)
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

			return Hash{}, fmt.Errorf("%w: %s is a directory", ErrNotADirectory, path)
		case found.Kind != KindDir:
			return Hash{}, fmt.Errorf("%w: %s", ErrNotADirectory, strings.Join(segments[:i+1], "/"))
		}
		cur = found.Hash
	}
	return Hash{}, fmt.Errorf("%w: %s", ErrPathNotFound, path)
}

func findEntry(entries []Entry, name string) (Entry, bool) {
	for _, e := range entries {
		if e.Name == name {
			return e, true
		}
	}
	return Entry{}, false
}

type SnapRef struct {
	SnapID string `json:"snap_id,omitempty"`
	Hlc    Hlc    `json:"hlc,omitempty"`
}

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
