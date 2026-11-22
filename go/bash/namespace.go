package bash

import (
	"errors"
	"fmt"
	"strings"

	"reassay/world"
)

var ErrNotExist = errors.New("No such file or directory")

type Layer int

const (
	LayerRoot Layer = iota
	LayerAccount
	LayerTree
)

type Mount struct {
	Owner   string
	Project string
}

func (m Mount) Valid() bool {
	return world.ValidSegment(m.Owner) && world.ValidSegment(m.Project)
}

func (m Mount) Path() string {
	return "/" + m.Owner + "/" + m.Project
}

func (m Mount) Start() string {
	return m.Path()
}

func (m Mount) Resolve(cwd, arg string) string {
	if arg == "" {
		if cwd == "" {
			return "/"
		}
		return cwd
	}
	path := arg
	if !strings.HasPrefix(path, "/") {
		base := cwd
		if base == "" {
			base = "/"
		}
		path = base + "/" + path
	}

	parts := make([]string, 0, strings.Count(path, "/")+1)
	for _, part := range strings.Split(path, "/") {
		switch part {
		case "", ".":
		case "..":
			if len(parts) > 0 {
				parts = parts[:len(parts)-1]
			}
		default:
			parts = append(parts, part)
		}
	}
	return "/" + strings.Join(parts, "/")
}

func (m Mount) Locate(virtual string) (Layer, string, bool) {
	if !strings.HasPrefix(virtual, "/") {
		return LayerRoot, "", false
	}
	if virtual == "/" {
		return LayerRoot, "", true
	}

	parts := strings.Split(strings.TrimPrefix(virtual, "/"), "/")
	for _, part := range parts {
		if part == "" || part == "." || part == ".." {
			return LayerRoot, "", false
		}
	}
	if len(parts) == 1 {
		if parts[0] == m.Owner {
			return LayerAccount, "", true
		}
		return LayerRoot, "", false
	}
	if parts[0] != m.Owner || parts[1] != m.Project {
		return LayerRoot, "", false
	}
	for _, part := range parts[2:] {
		if !world.ValidSegment(part) {
			return LayerRoot, "", false
		}
	}
	return LayerTree, strings.Join(parts[2:], "/"), true
}

func (m Mount) Virtual(relative string) string {
	base := m.Path()
	if relative == "" {
		return base
	}
	return base + "/" + relative
}

func (m Mount) Relative(cwd, arg, shown string) (string, error) {
	layer, relative, ok := m.Locate(m.Resolve(cwd, arg))
	if !ok || layer != LayerTree {
		if shown == "" {
			shown = arg
		}
		return "", noSuch(shown)
	}
	return relative, nil
}

func (m Mount) Glob(cwd, pattern string) (string, error) {
	layer, relative, ok := m.Locate(m.Resolve(cwd, pattern))
	if !ok || layer != LayerTree {
		return "", noSuch(pattern)
	}
	return relative, nil
}

func noSuch(shown string) error {
	if shown == "" {
		shown = "/"
	}
	return fmt.Errorf("%s: %w", shown, ErrNotExist)
}

type missingDirError struct {
	path string
}

func (e missingDirError) Error() string {
	return "cd: " + e.path + ": no such directory"
}

func (e missingDirError) Unwrap() error {
	return ErrNotExist
}

func cdNoSuch(path string) error {
	return missingDirError{path: path}
}
