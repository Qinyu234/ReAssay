package filesystem

import (
	"context"

	"reassay/bash"
)

func (m *Manager) runAtom(ctx context.Context, atom bash.Atom, call, group string, stage int, cwd, userID string) atomResult {
	if !atom.Write() {
		return m.runReadAtom(ctx, atom, cwd, call)
	}
	ticket := m.submitWrite()
	m.waitWrite(ticket)
	defer m.finishWrite()
	m.rw.Lock()
	defer m.rw.Unlock()
	return m.runWriteAtom(ctx, atom, call, group, stage, cwd, userID)
}

func (m *Manager) runReadAtom(ctx context.Context, atom bash.Atom, cwd, call string) atomResult {
	m.rw.RLock()
	defer m.rw.RUnlock()
	text, exit, pairs, next, err := bash.Run(ctx, m.world, atom, cwd, m.mount)
	var reads []Read
	if err == nil {
		reads = m.readRecords(atom, cwd, call)
	}
	return atomResult{text: text, exit: exit, err: err, changed: changedPaths(pairs), reads: reads, cwd: next}
}
