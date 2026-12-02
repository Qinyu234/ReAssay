package hlc

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

// File permission and temp-file constants, named so no literal appears in the I/O
// path.
const (
	// dirPerm is the mode used when creating the bound file's directory.
	dirPerm os.FileMode = 0o755
	// boundTempPattern names the temp file written before the atomic rename. It
	// starts with a dot so a crashed write is invisible to casual listing.
	boundTempPattern = ".hlc-bound-*"
)

// MemoryStore is an in-memory Store. It exists for tests and for embedding a clock
// whose upper bound is persisted elsewhere (for example inside the same SQLite
// transaction that commits the batch).
type MemoryStore struct {
	mu    sync.Mutex
	bound Timestamp
	saves int
}

// NewMemoryStore returns a MemoryStore pre-loaded with bound.
func NewMemoryStore(bound Timestamp) *MemoryStore {
	return &MemoryStore{bound: bound}
}

// LoadBound implements Store.
func (m *MemoryStore) LoadBound() (Timestamp, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.bound, nil
}

// SaveBound implements Store.
func (m *MemoryStore) SaveBound(b Timestamp) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.bound = b
	m.saves++
	return nil
}

// Saves reports how many times SaveBound was called.
func (m *MemoryStore) Saves() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.saves
}

// FileStore persists the upper bound as the text form of a Timestamp in a small
// file, replaced atomically via write-to-temp + rename.
//
// SAFETY: the write path is deliberately conservative. The temp file is fsynced
// before the rename and the containing directory is fsynced after, so a crash
// leaves either the previous bound or the new one, never a torn value. A torn or
// unparsable file is reported as an error rather than silently treated as zero --
// treating corruption as "no bound" is exactly the failure the guard exists to
// prevent.
type FileStore struct {
	// Path is the file holding the upper bound.
	Path string
}

// NewFileStore returns a FileStore for path.
func NewFileStore(path string) *FileStore { return &FileStore{Path: path} }

// LoadBound implements Store. A missing file is not an error: it means no
// timestamp has ever been persisted by this installation.
func (f *FileStore) LoadBound() (Timestamp, error) {
	if err := f.checkPath(); err != nil {
		return Timestamp{}, err
	}
	data, err := os.ReadFile(f.Path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Timestamp{}, nil
		}
		return Timestamp{}, fmt.Errorf("hlc: read bound %q: %w", f.Path, err)
	}
	bound, err := ParseTimestamp(string(data))
	if err != nil {
		return Timestamp{}, fmt.Errorf("hlc: corrupt bound file %q: %w", f.Path, err)
	}
	return bound, nil
}

// SaveBound implements Store.
func (f *FileStore) SaveBound(b Timestamp) error {
	if err := f.checkPath(); err != nil {
		return err
	}
	dir := filepath.Dir(f.Path)
	if err := os.MkdirAll(dir, dirPerm); err != nil {
		return fmt.Errorf("hlc: create bound dir %q: %w", dir, err)
	}
	if err := writeAtomically(dir, f.Path, b); err != nil {
		return err
	}
	syncDir(dir)
	return nil
}

// checkPath rejects a zero FileStore before any I/O is attempted.
func (f *FileStore) checkPath() error {
	if f == nil || f.Path == "" {
		return errors.New("hlc: FileStore has no path")
	}
	return nil
}

// writeAtomically writes the text form of b to dest via a temp file in dir, so the
// rename stays on one volume and is therefore atomic.
func writeAtomically(dir, dest string, b Timestamp) error {
	tmp, err := os.CreateTemp(dir, boundTempPattern)
	if err != nil {
		return fmt.Errorf("hlc: create temp bound: %w", err)
	}
	tmpName := tmp.Name()
	if err := fillAndSync(tmp, b); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, dest); err != nil {
		_ = os.Remove(tmpName)
		return fmt.Errorf("hlc: rename bound into place: %w", err)
	}
	return nil
}

// fillAndSync writes b into tmp and flushes it to stable storage, then closes it.
// The temp file is removed by the caller on any error.
func fillAndSync(tmp *os.File, b Timestamp) error {
	if _, err := io.WriteString(tmp, b.String()); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("hlc: write temp bound: %w", err)
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("hlc: sync temp bound: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("hlc: close temp bound: %w", err)
	}
	return nil
}

// syncDir best-effort fsyncs a directory so the rename itself is durable.
// It returns whether sync was attempted on a regular directory path.
func syncDir(dir string) bool {
	d, err := os.Open(dir)
	if err != nil {
		return false
	}
	defer d.Close()
	info, statErr := d.Stat()
	if statErr != nil {
		return false
	}
	if !info.IsDir() {
		return false
	}
	_ = d.Sync()
	return true
}
