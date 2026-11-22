package bash

import (
	"sort"
	"strings"

	"reassay/world"
)

func ReadPaths(w *world.World, atom Atom, cwd string) []string {
	if w == nil || atom.Step == nil {
		return nil
	}
	mount, ok := mountAt(cwd)
	if !ok {
		return nil
	}
	collector := &readPaths{world: w, mount: mount, cwd: cwd, seen: make(map[string]bool)}
	collector.step(atom.Step)
	if len(collector.seen) == 0 {
		return nil
	}
	out := make([]string, 0, len(collector.seen))
	for path := range collector.seen {
		out = append(out, path)
	}
	sort.Strings(out)
	return out
}

func mountAt(cwd string) (Mount, bool) {
	if !strings.HasPrefix(cwd, "/") {
		return Mount{}, false
	}
	parts := strings.Split(strings.TrimPrefix(cwd, "/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return Mount{}, false
	}
	mount := Mount{Owner: parts[0], Project: parts[1]}
	return mount, mount.Valid()
}

type readPaths struct {
	world *world.World
	mount Mount
	cwd   string
	seen  map[string]bool
}

func (r *readPaths) step(s *step) {
	switch s.kind {
	case stepCat:
		for _, path := range s.paths {
			r.file(path)
		}
	case stepLs, stepFind:
		r.dir(s.path)
	case stepGrep:
		r.glob(s.glob)
	case stepHead, stepWc:
		r.file(s.path)
	case stepDiff:
		r.file(s.src)
		r.file(s.dst)
	case stepPwd:
		r.dir("")
	case stepPipe:
		if s.inner != nil {
			r.step(s.inner)
		}
	}
}

func (r *readPaths) file(arg string) {
	relative, err := r.mount.Relative(r.cwd, arg, arg)
	if err != nil {
		return
	}
	exists, err := r.world.ExistsFile(relative)
	if err != nil || !exists {
		return
	}
	r.seen[relative] = true
}

func (r *readPaths) dir(arg string) {
	relative, err := r.mount.Relative(r.cwd, arg, arg)
	if err != nil {
		return
	}
	isDir, err := r.world.IsDir(relative)
	if err != nil || !isDir {
		return
	}
	r.seen[relative] = true
}

func (r *readPaths) glob(pattern string) {
	if pattern == "" {
		return
	}
	relative, err := r.mount.Glob(r.cwd, pattern)
	if err != nil {
		return
	}
	files, err := r.world.List()
	if err != nil {
		return
	}
	for _, path := range files {
		if globMatch(relative, path) {
			r.seen[path] = true
		}
	}
}
