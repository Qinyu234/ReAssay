package cas

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// tempBlobPattern names the staging file. The leading dot keeps it out of the
// fanout scan, and the prefix identifies it as ours if one is ever orphaned.
const tempBlobPattern = ".incoming-*"

// fanoutLen is the hex length of each fanout directory level. Two levels of two
// hex characters bound any directory at 256 entries per level and keep the
// full tree navigable on Windows.
const fanoutLen = 2

// CAS-layer sentinel errors.
var (
	// ErrBlobNotFound reports a blob the CAS has never stored. It also wraps
	// os.ErrNotExist so callers can use either vocabulary.
	ErrBlobNotFound = errors.New("cas: blob not found")
	// ErrCorruptBlob reports stored bytes whose digest does not match the key
	// they were stored under.
	ErrCorruptBlob = errors.New("cas: blob content does not match its hash")
	// ErrInvalidHash reports a hash that cannot name an object (the zero
	// digest).
	ErrInvalidHash = errors.New("cas: invalid object hash")
)

// BlobStore is a write-once content-addressed store on the local filesystem.
//
// Layout (pinned by schema_and_contracts.md §1.2):
//
//	<root>/ab/cd/abcdef...   <- full lowercase hex file name
//
// The two-level fanout keeps any single directory under ~65k entries for a
// multi-million-blob repository, which matters on Windows where large
// directories degrade badly.
//
// # Write discipline
//
// Writes are temp-file + fsync + atomic rename, and the parent directory is
// fsynced too. A crash therefore leaves either no file or a complete file; it
// can never leave a partially written blob under a valid name. This is what
// concurrency.md §3 phase 2 depends on: the CAS write must be durable *before*
// the SQLite commit, because the commit is what makes the snapshot reachable.
//
// Blobs are write-once and content-addressed, so Put on an existing hash is a
// no-op (no rewrite, no mtime churn) — repeated commits of identical file
// content must not touch the disk at all.
type BlobStore struct {
	root string
}

// OpenBlobStore opens (creating if needed) a CAS rooted at dir.
func OpenBlobStore(dir string) (*BlobStore, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("cas: empty blob store directory")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("cas: resolve blob store directory: %w", err)
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, fmt.Errorf("cas: create blob store directory: %w", err)
	}
	return &BlobStore{root: abs}, nil
}

// Root returns the absolute directory the store lives in.
func (b *BlobStore) Root() string { return b.root }

// Path returns the on-disk path for h. The function is total over Hash, so the
// result can never escape the root.
func (b *BlobStore) Path(h Hash) string {
	hex := h.String()
	return filepath.Join(b.root, hex[:fanoutLen], hex[fanoutLen:2*fanoutLen], hex)
}

// Put stores data and returns its hash.
func (b *BlobStore) Put(data []byte) (Hash, error) {
	h, _, err := b.PutReader(bytes.NewReader(data))
	return h, err
}

