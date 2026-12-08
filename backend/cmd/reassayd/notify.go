package main

import (
	"encoding/json"
	"time"

	"github.com/reassay/reassay/internal/gateway"
)

func (b *storeBackend) publish(name string, data map[string]any, seq *int64, hlc *gateway.Hlc) {
	if b == nil || b.hub == nil {
		return
	}
	raw, err := json.Marshal(data)
	if err != nil {
		return
	}
	b.hub.Publish(name, raw, seq, hlc)
}

func (b *storeBackend) publishContextAppended(contextID string, seq int64, turnID string) {
	hlc := gateway.Hlc{WallMs: time.Now().UnixMilli(), Counter: 0}
	seqCopy := seq
	b.publish(gateway.NotifyContextAppended, map[string]any{
		"context_id": contextID,
		"seq":        seq,
		"turn_id":    turnID,
	}, &seqCopy, &hlc)
}

func (b *storeBackend) publishSessionChanged(sessionID string) {
	hlc := gateway.Hlc{WallMs: time.Now().UnixMilli(), Counter: 0}
	b.publish(gateway.NotifySessionChanged, map[string]any{
		"session_id": sessionID,
	}, nil, &hlc)
}

func (b *storeBackend) publishSnapshotCommitted(branchID, newSnapID string, txSeq int64, hlc gateway.Hlc) {
	b.publish(gateway.NotifySnapshotCommitted, map[string]any{
		"branch_id":   branchID,
		"new_snap_id": newSnapID,
		"tx_seq":      txSeq,
		"hlc":         hlc,
	}, &txSeq, &hlc)
}
