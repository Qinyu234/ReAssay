package tape

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"reassay/internal/kernel/access"
	"reassay/internal/kernel/id"
)

const (
	StatePurged      State = "purged"
	purgedKind       = "session.purged"
	LineageRoot            = "root"
	LineageSubagent        = "subagent"
	LineageContinued       = "continued"
	maxLineageDepth        = 2
)

var ErrPurgeReceipt = errors.New("tape: a verified break-glass receipt is required")

func validLineageKind(kind string) bool {
	switch kind {
	case "", LineageRoot, LineageSubagent, LineageContinued:
		return true
	default:
		return false
	}
}

func (s *Service) validateLineage(ctx context.Context, in CreateInput) (string, int, error) {
	if in.ParentID == "" {
		if in.LineageKind != "" && in.LineageKind != LineageRoot {
			return "", 0, fmt.Errorf("%w: lineage kind requires a parent", ErrInvalidInput)
		}
		return "", 0, nil
	}
	if !id.IsValid(in.ParentID, sessionIDPrefix) {
		return "", 0, fmt.Errorf("%w: parent session %s", ErrNotFound, in.ParentID)
	}
	if !validLineageKind(in.LineageKind) {
		return "", 0, fmt.Errorf("%w: lineage kind %q", ErrInvalidInput, in.LineageKind)
	}
	s.mu.RLock()
	parent, ok := s.sessions[in.ParentID]
	s.mu.RUnlock()
	if !ok {
		return "", 0, fmt.Errorf("%w: parent session %s", ErrNotFound, in.ParentID)
	}
	if parent.session.State == StateArchived || parent.session.State == StatePurged {
		return "", 0, fmt.Errorf("%w: parent session %s is terminal", ErrArchived, in.ParentID)
	}
	depth := parent.session.LineageSeq + 1
	if depth > maxLineageDepth {
		return "", 0, fmt.Errorf("%w: lineage depth limit reached", ErrInvalidInput)
	}
	kind := in.LineageKind
	if kind == "" {
		kind = LineageSubagent
	}
	return kind, depth, nil
}

func validPurgeReceipt(receipt string) bool {
	receipt = strings.TrimSpace(receipt)
	if strings.HasPrefix(receipt, "{") {
		var decoded access.BreakGlassReceipt
		if json.Unmarshal([]byte(receipt), &decoded) != nil {
			return false
		}
		return access.VerifyReceipt(decoded) == nil
	}
	if !strings.HasPrefix(receipt, "bg_") {
		return false
	}
	return len(receipt) == 3+64
}

func (s *Service) Purge(ctx context.Context, caller access.Caller, sessionID, receipt string) error {
	if err := authorizeWrite(caller, sessionID); err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if !id.IsValid(sessionID, sessionIDPrefix) {
		return fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	if !validPurgeReceipt(receipt) {
		return ErrPurgeReceipt
	}
	lock, ok := s.sessionLock(sessionID)
	if !ok {
		return fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	lock.Lock()
	defer lock.Unlock()
	s.mu.RLock()
	state, ok := s.sessions[sessionID]
	s.mu.RUnlock()
	if !ok {
		return fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	if state.session.State == StatePurged {
		return nil
	}
	eventID, err := id.New(eventIDPrefix)
	if err != nil {
		return fmt.Errorf("tape: generate purge event ID: %w", err)
	}
	seq := state.session.NextSeq
	payload := eventPayload{ID: &eventID, Seq: &seq, Receipt: &receipt}
	record, err := s.st.Append(ctx, purgedKind, sessionAggregate, sessionID, payload)
	if err != nil {
		return fmt.Errorf("tape: append session.purged: %w", err)
	}
	_, err = s.commit(record)
	return err
}

func (s *Service) ListByProject(ctx context.Context, caller access.Caller, projectID string) ([]Session, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	sessions := make([]Session, 0, len(s.order))
	for _, sessionID := range s.order {
		state, ok := s.sessions[sessionID]
		if !ok || !caller.CanSession(sessionID, access.Read) {
			continue
		}
		if projectID != "" && state.session.ProjectID != projectID {
			continue
		}
		sessions = append(sessions, cloneSession(state.session))
	}
	return sessions, nil
}
