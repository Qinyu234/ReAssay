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
		record, err = m.recordMutation(recordMutationArgs{ctx: ctx,
			userID: m.mount.Owner, cmd: "write " + path, call: call, group: group, pair: pair})
		if err != nil {
			return err
		}
		return m.endMutation(nil)
	})
	m.rw.Unlock()
	m.finishWrite()
	return m.writeReply(writeReplyArgs{start: start, path: path, size: len(bytes), group: group, record: record, err: err})
}

type writeReplyArgs struct {
	start  time.Time
	path   string
	size   int
	group  string
	record world.Record
	err    error
}

func (m *Manager) writeReply(args writeReplyArgs) Reply {
	if args.err != nil {
		args.err = bash.HideHostRootWorld(m.world, fmt.Errorf("write: %s: %w", args.path, args.err))
		return Reply{Err: args.err, Exit: 1, Wall: time.Since(args.start)}
	}
	return Reply{
		Group: args.group, Output: fmt.Sprintf("wrote %d bytes to %s", args.size, args.path),
		Atoms: []Atom{{Stage: 1, Cmd: args.record.Cmd, Seq: args.record.Seq, Changed: args.record.Paths(), Exit: 0}},
		Seq:   args.record.Seq, Changed: args.record.Paths(), Wall: time.Since(args.start),
	}
}
