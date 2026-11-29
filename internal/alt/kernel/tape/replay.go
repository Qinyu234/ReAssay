package tape

import (
	"encoding/json"
	"errors"

	"reassay/internal/alt/kernel/id"
	"reassay/internal/alt/kernel/journal"
)

func reduceTape(state tapeProjection, record journal.Record) (tapeProjection, error) {
	if record.AggregateType != sessionAggregate {
		return state, nil
	}
	if !id.IsValid(record.AggregateID, "ses") {
		return state, errors.New("session: invalid identity")
	}
	var payload eventPayload
	if err := json.Unmarshal(record.Payload, &payload); err != nil {
		return state, errors.New("session: invalid event payload")
	}
	if payload.ID == "" || payload.Seq == 0 {
		return state, errors.New("session: event identity is required")
	}
	next := tapeProjection{Sessions: make(map[string]*tapeState, len(state.Sessions)+1), Order: state.Order}
	for sessionID, session := range state.Sessions {
		next.Sessions[sessionID] = session
	}
	current, exists := next.Sessions[record.AggregateID]
	if !exists {
		if record.Kind != createdKind || payload.Seq != 1 || payload.Title == "" {
			return state, errors.New("session: first event must be creation")
		}
		current = &tapeState{Session: Session{ID: record.AggregateID, Title: payload.Title, ProjectID: payload.ProjectID, WorkspaceID: payload.WorkspaceID, ParentID: payload.ParentID, LineageKind: payload.LineageKind, LineageSeq: payload.LineageSeq, State: StateActive, NextSeq: 1, CreatedAt: record.Timestamp}, Events: []Event{}, EventIDs: make(map[string]struct{}), Turns: make(map[string]Turn), TurnIDs: make(map[string]struct{}), Keys: make(map[string]string)}
		next.Sessions[record.AggregateID] = current
		next.Order = append(append([]string(nil), state.Order...), record.AggregateID)
	} else {
		current = copyTapeForAppend(current)
		next.Sessions[record.AggregateID] = current
	}
	if payload.Seq != current.Session.NextSeq {
		return state, errors.New("session: sequence gap")
	}
	if _, exists := current.EventIDs[payload.ID]; exists {
		return state, errors.New("session: duplicate event identity")
	}
	event := Event{ID: payload.ID, SessionID: record.AggregateID, Seq: payload.Seq, TurnID: payload.TurnID, Kind: record.Kind, Timestamp: record.Timestamp, Payload: append(json.RawMessage(nil), record.Payload...)}
	if err := applyEvent(current, event, payload); err != nil {
		return state, err
	}
	current.Events = append(current.Events, event)
	current.EventIDs[event.ID] = struct{}{}
	current.Session.NextSeq = event.Seq + 1
	return next, nil
}

