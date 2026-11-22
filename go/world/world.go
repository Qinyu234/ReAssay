package world

import (
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
)

const StateDir = ".reassay"

type World struct {
	root    string
	state   string
	hidden  string
	objects *objectStore

	nameMu sync.Mutex
	names  map[string]*cachedNames
}

func Open(root string) (*World, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err := os.MkdirAll(abs, 0o755); err != nil {
		return nil, err
	}
	canonical, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return nil, err
	}
	state := filepath.Join(canonical, StateDir)
	if err := requireRealDir(state); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	w := &World{
		root:    canonical,
		state:   state,
		hidden:  filepath.Join(canonical, StateDir, "hidden"),
		objects: openObjects(filepath.Join(canonical, StateDir)),
		names:   make(map[string]*cachedNames),
	}
	if err := os.MkdirAll(w.hidden, 0o755); err != nil {
		return nil, err
	}
	if err := requireRealDir(w.hidden); err != nil {
		return nil, err
	}
	return w, nil
}

func requireRealDir(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if isLinkInfo(info) || !info.IsDir() {
		return fmt.Errorf("%w: %s must be a real directory, not a link", ErrEscapes, path)
	}
	return nil
}

func (w *World) Root() string { return w.root }

func (w *World) State() string { return w.state }

func (w *World) IsHidden(relative string) bool {
	_, err := os.Lstat(filepath.Join(w.hidden, filepath.FromSlash(relative)))
	return err == nil
}

func (w *World) Hide(relative string) error {
	defer w.invalidateNames()
	source, err := w.resolve(relative, false)
	if err != nil {
		return err
	}
	marker := filepath.Join(w.hidden, filepath.FromSlash(relative))
	if err := checkRegular(source); err != nil {
		if errors.Is(err, fs.ErrNotExist) && w.IsHidden(relative) {
			return nil
		}
		return err
	}
	content, err := os.ReadFile(source)
	if err != nil {
		return err
	}
	if _, err := w.objects.put(content); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(marker), 0o755); err != nil {
		return err
	}
	if err := os.Rename(source, marker); err != nil {
		if err := copyFile(source, marker); err != nil {
			return err
		}
		return os.Remove(source)
	}
	return nil
}

func (w *World) Blob(digest []byte) ([]byte, bool, error) {
	return w.objects.get(hex.EncodeToString(digest))
}

func (w *World) resolveUnderExistingParent(relative string) (string, error) {
	return w.resolve(relative, false)
}

func (w *World) Unhide(relative string) error {
	defer w.invalidateNames()
	target, err := w.resolveUnderExistingParent(relative)
	if err != nil {
		return err
	}
	marker := filepath.Join(w.hidden, filepath.FromSlash(relative))
	if err := os.Rename(marker, target); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err := copyFile(marker, target); err != nil {
			return err
		}
		return os.Remove(marker)
	}
	return nil
}

func (w *World) clearHiddenMarker(relative string) error {
	err := os.Remove(filepath.Join(w.hidden, filepath.FromSlash(relative)))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

func (w *World) Read(relative string) (string, error) {
	bytes, err := w.ReadBytes(relative)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func (w *World) ReadBytes(relative string) ([]byte, error) {
	if w.IsHidden(relative) {
		return nil, ErrNotVisible
	}
	path, err := w.resolve(relative, false)
	if err != nil {
		return nil, err
	}
	if err := checkRegular(path); err != nil {
		return nil, err
	}
	return os.ReadFile(path)
}

func (w *World) WriteBytes(relative string, content []byte) error {
	defer w.invalidateNames()
	path, err := w.resolve(relative, true)
	if err != nil {
		return err
	}
	if err := checkRegular(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	if err := w.clearHiddenMarker(relative); err != nil {
		return err
	}
	return os.WriteFile(path, content, 0o644)
}

func (w *World) Remove(relative string) error {
	defer w.invalidateNames()
	path, err := w.resolve(relative, false)
	if err != nil {
		return err
	}
	if err := checkRegular(path); err != nil {
		return err
	}
	return os.Remove(path)
}

func (w *World) Rename(src, dst string) error {
	defer w.invalidateNames()
	from, err := w.resolve(src, false)
	if err != nil {
		return err
	}
	to, err := w.resolveUnderExistingParent(dst)
	if err != nil {
		return err
	}
	if err := checkRegular(from); err != nil {
		return err
	}
	if _, err := os.Lstat(to); err == nil {
		return errors.New("move destination already present")
	}
	if err := w.clearHiddenMarker(dst); err != nil {
		return err
	}
	return os.Rename(from, to)
}

func (w *World) CreateDir(relative string) error {
	defer w.invalidateNames()
	path, err := w.resolve(relative, false)
	if err != nil {
		if errors.Is(err, ErrCaseCollision) {
			return err
		}
		if errors.Is(err, fs.ErrNotExist) {
			return mkdirParentError(relative)
		}
		return err
	}
	if err := os.Mkdir(path, 0o755); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return mkdirParentError(relative)
		}
		return err
	}
	return nil
}

func (w *World) RemoveDir(relative string) error {
	defer w.invalidateNames()
	path, err := w.resolve(relative, false)
	if err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		return fmt.Errorf("rmdir %s: Not a directory", relative)
	}
	return os.Remove(path)
}

func (w *World) IsDir(relative string) (bool, error) {
	path, err := w.resolve(relative, false)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return info.IsDir(), nil
}

func (w *World) ExistsFile(relative string) (bool, error) {
	if w.IsHidden(relative) {
		return false, nil
	}
	path, err := w.resolve(relative, false)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return false, nil
		}
		return false, err
	}
	_, err = os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if err := checkRegular(path); err != nil {
		return false, err
	}
	return true, nil
}

func (w *World) ListDir(relative string) ([]string, error) {
	w.invalidateNames()
	dir := w.root
	if relative != "" {
		path, err := w.resolve(relative, false)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil, nil
			}
			return nil, err
		}
		info, err := os.Lstat(path)
		if err != nil || !info.IsDir() {
			return nil, nil
		}
		dir = path
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		if isLinkMode(entry.Type()) {
			continue
		}
		name := entry.Name()
		if entry.IsDir() {
			name += "/"
		}
		if !entry.IsDir() && !entry.Type().IsRegular() {
			continue
		}
		out = append(out, name)
	}
	sort.Strings(out)
	return out, nil
}

func (w *World) List() ([]string, error) {
	w.invalidateNames()
	var out []string
	err := w.collect(w.root, &out)
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}

func (w *World) collect(dir string, out *[]string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if isLinkInfo(info) {
			continue
		}
		relative, err := filepath.Rel(w.root, path)
		if err != nil {
			return err
		}
		relative = filepath.ToSlash(relative)
		if info.IsDir() {
			if err := w.collect(path, out); err != nil {
				return err
			}
			continue
		}
		if !info.Mode().IsRegular() || w.IsHidden(relative) {
			continue
		}
		*out = append(*out, relative)
	}
	return nil
}

func (w *World) snapshot() (map[string][]byte, error) {
	files, err := w.List()
	if err != nil {
		return nil, err
	}
	out := make(map[string][]byte, len(files))
	for _, relative := range files {
		bytes, err := w.ReadBytes(relative)
		if err != nil {
			return nil, err
		}
		out[relative] = bytes
	}
	return out, nil
}

func copyFile(from, to string) error {
	bytes, err := os.ReadFile(from)
	if err != nil {
		return err
	}
	return os.WriteFile(to, bytes, 0o644)
}
