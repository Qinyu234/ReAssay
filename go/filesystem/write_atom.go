package filesystem

import (
	"context"
	"errors"

	"reassay/bash"
	"reassay/world"
)

func (m *Manager) runWriteAtom(ctx context.Context, atom bash.Atom, call, group string, stage int, cwd, userID string) atomResult {
	result := atomResult{cwd: cwd}
	err := m.chain.WithWriteLock(func() error {
		if err := m.chain.Begin(atom.Text); err != nil {
			return err
		}
		text, exit, pairs, next, runErr := bash.Run(ctx, m.world, atom, cwd, m.mount)
		result.text, result.exit, result.cwd = text, exit, next
		if errors.Is(runErr, bash.ErrWorldMayBeDirty) {
			return runErr
		}
		if runErr == nil && len(pairs) > 0 {
			record, appendErr := m.appendRecord(ctx, userID, atom.Text, call, group, stage, pairs)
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
