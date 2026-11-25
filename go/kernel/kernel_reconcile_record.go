package kernel

import (
	"fmt"

	"reassay/world"
)

func (k *K) recordReconcileLocked(m Meta, group string, after *world.Snapshot, pairs []world.Pair, out SyncReceipt) (SyncReceipt, error) {
	cmd := m.Cmd
	if cmd == "" {
		cmd = fmt.Sprintf("reconcile: %d paths (human/IDE)", len(pairs))
	}
	if err := k.chain.Begin(cmd); err != nil {
		return out, err
	}
	stamp := k.clock.Now()
	record, err := k.chain.AppendAtomMetaLocked(cmd, m.Call, group, 1, pairs, world.RecordMeta{
		Actor:   string(m.Actor),
		Owner:   m.Owner,
		Stamp:   stamp.String(),
		TraceID: m.TraceID,
		SpanID:  m.SpanID,
	})
	if err != nil {
		return out, fmt.Errorf("could not append the reconciliation record to the chain: %w", err)
	}
	if err := k.clock.Save(); err != nil {
		return out, fmt.Errorf("record appended to the chain, but the clock could not be persisted: %w", err)
	}
	if err := k.chain.End(); err != nil {
		return out, fmt.Errorf("record appended to the chain, but the marker could not be removed: %w", err)
	}
	at, err := k.world.SaveBaseline(after)
	if err != nil {
		return out, fmt.Errorf("record appended to the chain, but the baseline could not be persisted: %w", err)
	}
	out.Time = at
	out.Seq = record.Seq
	out.Hash = record.Hash
	out.Stamp = record.Stamp
	return out, nil
}
