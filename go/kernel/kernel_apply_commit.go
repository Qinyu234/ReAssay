package kernel

import (
	"fmt"

	"reassay/world"
)

func (k *K) commitAppliedLocked(m Meta, group, cmd string, pairs []world.Pair) (Receipt, error) {
	stamp := k.clock.Now()
	record, err := k.chain.AppendAtomMetaLocked(cmd, m.Call, group, 1, pairs, world.RecordMeta{
		Actor:   string(m.Actor),
		Owner:   m.Owner,
		Stamp:   stamp.String(),
		TraceID: m.TraceID,
		SpanID:  m.SpanID,
	})
	if err != nil {
		return Receipt{}, k.abort(pairs, fmt.Errorf("changes applied but could not be appended to the chain: %w", err))
	}
	if err := k.clock.Save(); err != nil {
		return Receipt{}, fmt.Errorf("record appended to the chain, but the clock could not be persisted: %w", err)
	}
	if err := k.chain.End(); err != nil {
		return Receipt{}, fmt.Errorf("record appended to the chain, but the marker could not be removed: %w", err)
	}
	return Receipt{
		Seq:     record.Seq,
		Hash:    record.Hash,
		Stamp:   record.Stamp,
		Changed: record.Paths(),
		TraceID: record.TraceID,
		SpanID:  record.SpanID,
	}, nil
}
