package filesystem

import (
	"context"

	"reassay/bash"
)

type runAtomArgs struct {
	ctx    context.Context
	atom   bash.Atom
	call   string
	group  string
	stage  int
	cwd    string
	userID string
}

func (m *Manager) runAtom(args runAtomArgs) atomResult {
	if !args.atom.Write() {
		return m.runReadAtom(args.ctx, args.atom, args.cwd, args.call)
	}
	ticket := m.submitWrite()
	m.waitWrite(ticket)
	defer m.finishWrite()
	m.rw.Lock()
	defer m.rw.Unlock()
	return m.runWriteAtom(runWriteAtomArgs{ctx: args.ctx,
		atom: args.atom, call: args.call, group: args.group, stage: args.stage, cwd: args.cwd, userID: args.userID})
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
