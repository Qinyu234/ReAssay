package filesystem

import (
	"context"
	"errors"
	"strings"

	"reassay/bash"
	"reassay/world"
)

func (m *Manager) UndoN(ctx context.Context, count int, userID string) (world.Record, error) {
	meta, err := m.undoMeta(ctx, userID)
	if err != nil {
		return world.Record{}, err
	}
	m.call.Lock()
	defer m.call.Unlock()
	ticket := m.submitWrite()
	m.waitWrite(ticket)
	m.rw.Lock()
	record, err := m.chain.UndoNMeta(m.world, count, meta)
	m.rw.Unlock()
	m.finishWrite()
	return record, bash.HideHostRootWorld(m.world, err)
}

func (m *Manager) UndoGroup(ctx context.Context, group, userID string) (int, error) {
	meta, err := m.undoMeta(ctx, userID)
	if err != nil {
		return 0, err
	}
	m.call.Lock()
	defer m.call.Unlock()
	ticket := m.submitWrite()
	m.waitWrite(ticket)
	m.rw.Lock()
	count, err := m.chain.UndoGroupMeta(m.world, group, meta)
	m.rw.Unlock()
	m.finishWrite()
	return count, bash.HideHostRootWorld(m.world, err)
}

func (m *Manager) undoMeta(ctx context.Context, userID string) (world.RecordMeta, error) {
	userID = strings.TrimSpace(userID)
	if userID == "" {
		return world.RecordMeta{}, errors.New("filesystem: user ID is required")
	}
	return m.recordMeta(ctx, userID)
}
