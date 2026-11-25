package kernel

import (
	"fmt"

	"reassay/world"
)

func (k *K) applyOpsLocked(ops []world.Op) ([]world.Pair, error) {
	pairs := make([]world.Pair, 0, len(ops))
	for i, op := range ops {
		inverse, err := op.Inverse(k.world)
		if err != nil {
			return nil, k.abort(pairs, fmt.Errorf("item %d (%s): cannot compute the inverse: %w", i+1, op.Kind, err))
		}
		if err := op.Apply(k.world); err != nil {
			return nil, k.abort(pairs, fmt.Errorf("item %d (%s) failed: %w", i+1, op.Kind, err))
		}
		pairs = append(pairs, world.Pair{Forward: op, Inverse: inverse})
	}
	return pairs, nil
}
