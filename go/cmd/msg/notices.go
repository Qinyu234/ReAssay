package main

import (
	"fmt"
	"os/user"
	"path/filepath"
	"strings"
	"time"

	"reassay/agent"
	"reassay/bash"
	"reassay/world"
)

func notices(tail world.Record, ok bool, lastFs int64, interrupt world.Interrupt, interrupted bool) []string {
	var out []string
	if text := rollbackNotice(tail, ok, lastFs); text != "" {
		out = append(out, text)
	}
	if text := interruptNotice(interrupt, interrupted); text != "" {
		out = append(out, text)
	}
	return out
}

func rollbackNotice(tail world.Record, ok bool, lastFs int64) string {
	if !ok || tail.Kind != world.KindUndo || tail.Seq <= lastFs {
		return ""
	}
	return fmt.Sprintf("the world was rolled back after this session (chain tail #%d is an undo); do not assume the previous change is still there.", tail.Seq)
}

func interruptNotice(interrupt world.Interrupt, interrupted bool) string {
	if !interrupted {
		return ""
	}
	return fmt.Sprintf(
		"the previous run was interrupted before it finished (%s, command: %s). The world may have changed without a record on the chain, and that kind of change cannot be undone; check the files before acting.",
		interrupt.At.Format("01-02 15:04"), interrupt.Cmd)
}

func atomNote(res agent.Result) string {
	note := fmt.Sprintf("exit %d · %s", res.ExitCode, res.Wall.Round(10*time.Millisecond))
	if len(res.Atoms) > 1 {
		note += fmt.Sprintf(" · %d segments", len(res.Atoms))
	}
	if res.Seq > 0 {
		note += fmt.Sprintf(" · chain #%d", res.Seq)
	}
	if res.Cwd != "" {
		note += " · in " + res.Cwd
	}
	if res.Truncated {
		note += " · output truncated, full text " + res.FullPath
	}
	return note
}

func resolveMount(owner, project, workspace string) (bash.Mount, error) {
	if owner == "" {
		owner = defaultOwner()
	}
	if project == "" {
		project = filepath.Base(filepath.Clean(workspace))
	}
	if !validMountName(owner) {
		return bash.Mount{}, fmt.Errorf("invalid -owner %q: only letters, digits, - and _ are allowed; it cannot be empty, \".\" or \"..\"", owner)
	}
	if !validMountName(project) {
		return bash.Mount{}, fmt.Errorf("invalid -project %q: only letters, digits, - and _ are allowed; it cannot be empty, \".\" or \"..\"", project)
	}
	return bash.Mount{Owner: owner, Project: project}, nil
}

func defaultOwner() string {
	if current, err := user.Current(); err == nil {
		name := current.Username
		if index := strings.LastIndexAny(name, `\/`); index >= 0 {
			name = name[index+1:]
		}
		if validMountName(name) {
			return name
		}
	}
	return "me"
}

func validMountName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '-', r == '_':
		default:
			return false
		}
	}
	return true
}
