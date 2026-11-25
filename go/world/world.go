package world

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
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

func (w *World) Root() string { return w.root }

func (w *World) State() string { return w.state }
