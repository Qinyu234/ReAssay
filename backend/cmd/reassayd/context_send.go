package main

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/reassay/reassay/internal/gateway"
	"github.com/reassay/reassay/internal/preset"
	"github.com/reassay/reassay/internal/provider"
	"github.com/reassay/reassay/internal/store"
)

const sendReservationTTL = 5 * time.Minute

const contextSendEventScanLimit = 1_000_000

type sendSession struct {
	SessionID string
	WPID      string
	BranchID  string
	GrantID   string
	ModelSpec string
	WaitState string
	Tainted   int
}

func (b *storeBackend) sendOllama(ctx context.Context, p gateway.SendParams) (gateway.SendResult, error) {
	if p.ContextID == "" || strings.TrimSpace(p.IdempotencyKey) == "" {
		return gateway.SendResult{}, gateway.NewError(gateway.ErrInvalidParams, nil)
	}
	meta, err := store.GetContextStream(ctx, b.sql, p.ContextID)
	if err != nil {
		if errors.Is(err, store.ErrContextNotFound) {
			return gateway.SendResult{}, gateway.NewError(gateway.ErrContextNotFound, map[string]any{"context_id": p.ContextID})
		}
		return gateway.SendResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if meta.Archived != 0 {
		return gateway.SendResult{}, gateway.NewError(gateway.ErrArchivedContext, map[string]any{"context_id": p.ContextID})
	}

	session, err := b.loadSendSession(ctx, p.ContextID)
	if err != nil {
		return gateway.SendResult{}, err
	}

	grant, allowedOps, err := loadSendGrant(ctx, b.sql, session.SessionID, session.GrantID)
	if err != nil {
		return gateway.SendResult{}, err
	}

	expectedSeq := meta.CurrentSeq
	if p.ExpectedSeq != nil {
		expectedSeq = *p.ExpectedSeq
	}
	if expectedSeq < 0 || expectedSeq > meta.CurrentSeq {
		return gateway.SendResult{}, gateway.NewError(gateway.ErrSeqBlocked, map[string]any{"expected_seq": expectedSeq, "current_seq": meta.CurrentSeq})
	}

	spec, endpoint, err := b.resolveOllamaEndpoint(ctx, p.ModelSpec, session.ModelSpec)
	if err != nil {
		return gateway.SendResult{}, err
	}
	if !containsString(allowedOps, "context.send") && !containsString(allowedOps, "*") {
		return gateway.SendResult{}, gateway.NewError(gateway.ErrUnauthorizedScope, map[string]any{"operation": "context.send"})
	}

	tainted := meta.Tainted != 0 || session.Tainted != 0
	allowedEndpoints, err := store.JSONStringSlice(grant.AllowedEndpointsJSON)
	if err != nil {
		return gateway.SendResult{}, gateway.NewError(gateway.ErrUnauthorizedScope, nil)
	}
	if !containsString(allowedEndpoints, endpoint.EndpointID) {
		return gateway.SendResult{}, gateway.NewError(gateway.ErrUnauthorizedScope, map[string]any{"endpoint_id": endpoint.EndpointID})
	}
	if err := checkTaintedEgress(tainted, grant, endpoint); err != nil {
		return gateway.SendResult{}, err
	}

	systemPrompt, tools, err := loadPreset(ctx, b.sql, meta.PresetID)
	if err != nil {
		return gateway.SendResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"preset_id": meta.PresetID})
	}
	events, err := store.ListContextEvents(ctx, b.sql, store.ContextReadFilter{ContextID: p.ContextID, FromSeq: int64Ptr(1), ToSeq: &expectedSeq, Limit: contextSendEventScanLimit})
	if err != nil {
		return gateway.SendResult{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	messages := contextMessages(events)
	prepared, err := provider.PrepareOllama(endpoint, spec, systemPrompt, messages, tools)
	if err != nil {
		return gateway.SendResult{}, gateway.NewError(gateway.ErrInvalidParams, map[string]any{"reason": err.Error()})
	}

	claim, err := b.claimContextSend(ctx, p, prepared, expectedSeq)
	if err != nil {
		return gateway.SendResult{}, err
	}
	if claim.Existing {
		switch claim.Status {
		case "COMMITTED":
			return gateway.SendResult{ReservationID: claim.ReservationID, Status: "COMMITTED"}, nil
		case "IN_FLIGHT":
			return gateway.SendResult{ReservationID: claim.ReservationID, Status: "IN_FLIGHT"}, nil
		default:
			return gateway.SendResult{}, gateway.NewError(gateway.ErrSeqBlocked, map[string]any{"blocking_status": claim.Status})
		}
	}

	response, err := prepared.Chat(ctx, nil)
	if err != nil {
		_ = b.finishContextSend(ctx, claim.ReservationID, "UNKNOWN_INTERRUPTED", session.SessionID)
		return gateway.SendResult{}, gateway.NewError(gateway.ErrInternal, map[string]any{"reason": err.Error()})
	}
	if err := b.commitAssistantAndReservation(ctx, p, prepared, response, claim.ReservationID, expectedSeq, session.SessionID, endpoint); err != nil {
		_ = b.finishContextSend(ctx, claim.ReservationID, "UNKNOWN_INTERRUPTED", session.SessionID)
		return gateway.SendResult{}, gateway.NewError(gateway.ErrInternal, map[string]any{"reason": err.Error()})
	}
	b.publishContextAppended(p.ContextID, expectedSeq+1, "")
	return gateway.SendResult{ReservationID: claim.ReservationID, Status: "COMMITTED"}, nil
}

func (b *storeBackend) resolveOllamaEndpoint(ctx context.Context, modelSpec json.RawMessage, sessionModelSpec string) (provider.ModelSpec, provider.Endpoint, error) {
	rawSpec := modelSpec
	if len(rawSpec) == 0 {
		rawSpec = json.RawMessage(sessionModelSpec)
	}
	spec, err := decodeModelSpec(rawSpec)
	if err != nil {
		return provider.ModelSpec{}, provider.Endpoint{}, gateway.NewError(gateway.ErrInternal, map[string]any{"reason": "no provider adapter for model_spec"})
	}
	if spec.Provider != provider.ProviderOllama {
		return provider.ModelSpec{}, provider.Endpoint{}, gateway.NewError(gateway.ErrInternal, map[string]any{"reason": "no provider adapter for model_spec"})
	}
	endpoint, err := findEndpoint(ctx, b.sql, spec.EndpointID)
	if err != nil {
		return provider.ModelSpec{}, provider.Endpoint{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if endpoint.EndpointID == "" {
		return provider.ModelSpec{}, provider.Endpoint{}, gateway.NewError(gateway.ErrInternal, map[string]any{"reason": "no provider adapter for registered endpoint"})
	}
	return spec, endpoint, nil
}

func (b *storeBackend) loadSendSession(ctx context.Context, contextID string) (sendSession, error) {
	var session sendSession
	err := b.sql.QueryRow(ctx, `
SELECT s.session_id, s.wp_id, s.branch_id, s.grant_id, s.model_spec_json, s.wait_state, s.tainted_private
FROM sessions s WHERE s.active_context_id = ? ORDER BY s.session_id LIMIT 1`, contextID).Scan(
		&session.SessionID, &session.WPID, &session.BranchID, &session.GrantID, &session.ModelSpec, &session.WaitState, &session.Tainted,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return sendSession{}, gateway.NewError(gateway.ErrUnauthorizedScope, map[string]any{"reason": "context has no session authority"})
		}
		return sendSession{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	return session, nil
}

func loadSendGrant(ctx context.Context, q store.Querier, sessionID, grantID string) (store.GrantRow, []string, error) {
	chain, err := store.GrantChain(ctx, q, sessionID)
	if err != nil {
		return store.GrantRow{}, nil, gateway.NewError(gateway.ErrUnauthorizedScope, nil)
	}
	if len(chain) == 0 {
		return store.GrantRow{}, nil, gateway.NewError(gateway.ErrUnauthorizedScope, nil)
	}
	var grant store.GrantRow
	foundGrant := false
	for _, candidate := range chain {
		if candidate.GrantID == grantID {
			grant = candidate
			foundGrant = true
			break
		}
	}
	if !foundGrant {
		return store.GrantRow{}, nil, gateway.NewError(gateway.ErrUnauthorizedScope, nil)
	}
	allowedOps, err := store.JSONStringSlice(grant.AllowedOpsJSON)
	if err != nil {
		return store.GrantRow{}, nil, gateway.NewError(gateway.ErrUnauthorizedScope, nil)
	}
	return grant, allowedOps, nil
}

func checkTaintedEgress(tainted bool, grant store.GrantRow, endpoint provider.Endpoint) error {
	if !tainted {
		return nil
	}
	netDomains, err := store.JSONStringSlice(grant.NetDomainsJSON)
	if err != nil {
		return gateway.NewError(gateway.ErrTaintedEgress, nil)
	}
	if len(netDomains) != 0 {
		return gateway.NewError(gateway.ErrTaintedEgress, nil)
	}
	if endpoint.DataTier == "public_only" || !endpoint.Enabled {
		return gateway.NewError(gateway.ErrTaintedEgress, nil)
	}
	return nil
}

func decodeModelSpec(raw json.RawMessage) (provider.ModelSpec, error) {
	if len(raw) == 0 {
		return provider.ModelSpec{}, provider.ErrInvalidModelSpec
	}
	decoder := json.NewDecoder(strings.NewReader(string(raw)))
	decoder.UseNumber()
	var spec provider.ModelSpec
	if err := decoder.Decode(&spec); err != nil {
		return provider.ModelSpec{}, err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return provider.ModelSpec{}, err
	}
	return spec, nil
}

func findEndpoint(ctx context.Context, q store.Querier, endpointID string) (provider.Endpoint, error) {
	rows, err := store.ListEndpoints(ctx, q)
	if err != nil {
		return provider.Endpoint{}, err
	}
	for _, row := range rows {
		if row.EndpointID == endpointID {
			return provider.Endpoint{EndpointID: row.EndpointID, WireProtocol: row.WireProtocol, BaseURL: row.BaseURL, DataTier: row.DataTier, SecretRef: row.SecretRef, Enabled: row.Enabled == 1}, nil
		}
	}
	return provider.Endpoint{}, nil
}

func loadPreset(ctx context.Context, q store.Querier, presetID string) (string, []provider.Tool, error) {
	rows, err := store.ListPresets(ctx, q)
	if err != nil {
		return "", nil, err
	}
	for _, row := range rows {
		if row.PresetID != presetID {
			continue
		}
		tools := preset.ToolDefs()
		if strings.TrimSpace(row.ToolDefsJSON) != "" && strings.TrimSpace(row.ToolDefsJSON) != "[]" && strings.TrimSpace(row.ToolDefsJSON) != "null" {
			var configured []provider.Tool
			if err := json.Unmarshal([]byte(row.ToolDefsJSON), &configured); err != nil {
				return "", nil, err
			}
			if len(configured) != 0 {
				tools = configured
			}
		}
		return row.SystemPrompt, tools, nil
	}
	return "", nil, fmt.Errorf("preset %q not found", presetID)
}

func contextMessages(rows []store.ContextEventRow) []provider.Message {
	out := make([]provider.Message, 0, len(rows))
	for _, row := range rows {
		message := provider.Message{Content: ""}
		switch row.Role {
		case "assistant":
			message.Role = "assistant"
		case "tool":
			message.Role = "tool"
		case "system_summary":
			message.Role = "system"
		default:
			message.Role = "user"
		}
		var blocks []gateway.ContentBlock
		if err := json.Unmarshal([]byte(row.CanonicalBlocksJSON), &blocks); err != nil {
			continue
		}
		var text strings.Builder
		for _, block := range blocks {
			switch block.Kind {
			case "text":
				if text.Len() > 0 {
					text.WriteByte('\n')
				}
				text.WriteString(block.Text)
			case "tool_call":
				message.ToolCalls = append(message.ToolCalls, provider.ToolCall{ID: block.CallID, Type: "function", Function: provider.ToolCallFunction{Name: block.Name, Arguments: block.ArgsJSON}})
				message.Name = block.Name
				message.ToolCallID = block.CallID
			case "tool_result":
				message.Role = "tool"
				message.Name = block.Name
				message.ToolCallID = block.CallID
				if text.Len() > 0 {
					text.WriteByte('\n')
				}
				text.WriteString(block.OutputRef)
			}
		}
		message.Content = text.String()
		out = append(out, message)
	}
	return out
}

type sendClaim struct {
	ReservationID string
	Status        string
	Existing      bool
}

func (b *storeBackend) claimContextSend(ctx context.Context, p gateway.SendParams, prepared provider.Prepared, expectedSeq int64) (sendClaim, error) {
	digest := sha256.Sum256([]byte(p.ContextID + "\x00" + p.IdempotencyKey))
	reservationID := "rsv_" + hex.EncodeToString(digest[:16])
	tx, err := b.sql.BeginTx(ctx)
	if err != nil {
		return sendClaim{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	defer func() { _ = tx.Rollback() }()

	var storedPayload, storedStatus, storedReservation string
	var storedExpected int64
	err = tx.QueryRow(ctx, `SELECT reservation_id, expected_seq, payload_jcs_sha256, status FROM context_send_reservations WHERE context_id = ? AND idempotency_key = ?`, p.ContextID, p.IdempotencyKey).Scan(&storedReservation, &storedExpected, &storedPayload, &storedStatus)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return sendClaim{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if err == nil {
		if storedExpected != expectedSeq || storedPayload != prepared.PayloadSHA256 {
			return sendClaim{}, gateway.NewError(gateway.ErrIdempotencyPayloadMismatch, nil)
		}
		if err := tx.Commit(); err != nil {
			return sendClaim{}, gateway.NewError(gateway.ErrInternal, nil)
		}
		return sendClaim{ReservationID: storedReservation, Status: storedStatus, Existing: true}, nil
	}

	var currentSeq int64
	var archived int
	var waitState string
	err = tx.QueryRow(ctx, `SELECT current_seq, archived FROM context_streams WHERE context_id = ?`, p.ContextID).Scan(&currentSeq, &archived)
	if err != nil {
		return sendClaim{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if archived != 0 {
		return sendClaim{}, gateway.NewError(gateway.ErrArchivedContext, nil)
	}
	if currentSeq != expectedSeq {
		return sendClaim{}, gateway.NewError(gateway.ErrSeqBlocked, map[string]any{"expected_seq": expectedSeq, "current_seq": currentSeq})
	}

	_ = tx.QueryRow(ctx, `SELECT wait_state FROM sessions WHERE active_context_id = ? ORDER BY session_id LIMIT 1`, p.ContextID).Scan(&waitState)
	if waitState != "" && waitState != "Ready" {
		return sendClaim{}, gateway.NewError(gateway.ErrSeqBlocked, map[string]any{"wait_state": waitState})
	}

	var blockingStatus string
	err = tx.QueryRow(ctx, `SELECT status FROM context_send_reservations WHERE context_id = ? AND expected_seq = ? AND status IN ('IN_FLIGHT','COMMITTED','UNKNOWN_INTERRUPTED') ORDER BY created_at_ms LIMIT 1`, p.ContextID, expectedSeq).Scan(&blockingStatus)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return sendClaim{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if err == nil {
		return sendClaim{}, gateway.NewError(gateway.ErrSeqBlocked, map[string]any{"blocking_status": blockingStatus})
	}

	now := time.Now().UnixMilli()
	_, err = tx.Exec(ctx, `INSERT INTO context_send_reservations (reservation_id, context_id, expected_seq, idempotency_key, payload_jcs_sha256, principal_id, endpoint_id, status, created_at_ms, expires_at_ms) VALUES (?, ?, ?, ?, ?, 'agent', ?, 'IN_FLIGHT', ?, ?)`, reservationID, p.ContextID, expectedSeq, p.IdempotencyKey, prepared.PayloadSHA256, prepared.Endpoint.EndpointID, now, now+sendReservationTTL.Milliseconds())
	if err != nil {
		return sendClaim{}, gateway.NewError(gateway.ErrSeqBlocked, map[string]any{"reason": err.Error()})
	}
	_, err = tx.Exec(ctx, `UPDATE sessions SET wait_state = 'WaitingTool' WHERE active_context_id = ?`, p.ContextID)
	if err != nil {
		return sendClaim{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	if err := tx.Commit(); err != nil {
		return sendClaim{}, gateway.NewError(gateway.ErrInternal, nil)
	}
	return sendClaim{ReservationID: reservationID}, nil
}

func (b *storeBackend) commitAssistantAndReservation(ctx context.Context, p gateway.SendParams, prepared provider.Prepared, response provider.ChatResponse, reservationID string, expectedSeq int64, sessionID string, endpoint provider.Endpoint) error {
	blocks := make([]gateway.ContentBlock, 0, 1+len(response.ToolCalls))
	if response.Content != "" {
		blocks = append(blocks, gateway.ContentBlock{Kind: "text", Text: response.Content})
	}
	for _, call := range response.ToolCalls {
		name := call.Function.Name
		args := call.Function.Arguments
		if len(args) == 0 {
			args = json.RawMessage(`{}`)
		}
		blocks = append(blocks, gateway.ContentBlock{Kind: "tool_call", CallID: call.ID, Name: name, ArgsJSON: args})
	}
	blocksJSON, err := json.Marshal(blocks)
	if err != nil {
		return err
	}
	modelJSON, err := provider.MarshalCanonical(prepared.ModelSpec)
	if err != nil {
		return err
	}
	opaqueJSON := []byte("[]")
	if response.Thinking != "" {
		opaqueJSON, err = json.Marshal([]map[string]string{{"kind": "provider_thinking", "text": response.Thinking}})
		if err != nil {
			return err
		}
	}
	originTag := endpoint.EndpointID + ":custom_adapter:" + prepared.ModelSpec.ModelID
	now := time.Now().UnixMilli()

	tx, err := b.sql.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	var currentSeq int64
	if err := tx.QueryRow(ctx, `SELECT current_seq FROM context_streams WHERE context_id = ? AND archived = 0`, p.ContextID).Scan(&currentSeq); err != nil {
		return err
	}
	if currentSeq != expectedSeq {
		return fmt.Errorf("context changed before assistant commit")
	}
	_, err = tx.Exec(ctx, `INSERT INTO context_events (context_id, seq, writer_principal, role, canonical_blocks_json, opaque_origin_tag, model_spec_json, provider_opaque_blocks_json, call_id, idempotency_key, hlc_wall_ms, hlc_counter) VALUES (?, ?, 'ollama', 'assistant', ?, ?, ?, ?, NULL, ?, ?, 0)`, p.ContextID, expectedSeq+1, string(blocksJSON), originTag, string(modelJSON), string(opaqueJSON), p.IdempotencyKey, now)
	if err != nil {
		return err
	}
	result, err := tx.Exec(ctx, `UPDATE context_streams SET current_seq = current_seq + 1 WHERE context_id = ? AND current_seq = ?`, p.ContextID, expectedSeq)
	if err != nil {
		return err
	}
	if rows, err := result.RowsAffected(); err != nil || rows != 1 {
		return fmt.Errorf("context append lost update")
	}
	result, err = tx.Exec(ctx, `UPDATE context_send_reservations SET status = 'COMMITTED', expires_at_ms = ? WHERE reservation_id = ? AND status = 'IN_FLIGHT'`, now+sendReservationTTL.Milliseconds(), reservationID)
	if err != nil {
		return err
	}
	if rows, err := result.RowsAffected(); err != nil || rows != 1 {
		return fmt.Errorf("reservation lost update")
	}
	if _, err := tx.Exec(ctx, `UPDATE sessions SET wait_state = 'Ready' WHERE session_id = ?`, sessionID); err != nil {
		return err
	}
	return tx.Commit()
}

func (b *storeBackend) finishContextSend(ctx context.Context, reservationID, status, sessionID string) error {
	tx, err := b.sql.BeginTx(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(ctx, `UPDATE context_send_reservations SET status = ? WHERE reservation_id = ? AND status = 'IN_FLIGHT'`, status, reservationID); err != nil {
		return err
	}
	waitState := "Ready"
	if status == "UNKNOWN_INTERRUPTED" {
		waitState = "WaitingHuman"
	}
	if _, err := tx.Exec(ctx, `UPDATE sessions SET wait_state = ? WHERE session_id = ?`, waitState, sessionID); err != nil {
		return err
	}
	return tx.Commit()
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func int64Ptr(value int64) *int64 { return &value }
