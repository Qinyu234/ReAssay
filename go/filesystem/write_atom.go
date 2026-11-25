package filesystem

import (
	"context"
	"errors"

	"reassay/bash"
)

type runWriteAtomArgs struct {
	ctx    context.Context
	atom   bash.Atom
	call   string
	group  string
	stage  int
	cwd    string
	userID string
}

func (m *Manager) runWriteAtom(args runWriteAtomArgs) atomResult {
	result := atomResult{cwd: args.cwd}
	err := m.chain.WithWriteLock(func() error {
		if err := m.chain.Begin(args.atom.Text); err != nil {
			return err
		}
		text, exit, pairs, next, runErr := bash.Run(args.ctx, m.world, args.atom, args.cwd, m.mount)
		result.text, result.exit, result.cwd = text, exit, next
		if errors.Is(runErr, bash.ErrWorldMayBeDirty) {
			return runErr
		}
		if runErr == nil && len(pairs) > 0 {
			record, appendErr := m.appendRecord(appendRecordArgs{ctx: args.ctx,
				userID: args.userID, cmd: args.atom.Text, call: args.call, group: args.group, stage: args.stage, pairs: pairs})
			if appendErr != nil {
				return m.rollbackWrite(pairs, appendErr)
			}
			result.seq, result.changed = record.Seq, record.Paths()
		} else if runErr != nil && len(pairs) > 0 {
			return m.rollbackWrite(pairs, runErr)
		}
		return m.endMutation(runErr)
	})
	result.err = bash.HideHostRootWorld(m.world, err)
	return result
}
