package kernel

import (
	"fmt"

	"reassay/world"
)

func (k *K) Apply(m Meta, ops []world.Op) (Receipt, error) {
	if m.Actor == "" {
		return Receipt{}, ErrNoActor
	}
	if len(ops) == 0 {
		return Receipt{}, nil
	}
	var out Receipt
	err := k.withLock(func() error {
		var err error
		out, err = k.applyLocked(m, ops)
		return err
	})
	return out, err
}

func (k *K) applyLocked(m Meta, ops []world.Op) (Receipt, error) {
	group := m.Group
	if group == "" {
		group = world.NewGroup()
	}
	cmd := m.Cmd
	if cmd == "" {
		cmd = describe(ops)
	}
	if err := k.chain.Begin(cmd); err != nil {
		return Receipt{}, fmt.Errorf("cannot leave an interrupt marker; leaving the world untouched: %w", err)
	}
	pairs, err := k.applyOpsLocked(ops)
	if err != nil {
		return Receipt{}, err
	}
	return k.commitAppliedLocked(m, group, cmd, pairs)
}
