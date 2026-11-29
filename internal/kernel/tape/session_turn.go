package tape

import (
	"context"
	"fmt"

	"reassay/internal/kernel/id"
	"reassay/internal/kernel/journal"
)

func applyTurnEvidence(turns map[string]*turnState, record journal.Record, p eventPayload) error {
	if p.TurnID == nil {
		return nil
	}
	turnID := *p.TurnID
	if state, exists := turns[turnID]; exists && state.turn.Status != StatusRunning &&
		record.Kind != turnStartedKind && record.Kind != turnRespondedKind && record.Kind != turnFailedKind {
		return corruptRecord(record, "%s after terminal event for turn %s", record.Kind, turnID)
	}
	switch record.Kind {
	case turnStartedKind:
		if _, exists := turns[turnID]; exists {
			return corruptRecord(record, "duplicate turn ID %s", turnID)
		}
		turns[turnID] = &turnState{
			turn: Turn{
				ID:                    turnID,
				SessionID:             record.AggregateID,
				IdempotencyKeyHash:    *p.KeyHash,
				RequestHash:           *p.RequestHash,
				BoundarySeq:           *p.BoundarySeq,
				ConfigurationID:       *p.ConfigID,
				ConfigurationRevision: *p.ConfigRev,
				WorkspaceID:           valueOrEmpty(p.WorkspaceID),
				Status:                StatusRunning,
				StartedAt:             record.Timestamp,
			},
			keyHash:     *p.KeyHash,
			requestHash: *p.RequestHash,
			active:      true,
		}
	case turnRespondedKind, turnFailedKind:
		state, exists := turns[turnID]
		if !exists {
			return corruptRecord(record, "unknown turn reference %s", turnID)
		}
		if state.turn.Status != StatusRunning {
			return corruptRecord(record, "second terminal event for turn %s", turnID)
		}
		finishedAt := record.Timestamp
		state.turn.FinishedAt = &finishedAt
		state.active = false
		if record.Kind == turnRespondedKind {
			state.turn.Status = StatusResponded
			return nil
		}
		outcome := *p.Outcome
		if outcome == outcomeDeliveryUnknown {
			state.turn.Status = StatusDeliveryUnknown
		} else {
			state.turn.Status = StatusFailed
		}
		failure := Failure{Stage: *p.Stage, Outcome: outcome, Code: *p.Code, Message: *p.Message}
		state.turn.Failure = &failure
	}
	return nil
}

func cloneTurnStates(in map[string]*turnState) map[string]*turnState {
	out := make(map[string]*turnState, len(in))
	for key, value := range in {
		clone := *value
		clone.turn = cloneTurn(value.turn)
		out[key] = &clone
	}
	return out
}

func findTurnByKeyHash(turns map[string]*turnState, keyHash string) *turnState {
	for _, state := range turns {
		if state.keyHash == keyHash {
			return state
		}
	}
	return nil
}

func findActiveTurn(turns map[string]*turnState, sessionID string) *turnState {
	for _, state := range turns {
		if state.active && state.turn.SessionID == sessionID {
			return state
		}
	}
	return nil
}

func (s *Service) appendSessionEvent(ctx context.Context, sessionID, kind, turnID string, fill func(*eventPayload, uint64)) (Event, error) {
	lock, ok := s.sessionLock(sessionID)
	if !ok {
		return Event{}, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	lock.Lock()
	defer lock.Unlock()
	return s.appendSessionEventLocked(ctx, sessionID, kind, turnID, fill)
}

func (s *Service) appendSessionEventLocked(ctx context.Context, sessionID, kind, turnID string, fill func(*eventPayload, uint64)) (Event, error) {
	s.mu.RLock()
	state, ok := s.sessions[sessionID]
	s.mu.RUnlock()
	if !ok {
		return Event{}, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	eventID, err := id.New(eventIDPrefix)
	if err != nil {
		return Event{}, fmt.Errorf("session: generate event ID: %w", err)
	}
	seq := state.session.NextSeq
	payload := eventPayload{ID: &eventID, Seq: &seq}
	if turnID != "" {
		payload.TurnID = &turnID
	}
	if fill != nil {
		fill(&payload, seq)
	}
	record, err := s.st.Append(ctx, kind, sessionAggregate, sessionID, payload)
	if err != nil {
		return Event{}, fmt.Errorf("session: append %s: %w", kind, err)
	}
	return s.commit(record)
}
