package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/preset"
	"github.com/reassay/reassay/internal/store"
)

const presetOpToolsCall = "tools/call"

const presetWriterPrincipal = "agent"

const maxInvocationIDLen = 256

type presetSession struct {
	SessionID    string
	WPID         string
	BranchID     string
	GrantID      string
	WaitState    string
	ActiveTurnID string
	Tainted      int
	PrincipalID  string
}

type presetTurnToken struct {
	PrincipalID string
	SessionID   string
	GrantID     string
	TurnID      string
	ExpiresAtMs int64
	Revoked     int
}

func (b *storeBackend) Preset(ctx context.Context, p gateway.PresetParams) (gateway.PresetResult, error) {

	op := strings.TrimSpace(p.Op)
	if op != "" && op != presetOpToolsCall {
		return gateway.PresetResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"reason": "unsupported op"})
	}

	rawToken := p.PrincipalToken
	if rawToken == "" {
		return gateway.PresetResult{}, gateway.NewError(gateway.ErrUnauthenticated, map[string]any{"reason": "principal_token required"})
	}

	sessionID := strings.TrimSpace(p.SessionID)
	if sessionID == "" {
		return gateway.PresetResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"reason": "session_id required"})
	}
	session, err := loadPresetSession(ctx, b.sql, sessionID)
	if err != nil {
		return gateway.PresetResult{}, err
	}
	if session.SessionID != sessionID {
		return gateway.PresetResult{}, gateway.NewError(gateway.ErrUnauthorizedScope, map[string]any{"reason": "session mismatch"})
	}

	if session.WaitState != "Ready" {
		return gateway.PresetResult{}, gateway.NewError(gateway.ErrSessionNotReady, map[string]any{"wait_state": session.WaitState})
	}

	if strings.TrimSpace(session.GrantID) == "" {
		return gateway.PresetResult{}, gateway.NewError(gateway.ErrUnauthorizedScope, map[string]any{"reason": "session grant_id required"})
	}

	if strings.TrimSpace(session.ActiveTurnID) == "" {
		return gateway.PresetResult{}, gateway.NewError(gateway.ErrTurnRevoked, map[string]any{"reason": "active_turn_id required"})
	}

	if strings.TrimSpace(session.WPID) == "" || strings.TrimSpace(session.BranchID) == "" {
		return gateway.PresetResult{}, gateway.NewError(gateway.ErrUnauthorizedScope, map[string]any{"reason": "wp_id and branch_id required"})
	}

	tokenSum := sha256.Sum256([]byte(rawToken))
	token, found, err := loadPresetTurnToken(ctx, b.sql, tokenSum[:])
	if err != nil {
		return gateway.PresetResult{}, err
	}
	if !found {
		return gateway.PresetResult{}, gateway.NewError(gateway.ErrTurnRevoked, map[string]any{"reason": "no matching turn token"})
	}
	now := time.Now().UnixMilli()
	if err := validatePresetToken(token, sessionID, session.GrantID, session.ActiveTurnID, now); err != nil {
		return gateway.PresetResult{}, err
	}
	principalID := token.PrincipalID

	if stored := session.PrincipalID; stored != "" && stored != principalID {
		return gateway.PresetResult{}, gateway.NewError(gateway.ErrUnauthorizedScope, map[string]any{"reason": "principal mismatch"})
	}

	chain, err := store.GrantChain(ctx, b.sql, sessionID)
	if err != nil {
		return gateway.PresetResult{}, gateway.NewError(gateway.ErrUnauthorizedScope, map[string]any{"reason": "grant chain unavailable"})
	}
	if len(chain) == 0 {
		return gateway.PresetResult{}, gateway.NewError(gateway.ErrUnauthorizedScope, map[string]any{"reason": "empty grant chain"})
	}
	var grant store.GrantRow
	grantFound := false
	for _, candidate := range chain {
		if candidate.GrantID == session.GrantID {
			grant = candidate
			grantFound = true
			break
		}
	}
	if !grantFound || grant.GrantID != session.GrantID {
		return gateway.PresetResult{}, gateway.NewError(gateway.ErrUnauthorizedScope, map[string]any{"reason": "session grant not in chain"})
	}

	if _, err := store.JSONStringSlice(grant.AllowedOpsJSON); err != nil {
		return gateway.PresetResult{}, gateway.NewError(gateway.ErrUnauthorizedScope, map[string]any{"reason": "invalid allowed_ops"})
	}
	if _, err := store.WpScopeKeys(grant.WpScopesJSON); err != nil {
		return gateway.PresetResult{}, gateway.NewError(gateway.ErrUnauthorizedScope, map[string]any{"reason": "invalid wp_scopes"})
	}

	invocationID := safeInvocationID(p.CallID, rawToken)

	exec := &preset.CASExecutor{
		Engine:          b.sql,
		Blobs:           b.blobs,
		SessionID:       session.SessionID,
		WPID:            session.WPID,
		BranchID:        session.BranchID,
		SnapshotID:      p.BaseSnapID,
		GrantID:         session.GrantID,
		Grant:           grant,
		WaitState:       session.WaitState,
		TurnActive:      true,
		TurnValid:       true,
		Tainted:         session.Tainted != 0,
		PrincipalID:     principalID,
		InvocationID:    invocationID,
		WriterPrincipal: presetWriterPrincipal,
	}

	result, err := preset.Invoke(ctx, exec, preset.Call{Name: p.Name, Arguments: p.Arguments})
	if err != nil {
		return gateway.PresetResult{}, mapPresetError(err)
	}
	return gateway.PresetResult{Output: result.Output}, nil
}

