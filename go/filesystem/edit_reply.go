package filesystem

import (
	"fmt"
	"strings"
	"time"

	"reassay/bash"
	"reassay/world"
)

func (m *Manager) editReply(start time.Time, path, group string, record world.Record, err error) Reply {
	if err != nil {
		if strings.HasPrefix(err.Error(), "edit: ") {
			return Reply{Err: err, Exit: 1, Wall: time.Since(start)}
		}
		err = bash.HideHostRootWorld(m.world, fmt.Errorf("edit: %s: %w", path, err))
		return Reply{Err: err, Exit: 1, Wall: time.Since(start)}
	}
	return Reply{
		Group: group, Output: fmt.Sprintf("edited %s", path),
		Atoms: []Atom{{Stage: 1, Cmd: record.Cmd, Seq: record.Seq, Changed: record.Paths(), Exit: 0}},
		Seq:   record.Seq, Changed: record.Paths(), Wall: time.Since(start),
	}
}
