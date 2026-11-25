package filesystem

import (
	"context"
	"fmt"
	"strings"
	"time"

	"reassay/world"
)

func (m *Manager) Edit(ctx context.Context, path, old, new, call string) Reply {
	start := time.Now()
	if old == "" {
		return Reply{Err: fmt.Errorf("edit: old is empty"), Exit: 1, Wall: time.Since(start)}
	}
	m.call.Lock()
	defer m.call.Unlock()
	ticket := m.submitWrite()
	m.waitWrite(ticket)
	m.rw.Lock()
	group := world.NewGroup()
	var record world.Record
	err := m.chain.WithWriteLock(func() error {
		current, err := m.editCurrent(path, old)
		if err != nil {
			return err
		}
		if err := m.chain.Begin("edit " + path); err != nil {
			return err
		}
		next := []byte(strings.Replace(current, old, new, 1))
		pair, err := applyOp(m.world, writeOp(path, []byte(current), next))
		if err != nil {
			return m.endMutation(err)
		}
		record, err = m.recordMutation(recordMutationArgs{ctx: ctx,
			userID: m.mount.Owner, cmd: "edit " + path, call: call, group: group, pair: pair})
		if err != nil {
			return err
		}
		return m.endMutation(nil)
	})
	m.rw.Unlock()
	m.finishWrite()
	return m.editReply(start, path, group, record, err)
}