func validatePresetToken(token presetTurnToken, sessionID, grantID, activeTurnID string, now int64) error {
	if token.Revoked != 0 {
		return gateway.NewError(gateway.ErrTurnRevoked, map[string]any{"reason": "turn token revoked"})
	}
	if token.ExpiresAtMs <= now {
		return gateway.NewError(gateway.ErrTurnRevoked, map[string]any{"reason": "turn token expired"})
	}
	if token.SessionID != sessionID {
		return gateway.NewError(gateway.ErrUnauthorizedScope, map[string]any{"reason": "token session mismatch"})
	}
	if token.GrantID != grantID {
		return gateway.NewError(gateway.ErrUnauthorizedScope, map[string]any{"reason": "token grant mismatch"})
	}
	if token.TurnID != activeTurnID {
		return gateway.NewError(gateway.ErrTurnRevoked, map[string]any{"reason": "token turn mismatch"})
	}
	if strings.TrimSpace(token.PrincipalID) == "" {
		return gateway.NewError(gateway.ErrTurnRevoked, map[string]any{"reason": "token principal required"})
	}
	return nil
}

func safeInvocationID(callID, rawToken string) string {
	id := strings.TrimSpace(callID)
	if id != "" {
		if rawToken != "" && (id == rawToken || strings.Contains(id, rawToken)) {
			id = ""
		}
		if len(id) > maxInvocationIDLen {
			id = id[:maxInvocationIDLen]
		}
	}
	if id == "" {
		var buf [16]byte
		if _, err := rand.Read(buf[:]); err == nil {
			id = "preset_" + hex.EncodeToString(buf[:])
		} else {
			id = "preset_generated"
		}
	}
	return id
}

func loadPresetSession(ctx context.Context, q store.Querier, sessionID string) (presetSession, error) {
	const query = `
SELECT session_id, wp_id, branch_id, grant_id, wait_state, COALESCE(active_turn_id, ''), tainted_private
FROM sessions
WHERE session_id = ?`
	var s presetSession
	err := q.QueryRow(ctx, query, sessionID).Scan(
		&s.SessionID, &s.WPID, &s.BranchID, &s.GrantID, &s.WaitState, &s.ActiveTurnID, &s.Tainted,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return presetSession{}, gateway.NewError(gateway.ErrUnknownSession, map[string]any{"session_id": sessionID})
		}
		return presetSession{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	s.SessionID = sessionID
	s.PrincipalID = storedSessionPrincipal(ctx, q, sessionID)
	return s, nil
}

func storedSessionPrincipal(ctx context.Context, q store.Querier, sessionID string) string {
	var principal sql.NullString
	if err := q.QueryRow(ctx, `SELECT principal_id FROM sessions WHERE session_id = ?`, sessionID).Scan(&principal); err != nil {
		return ""
	}
	if !principal.Valid {
		return ""
	}
	return strings.TrimSpace(principal.String)
}

func loadPresetTurnToken(ctx context.Context, q store.Querier, tokenSha256 []byte) (presetTurnToken, bool, error) {
	if len(tokenSha256) != 32 {
		return presetTurnToken{}, false, nil
	}
	const query = `
SELECT principal_id, session_id, grant_id, turn_id, expires_at_ms, revoked
FROM turn_tokens
WHERE token_sha256 = ?`
	var t presetTurnToken
	err := q.QueryRow(ctx, query, tokenSha256).Scan(
		&t.PrincipalID, &t.SessionID, &t.GrantID, &t.TurnID, &t.ExpiresAtMs, &t.Revoked,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return presetTurnToken{}, false, nil
		}

		return presetTurnToken{}, false, gateway.NewError(gateway.ErrInternal, nil)
	}
	return t, true, nil
}

func mapPresetError(err error) error {
	if err == nil {
		return nil
	}

	var gwErr *gateway.Error
	if errors.As(err, &gwErr) {
		return gwErr
	}
	switch {
	case errors.Is(err, preset.ErrEditAnchorMismatch):
		return gateway.NewError(gateway.ErrEditAnchorMismatch, nil)
	case errors.Is(err, preset.ErrUnauthorizedScope):
		return gateway.NewError(gateway.ErrUnauthorizedScope, nil)
	case errors.Is(err, preset.ErrSessionNotReady):
		return gateway.NewError(gateway.ErrSessionNotReady, nil)
	case errors.Is(err, preset.ErrTurnRevoked):
		return gateway.NewError(gateway.ErrTurnRevoked, nil)
	case errors.Is(err, preset.ErrInvalidCall):
		return gateway.NewError(gateway.ErrInvalidParams, nil)
	case errors.Is(err, preset.ErrCASFirst):
		return gateway.NewError(gateway.ErrInternal, map[string]any{"reason": "CAS-first not satisfied"})
	case errors.Is(err, preset.ErrExecutorRequired):
		return gateway.NewError(gateway.ErrInternal, nil)
	case errors.Is(err, store.ErrStaleBranchHead):
		return gateway.NewError(gateway.ErrStaleBranch, nil)
	case errors.Is(err, store.ErrSnapshotLoad):
		return gateway.NewError(gateway.ErrUnauthorizedScope, nil)
	default:
		return gateway.NewError(gateway.ErrInternal, nil)
	}
}
