package filesystem

import (
	"context"
	"fmt"

	"reassay/world"
)

func writeOp(path string, prior, next []byte) world.Op {
	if prior != nil {
		if splice, ok := world.SpliceOp(path, prior, next); ok {
			return splice
		}
	}
	return world.Op{Kind: world.KindRedirect, Path: path, Content: next}
}

func applyOp(w *world.World, op world.Op) (world.Pair, error) {
	inverse, err := op.Inverse(w)
	if err != nil {
		return world.Pair{}, err
	}
	pair := world.Pair{Forward: op, Inverse: inverse}
	if err := world.Checkpoint([]world.Pair{pair}); err != nil {
		return world.Pair{}, err
	}
	if err := op.Apply(w); err != nil {
		return world.Pair{}, err
	}
	return pair, nil
}

func (m *Manager) recordMutation(ctx context.Context, userID, cmd, call, group string, pair world.Pair) (world.Record, error) {
	record, err := m.appendRecord(ctx, userID, cmd, call, group, 1, []world.Pair{pair})
	if err != nil {
		return record, m.rollbackWrite([]world.Pair{pair}, err)
	}
	return record, nil
}

func (m *Manager) endMutation(cause error) error {
	if err := m.chain.End(); err != nil {
		if cause == nil {
			return fmt.Errorf("cannot clear the interrupt marker: %w", err)
		}
		return fmt.Errorf("%w; the interrupt marker could not be cleared: %v", cause, err)
	}
	return cause
}
