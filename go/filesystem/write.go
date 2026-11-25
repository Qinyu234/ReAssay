package filesystem

import (
	"context"
	"fmt"
	"time"

	"reassay/bash"
	"reassay/world"
)

func (m *Manager) Write(ctx context.Context, path, content, call string) Reply {
	start := time.Now()
	bytes := []byte(content)
	m.call.Lock()
	defer m.call.Unlock()
	ticket := m.submitWrite()
	m.waitWrite(ticket)
	m.rw.Lock()
	group := world.NewGroup()
	var record world.Record
	err := m.chain.WithWriteLock(func() error {
		if err := m.chain.Begin("write " + path); err != nil {
			return err
		}
		prior, readErr := m.world.ReadBytes(path)
		if readErr != nil {
			prior = nil
		}
		pair, err := applyOp(m.world, writeOp(path, prior, bytes))
		if err != nil {
			return m.endMutation(err)
		}
		record, err = m.recordMutation(ctx, m.mount.Owner, "write "+path, call, group, pair)
		if err != nil {
			return err
		}
		return m.endMutation(nil)
	})
	m.rw.Unlock()
	m.finishWrite()
	return m.writeReply(start, path, len(bytes), group, record, err)
}

func (m *Manager) writeReply(start time.Time, path string, size int, group string, record world.Record, err error) Reply {
	if err != nil {
		err = bash.HideHostRootWorld(m.world, fmt.Errorf("write: %s: %w", path, err))
		return Reply{Err: err, Exit: 1, Wall: time.Since(start)}
	}
	return Reply{
		Group: group, Output: fmt.Sprintf("wrote %d bytes to %s", size, path),
		Atoms: []Atom{{Stage: 1, Cmd: record.Cmd, Seq: record.Seq, Changed: record.Paths(), Exit: 0}},
		Seq:   record.Seq, Changed: record.Paths(), Wall: time.Since(start),
	}
}
