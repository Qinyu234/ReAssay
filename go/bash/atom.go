package bash

import (
	"context"
	"errors"
	"strings"

	"reassay/world"
)

func Run(ctx context.Context, w *world.World, atom Atom, cwd string, mount Mount) (string, int, []world.Pair, string, error) {
	if atom.leave != nil {
		return leaveScope(atom, cwd)
	}
	for _, entered := range atom.enters {
		entered.base = cwd
		entered.entered = true
	}

	text, exit, pairs, next, err := execute(ctx, w, atom, cwd, mount)
	err = HideHostRootWorld(w, err)
	if atom.negate && !errors.Is(err, ErrWorldMayBeDirty) {
		ok := err == nil && exit == 0
		if err != nil {
			text = appendLine(text, err.Error())
			err = nil
		}
		if ok {
			exit = 1
		} else {
			exit = 0
		}
	}
	atom.record(exit, err)
	return text, exit, pairs, next, err
}

func execute(ctx context.Context, w *world.World, atom Atom, cwd string, mount Mount) (string, int, []world.Pair, string, error) {
	if atom.Step != nil && atom.Step.kind == stepCd {
		next, err := changeDir(w, mount, atom.Step.path, cwd)
		return "", 0, nil, next, err
	}
	if atom.External != nil {
		layer, relative, ok := mount.Locate(cwd)
		if !ok || layer != LayerTree {
			return "", 1, nil, cwd, noSuch(cwd)
		}
		text, exit, pairs, err := runExternal(ctx, w, relative, mount, atom.External, atom.Env)
		return text, exit, pairs, cwd, err
	}
	out, pairs, err := exec(w, atom.Step, cwd, mount)
	if err != nil {
		return out, 1, pairs, cwd, err
	}
	return out, 0, pairs, cwd, nil
}

func leaveScope(atom Atom, cwd string) (string, int, []world.Pair, string, error) {
	s := atom.leave
	exit, err := 0, error(nil)
	next := cwd
	if s.entered {
		exit, err = s.lastExit, s.lastErr
		if s.negate {
			ok := err == nil && exit == 0
			if ok {
				exit, err = 1, nil
			} else {
				exit, err = 0, nil
			}
		}
		if s.subshell {
			next = s.base
		}
	} else if atom.state != nil {
		exit, err = atom.state.lastExit, atom.state.lastErr
	}
	atom.record(exit, err)
	return "", exit, nil, next, err
}

func (a Atom) record(exit int, err error) {
	if a.scope != nil {
		for s := a.scope; s != nil; s = s.parent {
			s.lastExit, s.lastErr = exit, err
		}
	}
	if a.state != nil {
		a.state.lastExit, a.state.lastErr = exit, err
	}
}

func appendLine(text, extra string) string {
	if text == "" {
		return extra
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text + extra
}

func changeDir(w *world.World, mount Mount, path, cwd string) (string, error) {
	if path == "" {
		return mount.Start(), nil
	}

	current := cwd
	if strings.HasPrefix(path, "/") {
		current = "/"
	}
	for _, part := range strings.Split(path, "/") {
		switch part {
		case "", ".":
			continue
		case "..":
			current = parentOf(current)
		default:
			next := "/" + part
			if current != "/" {
				next = current + "/" + part
			}
			layer, relative, ok := mount.Locate(next)
			if !ok {
				return cwd, cdNoSuch(path)
			}
			if layer == LayerTree && relative != "" {
				isDir, err := w.IsDir(relative)
				if err != nil || !isDir {
					return cwd, cdNoSuch(path)
				}
			}
			current = next
		}
	}
	return current, nil
}

func parentOf(virtual string) string {
	if virtual == "/" || virtual == "" {
		return "/"
	}
	if index := strings.LastIndex(virtual, "/"); index > 0 {
		return virtual[:index]
	}
	return "/"
}
