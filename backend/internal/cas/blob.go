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

const tempBlobPattern = ".incoming-*"

const fanoutLen = 2

const blobDirPerm = 0o755

var (
	ErrBlobNotFound = errors.New("cas: blob not found")

	ErrCorruptBlob = errors.New("cas: blob content does not match its hash")

	ErrInvalidHash = errors.New("cas: invalid object hash")
)

type BlobStore struct {
	root string
}

func OpenBlobStore(dir string) (*BlobStore, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("cas: empty blob store directory")
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, fmt.Errorf("cas: resolve blob store directory: %w", err)
	}
	if err := os.MkdirAll(abs, blobDirPerm); err != nil {
		return nil, fmt.Errorf("cas: create blob store directory: %w", err)
	}
	return &BlobStore{root: abs}, nil
}

func (b *BlobStore) Root() string { return b.root }

func (b *BlobStore) Path(h Hash) string {
	hex := h.String()
	return filepath.Join(b.root, hex[:fanoutLen], hex[fanoutLen:2*fanoutLen], hex)
}

func (b *BlobStore) Put(data []byte) (Hash, error) {
	h, _, err := b.PutReader(bytes.NewReader(data))
	return h, err
}

func (b *BlobStore) PutReader(r io.Reader) (Hash, int64, error) {
	tmp, err := os.CreateTemp(b.root, tempBlobPattern)
	if err != nil {
		return ZeroHash, 0, fmt.Errorf("cas: create temp blob: %w", err)
	}
	tmpName := tmp.Name()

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

		os.Remove(tmpName)
		return h, n, nil
	}

	if err := os.MkdirAll(filepath.Dir(final), blobDirPerm); err != nil {
		os.Remove(tmpName)
		return ZeroHash, 0, fmt.Errorf("cas: create fanout dir: %w", err)
	}
	if err := os.Rename(tmpName, final); err != nil {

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

func (b *BlobStore) Has(h Hash) bool {
	if h.IsZero() {
		return false
	}
	_, err := os.Stat(b.Path(h))
	return err == nil
}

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
