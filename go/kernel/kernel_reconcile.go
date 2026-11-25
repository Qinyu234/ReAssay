package kernel

import (
	"fmt"

	"reassay/world"
)

func (k *K) reconcileLocked(m Meta) (SyncReceipt, error) {
	before, _, hasBaseline, err := k.world.LoadBaseline()
	if err != nil {
		return SyncReceipt{}, fmt.Errorf("read baseline: %w", err)
	}
	if !hasBaseline {
		return k.createBaselineLocked()
	}
	after, err := k.world.Capture()
	if err != nil {
		return SyncReceipt{}, err
	}
	diff := world.Compare(before, after)
	out := SyncReceipt{
		Changed: len(diff.Changed),
		Added:   len(diff.Added),
		Removed: len(diff.Removed),
	}

	marker := m.Cmd
	if marker == "" {
		marker = "reconcile (human/IDE)"
	}
	if err := k.chain.Begin(marker); err != nil {
		return out, fmt.Errorf("cannot leave an interrupt marker; leaving the world untouched: %w", err)
	}
	group := m.Group
	if group == "" {
		group = world.NewGroup()
	}
	pairs, err := k.world.MergeExternal(before, after)
	if err != nil {
		return out, err
	}
	out.Pairs = len(pairs)
	if len(pairs) == 0 {
		return k.saveReconciledBaseline(after, out)
	}
	return k.recordReconcileLocked(m, group, after, pairs, out)
}
