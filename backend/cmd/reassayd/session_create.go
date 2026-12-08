package main

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/store"
)

func (b *storeBackend) createSession(ctx context.Context, p gateway.SessionCreateParams) (gateway.SessionCreateResult, error) {
	if p.WPID == "" || p.BranchID == "" || p.PresetID == "" || p.GrantID == "" {
		return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrInvalidParams, nil)
	}
	if len(p.ModelSpec) == 0 || !json.Valid(p.ModelSpec) {
		return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"field": "model_spec"})
	}
	if len(p.TaskContractJSON) != 0 && !json.Valid(p.TaskContractJSON) {
		return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"field": "task_contract_json"})
	}
	if p.ParentSessionID != "" {
		return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrUnauthorizedScope, map[string]any{"reason": "parent sessions require explicit grant attenuation"})
	}

	var isPrivate int
	if err := b.sql.QueryRow(ctx, `SELECT is_private FROM meta_workspaces WHERE wp_id = ?`, p.WPID).Scan(&isPrivate); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrUnknownWorkspace, map[string]any{"wp_id": p.WPID})
		}
		return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	var one int
	if err := b.sql.QueryRow(ctx, `SELECT 1 FROM branches WHERE wp_id = ? AND branch_id = ?`, p.WPID, p.BranchID).Scan(&one); err != nil {
		return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrUnknownSnapshot, map[string]any{"branch_id": p.BranchID})
	}
	if err := b.sql.QueryRow(ctx, `SELECT 1 FROM meta_presets WHERE preset_id = ?`, p.PresetID).Scan(&one); err != nil {
		return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"preset_id": p.PresetID})
	}
	if err := b.sql.QueryRow(ctx, `SELECT 1 FROM session_grants WHERE grant_id = ?`, p.GrantID).Scan(&one); err != nil {
		return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrUnauthorizedScope, map[string]any{"grant_id": p.GrantID})
	}

	sessionSuffix, err := randomID()
	if err != nil {
		return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	sessionID := "sess_" + sessionSuffix

	contextID := p.ContextID
	createFreshContext := contextID == ""
	if createFreshContext {
		contextSuffix, err := randomID()
		if err != nil {
			return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrInternal, nil)
		}
		contextID = "ctx_" + contextSuffix
	} else {
		if err := b.sql.QueryRow(ctx, `SELECT 1 FROM context_streams WHERE context_id = ?`, contextID).Scan(&one); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrContextNotFound, map[string]any{"context_id": contextID})
			}
			return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrInternal, nil)
		}
	}

	modelJSON := p.ModelSpec
	taskJSON := p.TaskContractJSON
	if len(taskJSON) == 0 {
		taskJSON = json.RawMessage("null")
	}

	tx, err := b.sql.BeginTx(ctx)
	if err != nil {
		return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	defer func() { _ = tx.Rollback() }()

	if createFreshContext {
		if err := store.CreateContextStream(ctx, tx, contextID, p.PresetID, isPrivate); err != nil {
			return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrInternal, nil)
		}
	}

	_, err = tx.Exec(ctx, `INSERT INTO sessions (session_id, parent_session_id, wp_id, active_context_id, branch_id, grant_id, tainted_private, wait_state, model_spec_json, task_contract_json) VALUES (?, NULL, ?, ?, ?, ?, ?, 'Ready', ?, ?)`, sessionID, p.WPID, contextID, p.BranchID, p.GrantID, isPrivate, string(modelJSON), string(taskJSON))
	if err != nil {
		return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}

	_, err = store.AppendSessionEntryTx(ctx, tx, store.SessionEntryInput{
		SessionID:   sessionID,
		ContextID:   contextID,
		Kind:        store.SessionEntryKindActive,
		CreatedAtMs: time.Now().UnixMilli(),
		Provenance:  "{}",
	})
	if err != nil {
		return gateway.SessionCreateResult{}, sessionEntryError(err)
	}
	if err := tx.Commit(); err != nil {
		return gateway.SessionCreateResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	return gateway.SessionCreateResult{SessionID: sessionID, ActiveContextID: contextID}, nil
}

func randomID() (string, error) {
	var data [16]byte
	if _, err := rand.Read(data[:]); err != nil {
		return "", fmt.Errorf("random id: %w", err)
	}
	return strings.ToLower(hex.EncodeToString(data[:])), nil
}

func sessionEntryError(err error) *gateway.Error {
	switch {
	case errors.Is(err, store.ErrSessionNotFound):
		return gateway.NewError(gateway.ErrUnknownSession, nil)
	case errors.Is(err, store.ErrSessionArchived):
		return gateway.NewError(gateway.ErrSessionArchived, nil)
	case errors.Is(err, store.ErrContextNotFound):
		return gateway.NewError(gateway.ErrContextNotFound, nil)
	case errors.Is(err, store.ErrSessionEntryInvalid):
		return gateway.NewError(gateway.ErrInvalidParams, nil)
	case errors.Is(err, store.ErrSessionEntryConflict):
		return gateway.NewError(gateway.ErrSeqBlocked, nil)
	}
	return gateway.NewError(gateway.ErrInternal, nil)
}
