package kernel

import (
	"fmt"

	"reassay/world"
)

func (k *K) abort(pairs []world.Pair, cause error) error {
	for i := len(pairs) - 1; i >= 0; i-- {
		if err := pairs[i].Inverse.Apply(k.world); err != nil {
			return fmt.Errorf("%w; rolling back item %d failed: %v (interrupt marker left behind)", cause, i+1, err)
		}
	}
	if err := k.chain.End(); err != nil {
		return fmt.Errorf("%w (the world was rolled back, but the marker could not be removed: %v)", cause, err)
	}
	return cause
}

func (k *K) withLock(fn func() error) error {
	return k.chain.WithWriteLock(fn)
}

func describe(ops []world.Op) string {
	if len(ops) == 1 {
		op := ops[0]
		if op.Path != "" {
			return fmt.Sprintf("%s %s", op.Kind, op.Path)
		}
		return string(op.Kind)
	}
	return fmt.Sprintf("%d instructions", len(ops))
}
