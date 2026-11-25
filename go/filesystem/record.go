package filesystem

import (
	"context"
	"fmt"

	"reassay/telemetry"
	"reassay/world"
)

func (m *Manager) appendRecord(ctx context.Context, userID, cmd, call, group string, stage int, pairs []world.Pair) (world.Record, error) {
	meta, err := m.recordMeta(ctx, userID)
	if err != nil {
		return world.Record{}, err
	}
	return m.chain.AppendAtomMetaLocked(cmd, call, group, stage, pairs, meta)
}

func (m *Manager) recordMeta(ctx context.Context, userID string) (world.RecordMeta, error) {
	traceID, spanID := telemetry.TraceIDs(ctx)
	meta := world.RecordMeta{Actor: "model", Owner: userID, TraceID: traceID, SpanID: spanID}
	if m.Clock != nil {
		meta.Stamp = m.Clock.Now().String()
		if err := m.Clock.Save(); err != nil {
			return world.RecordMeta{}, fmt.Errorf("cannot persist the clock, refusing to record: %w", err)
		}
	}
	return meta, nil
}