func applyEvent(state *tapeState, event Event, payload eventPayload) error {
	switch event.Kind {
	case createdKind:
		if event.Seq != 1 || payload.Title == "" || state.Session.State != StateActive {
			return errors.New("session: invalid creation")
		}
	case archivedKind:
		if state.Session.State != StateActive || hasActiveTurn(state) {
			return errors.New("session: invalid archive transition")
		}
		state.Session.State = StateArchived
		timestamp := event.Timestamp
		state.Session.ArchivedAt = &timestamp
	case purgedKind:
		if state.Session.State == StatePurged {
			return errors.New("session: invalid purge transition")
		}
		state.Session.State = StatePurged
	case userMessageKind, assistantMessageKind, noteKind, contextKind:
		if payload.Content == "" || len(payload.Content) > maxContentBytes {
			return errors.New("session: invalid message content")
		}
		if event.TurnID != "" && event.Kind != userMessageKind {
			if _, exists := state.TurnIDs[event.TurnID]; !exists {
				return errors.New("session: unknown turn reference")
			}
		}
	case turnStartedKind:
		if payload.TurnID == "" || payload.KeyHash == "" || payload.RequestHash == "" || payload.BoundarySeq != event.Seq || payload.ConfigurationID == "" || payload.ConfigurationRevision < 1 || state.Session.State != StateActive || hasActiveTurn(state) {
			return errors.New("session: invalid turn start")
		}
		if !id.IsValid(payload.TurnID, "turn") {
			return errors.New("session: invalid turn identity")
		}
		if _, exists := state.Keys[payload.KeyHash]; exists {
			return errors.New("session: duplicate idempotency key")
		}
		turn := Turn{ID: payload.TurnID, SessionID: event.SessionID, IdempotencyKeyHash: payload.KeyHash, RequestHash: payload.RequestHash, BoundarySeq: payload.BoundarySeq, ConfigurationID: payload.ConfigurationID, ConfigurationRevision: payload.ConfigurationRevision, WorkspaceID: payload.WorkspaceID, Status: StatusRunning, StartedAt: event.Timestamp}
		state.Turns[turn.ID] = turn
		state.TurnIDs[turn.ID] = struct{}{}
		state.Keys[turn.IdempotencyKeyHash] = turn.ID
	case turnSentKind, turnReceivedKind:
		if payload.TurnID == "" || payload.Outcome == "" {
			return errors.New("session: invalid delivery evidence")
		}
		if _, exists := state.Turns[payload.TurnID]; !exists {
			return errors.New("session: unknown turn")
		}
	case turnRespondedKind:
		if payload.TurnID == "" || payload.Outcome != "responded" {
			return errors.New("session: invalid response evidence")
		}
		turn, exists := state.Turns[payload.TurnID]
		if !exists || turn.Status != StatusRunning {
			return errors.New("session: invalid response transition")
		}
		turn.Status = StatusResponded
		timestamp := event.Timestamp
		turn.FinishedAt = &timestamp
		state.Turns[turn.ID] = turn
	case turnFailedKind:
		if payload.TurnID == "" || payload.Stage == "" || payload.Outcome == "" || payload.Code == "" || payload.Message == "" {
			return errors.New("session: invalid failure evidence")
		}
		turn, exists := state.Turns[payload.TurnID]
		if !exists || turn.Status != StatusRunning {
			return errors.New("session: invalid failure transition")
		}
		if payload.Outcome == "delivery_unknown" {
			turn.Status = StatusDeliveryUnknown
		} else {
			turn.Status = StatusFailed
		}
		timestamp := event.Timestamp
		turn.FinishedAt = &timestamp
		turn.Failure = &Failure{Stage: payload.Stage, Outcome: payload.Outcome, Code: payload.Code, Message: payload.Message}
		state.Turns[turn.ID] = turn
	case toolCallKind:
		if payload.TurnID == "" || payload.ToolCallID == "" || payload.Name == "" {
			return errors.New("session: invalid tool call")
		}
		if _, exists := state.Turns[payload.TurnID]; !exists {
			return errors.New("session: unknown tool turn")
		}
	case toolResultKind, workspaceOperationKind:
		if payload.TurnID == "" || payload.ToolCallID == "" && event.Kind == toolResultKind || payload.Content == "" && event.Kind == toolResultKind {
			return errors.New("session: invalid tool result")
		}
		if event.Kind == workspaceOperationKind && payload.OperationID == "" {
			return errors.New("session: invalid operation reference")
		}
		if _, exists := state.Turns[payload.TurnID]; !exists {
			return errors.New("session: unknown tool turn")
		}
	default:
		return errors.New("session: unknown event kind")
	}
	return nil
}

func hasActiveTurn(state *tapeState) bool {
	for _, turn := range state.Turns {
		if turn.Status == StatusRunning {
			return true
		}
	}
	return false
}

func copyTapeForAppend(state *tapeState) *tapeState {
	if state == nil {
		return nil
	}
	next := &tapeState{Session: cloneSession(state.Session), Events: state.Events, EventIDs: make(map[string]struct{}, len(state.EventIDs)+1), Turns: make(map[string]Turn, len(state.Turns)), TurnIDs: make(map[string]struct{}, len(state.TurnIDs)), Keys: make(map[string]string, len(state.Keys))}
	for key := range state.EventIDs {
		next.EventIDs[key] = struct{}{}
	}
	for key, turn := range state.Turns {
		next.Turns[key] = cloneTurn(turn)
	}
	for key := range state.TurnIDs {
		next.TurnIDs[key] = struct{}{}
	}
	for key, value := range state.Keys {
		next.Keys[key] = value
	}
	return next
}

func cloneSession(session Session) Session {
	if session.ArchivedAt != nil {
		timestamp := *session.ArchivedAt
		session.ArchivedAt = &timestamp
	}
	return session
}

func cloneEvent(event Event) Event {
	event.Payload = append(json.RawMessage(nil), event.Payload...)
	return event
}

func cloneTurn(turn Turn) Turn {
	if turn.FinishedAt != nil {
		timestamp := *turn.FinishedAt
		turn.FinishedAt = &timestamp
	}
	if turn.Failure != nil {
		failure := *turn.Failure
		turn.Failure = &failure
	}
	return turn
}
