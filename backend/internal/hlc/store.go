package hlc

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
)

const (
	dirPerm os.FileMode = 0o755

	boundTempPattern = ".hlc-bound-*"
)

type MemoryStore struct {
	mu    sync.Mutex
	bound Timestamp
	saves int
}

func NewMemoryStore(bound Timestamp) *MemoryStore {
	return &MemoryStore{bound: bound}
}

func (m *MemoryStore) LoadBound() (Timestamp, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.bound, nil
}

func (m *MemoryStore) SaveBound(b Timestamp) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.bound = b
	m.saves++
	return nil
}

func (m *MemoryStore) Saves() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.saves
}

// SAFETY: the write path is deliberately conservative. The temp file is fsynced

type FileStore struct {
	Path string
}

func NewFileStore(path string) *FileStore { return &FileStore{Path: path} }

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

func (f *FileStore) checkPath() error {
	if f == nil || f.Path == "" {
		return errors.New("hlc: FileStore has no path")
	}
	return nil
}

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