// PutReader streams r into the CAS and returns the hash and byte count.
//
// The reader is consumed exactly once; the digest is computed while
// streaming, so a 2 MiB file (the eh.reconstruct cap) needs no extra copy.
//
// The staging file lives in the store root and is renamed into its fanout
// directory once the digest is known. Rename within one filesystem is atomic,
// so a crash leaves either a published blob or a stray ".incoming-*" file —
// never a short blob under a valid name.
func (b *BlobStore) PutReader(r io.Reader) (Hash, int64, error) {
	tmp, err := os.CreateTemp(b.root, tempBlobPattern)
	if err != nil {
		return ZeroHash, 0, fmt.Errorf("cas: create temp blob: %w", err)
	}
	tmpName := tmp.Name()

	// Any early return must not leave the temp file behind.
	cleanup := func() {
		tmp.Close()
		os.Remove(tmpName)
	}

	hasher := newHasher()
	n, err := io.Copy(io.MultiWriter(tmp, hasher), r)
	if err != nil {
		cleanup()
		return ZeroHash, 0, fmt.Errorf("cas: write temp blob: %w", err)
	}
	// fsync before rename: the rename is the commit point, and a rename that
	// outruns its data is exactly the crash window this store must not have.
	if err := tmp.Sync(); err != nil {
		cleanup()
		return ZeroHash, 0, fmt.Errorf("cas: sync temp blob: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpName)
		return ZeroHash, 0, fmt.Errorf("cas: close temp blob: %w", err)
	}

	var h Hash
	copy(h[:], hasher.Sum(nil))
	final := b.Path(h)

	if st, err := os.Stat(final); err == nil && st.Size() == n {
		// Already stored: drop the temp file and leave the original alone.
		os.Remove(tmpName)
		return h, n, nil
	}

	if err := os.MkdirAll(filepath.Dir(final), 0o755); err != nil {
		os.Remove(tmpName)
		return ZeroHash, 0, fmt.Errorf("cas: create fanout dir: %w", err)
	}
	if err := os.Rename(tmpName, final); err != nil {
		// On Windows a rename onto an existing file fails; another writer may
		// have won the race with identical content, which is fine.
		if st, statErr := os.Stat(final); statErr == nil && st.Size() == n {
			os.Remove(tmpName)
			return h, n, nil
		}
		os.Remove(tmpName)
		return ZeroHash, 0, fmt.Errorf("cas: publish blob: %w", err)
	}
	if err := syncDir(filepath.Dir(final)); err != nil {
		return ZeroHash, n, err
	}
	return h, n, nil
}

// syncDir is implemented per platform in dirsync_windows.go and
// dirsync_unix.go: Windows cannot flush a directory handle, POSIX must.

// Get returns the blob's bytes, verifying the digest.
//
// Verification on every read is deliberate: the Anti-CAS-Oracle rule means the
// UI never sees a raw hash, so a silent corruption would surface as "the
// editor shows different text than history says", which is unrecoverable
// once the bad snapshot is materialized.
func (b *BlobStore) Get(h Hash) ([]byte, error) {
	if h.IsZero() {
		return nil, fmt.Errorf("%w: zero hash", ErrInvalidHash)
	}
	data, err := os.ReadFile(b.Path(h))
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("%w: %s: %w", ErrBlobNotFound, h, os.ErrNotExist)
		}
		return nil, fmt.Errorf("cas: read blob %s: %w", h, err)
	}
	if got := HashOf(data); got != h {
		return nil, fmt.Errorf("%w: %s has digest %s", ErrCorruptBlob, h, got)
	}
	return data, nil
}

// Size returns the stored size of the blob without reading it into memory.
func (b *BlobStore) Size(h Hash) (int64, error) {
	if h.IsZero() {
		return 0, fmt.Errorf("%w: zero hash", ErrInvalidHash)
	}
	st, err := os.Stat(b.Path(h))
	if err != nil {
		if os.IsNotExist(err) {
			return 0, fmt.Errorf("%w: %s: %w", ErrBlobNotFound, h, os.ErrNotExist)
		}
		return 0, fmt.Errorf("cas: stat blob %s: %w", h, err)
	}
	return st.Size(), nil
}

// Has reports whether the blob is present. It does not verify content (use Get
// or a scrub pass for that); it is the cheap probe callers want before writing.
func (b *BlobStore) Has(h Hash) bool {
	if h.IsZero() {
		return false
	}
	_, err := os.Stat(b.Path(h))
	return err == nil
}

// List enumerates every stored blob in the fanout tree.
//
// Used by the mark-and-sweep purge (backend.md §2.3): the sweep walks all
// reachable tree hashes and deletes what List reports as unreachable.
func (b *BlobStore) List() ([]Hash, error) {
	l1s, err := os.ReadDir(b.root)
	if err != nil {
		return nil, fmt.Errorf("cas: list root: %w", err)
	}
	var out []Hash
	for _, l1 := range l1s {
		hashes, err := b.listFanoutLevel(l1)
		if err != nil {
			return nil, err
		}
		out = append(out, hashes...)
	}
	return out, nil
}

// listFanoutLevel walks one first-level fanout directory, skipping anything
// that is not a blob (a stray file in the CAS tree is not a reason to fail a
// purge, but it is a reason not to report it as reachable).
func (b *BlobStore) listFanoutLevel(l1 os.DirEntry) ([]Hash, error) {
	if !l1.IsDir() || len(l1.Name()) != fanoutLen {
		return nil, nil
	}
	l1Path := filepath.Join(b.root, l1.Name())
	l2s, err := os.ReadDir(l1Path)
	if err != nil {
		return nil, fmt.Errorf("cas: list %s: %w", l1Path, err)
	}
	var out []Hash
	for _, l2 := range l2s {
		if !l2.IsDir() || len(l2.Name()) != fanoutLen {
			continue
		}
		hashes, err := listBlobDir(filepath.Join(l1Path, l2.Name()))
		if err != nil {
			return nil, err
		}
		out = append(out, hashes...)
	}
	return out, nil
}

// listBlobDir returns the blob hashes named inside one level-2 directory.
func listBlobDir(dir string) ([]Hash, error) {
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("cas: list %s: %w", dir, err)
	}
	var out []Hash
	for _, f := range files {
		if f.IsDir() {
			continue
		}
		h, err := ParseHash(f.Name())
		if err != nil {
			continue
		}
		out = append(out, h)
	}
	return out, nil
}
