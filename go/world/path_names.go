package world

import (
	"os"
	"strings"
	"time"
)

type cachedNames struct {
	modTime time.Time
	exact   map[string]struct{}
	folded  map[string]string
}

func (w *World) directoryNames(dir string) (*cachedNames, error) {
	info, err := os.Lstat(dir)
	if err != nil {
		return nil, err
	}
	if isLinkInfo(info) {
		return nil, linkError(dir)
	}
	if !info.IsDir() {
		return nil, ErrInvalidPath
	}
	modTime := info.ModTime()

	w.nameMu.Lock()
	cached := w.names[dir]
	w.nameMu.Unlock()
	if cached != nil && cached.modTime.Equal(modTime) {
		return cached, nil
	}

	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	names := &cachedNames{
		modTime: modTime,
		exact:   make(map[string]struct{}, len(entries)),
		folded:  make(map[string]string, len(entries)),
	}
	for _, entry := range entries {
		name := entry.Name()
		names.exact[name] = struct{}{}
		key := strings.ToLower(name)
		if _, ok := names.folded[key]; !ok {
			names.folded[key] = name
		}
	}
	after, err := os.Lstat(dir)
	if err == nil && after.ModTime().Equal(modTime) {
		w.nameMu.Lock()
		w.names[dir] = names
		w.nameMu.Unlock()
	}
	return names, nil
}
