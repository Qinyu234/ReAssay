package tape

import (
	"encoding/json"
	"fmt"

	"reassay/internal/kernel/id"
	"reassay/internal/kernel/journal"
)

var knownKinds = map[string]bool{
	createdKind:            true,
	userMessageKind:        true,
	assistantMessageKind:   true,
	noteKind:               true,
	contextKind:            true,
	turnStartedKind:        true,
	turnSentKind:           true,
	turnReceivedKind:       true,
	turnRespondedKind:      true,
	turnFailedKind:         true,
	toolCallKind:           true,
	toolResultKind:         true,
	workspaceOperationKind: true,
	archivedKind:           true,
	purgedKind:             true,
}

var publicAppendKinds = map[string]bool{
	userMessageKind: true,
	noteKind:        true,
	contextKind:     true,
}

var contentKinds = map[string]bool{
	userMessageKind:      true,
	assistantMessageKind: true,
	noteKind:             true,
	contextKind:          true,
}

var turnKinds = map[string]bool{
	assistantMessageKind:   true,
	turnStartedKind:        true,
	turnSentKind:           true,
	turnReceivedKind:       true,
	turnRespondedKind:      true,
	turnFailedKind:         true,
	toolCallKind:           true,
	toolResultKind:         true,
	workspaceOperationKind: true,
}

func replayRecords(records []journal.Record) (map[string]*sessionState, map[string]*turnState, []string, error) {
	states := make(map[string]*sessionState)
	turns := make(map[string]*turnState)
	var order []string
	for _, record := range records {
		if err := applyRecord(states, turns, &order, record); err != nil {
			return nil, nil, nil, err
		}
	}
	return states, turns, order, nil
}

func applyRecord(states map[string]*sessionState, turns map[string]*turnState, order *[]string, record journal.Record) error {
	if record.AggregateType != sessionAggregate {
		return nil
	}
	if !id.IsValid(record.AggregateID, sessionIDPrefix) {
		return corruptRecord(record, "invalid session ID %q", record.AggregateID)
	}
	if err := record.Timestamp.Validate(); err != nil {
		return corruptRecord(record, "invalid timestamp: %v", err)
	}
	if !knownKinds[record.Kind] {
		return corruptRecord(record, "unknown event kind %q", record.Kind)
	}
	payload, err := decodePayload(record)
	if err != nil {
		return err
	}
	state, exists := states[record.AggregateID]
	if record.Kind == createdKind {
		if exists {
			return corruptRecord(record, "duplicate session")
		}
		if *payload.Seq != 1 {
			return corruptRecord(record, "created sequence must be 1")
		}
		if payload.Title == nil || !validTitle(*payload.Title) {
			return corruptRecord(record, "tape.created requires a valid title")
		}
		if payload.ProjectID != nil && !id.IsValid(*payload.ProjectID, projectIDPrefix) {
			return corruptRecord(record, "invalid project reference")
		}
		if payload.WorkspaceID != nil && !id.IsValid(*payload.WorkspaceID, workspaceIDPrefix) {
			return corruptRecord(record, "invalid workspace reference")
		}
		state = &sessionState{
			session: Session{
				ID:          record.AggregateID,
				Title:       *payload.Title,
				ProjectID:   valueOrEmpty(payload.ProjectID),
				WorkspaceID: valueOrEmpty(payload.WorkspaceID),
				State:       StateActive,
				NextSeq:     1,
				CreatedAt:   record.Timestamp,
				ParentID:    valueOrEmpty(payload.ParentID),
				LineageKind: valueOrEmpty(payload.LineageKind),
				LineageSeq:  valueOrInt(payload.LineageSeq),
			},
			events:   []Event{},
			eventIDs: make(map[string]struct{}),
			turnIDs:  make(map[string]struct{}),
		}
		states[record.AggregateID] = state
		*order = append(*order, record.AggregateID)
	} else {
		if !exists {
			return corruptRecord(record, "event before tape.created")
		}
		if state.session.State == StateArchived || state.session.State == StatePurged {
			return corruptRecord(record, "event after a terminal session state")
		}
		if *payload.Seq != state.session.NextSeq {
			return corruptRecord(record, "expected sequence %d, got %d", state.session.NextSeq, *payload.Seq)
		}
		if _, duplicate := state.eventIDs[*payload.ID]; duplicate {
			return corruptRecord(record, "duplicate event ID %s", *payload.ID)
		}
	}
	if contentKinds[record.Kind] && (payload.Content == nil || !validContent(*payload.Content)) {
		return corruptRecord(record, "event requires nonempty content within the size limit")
	}
	if turnKinds[record.Kind] && payload.TurnID == nil {
		return corruptRecord(record, "%s requires a turn reference", record.Kind)
	}
	if payload.TurnID != nil {
		if !id.IsValid(*payload.TurnID, turnIDPrefix) {
			return corruptRecord(record, "invalid turn ID %q", *payload.TurnID)
		}
		if record.Kind == turnStartedKind {
			if _, exists := state.turnIDs[*payload.TurnID]; exists {
				return corruptRecord(record, "duplicate turn ID %s", *payload.TurnID)
			}
			state.turnIDs[*payload.TurnID] = struct{}{}
		} else if _, ok := state.turnIDs[*payload.TurnID]; !ok {
			return corruptRecord(record, "unknown turn reference %s", *payload.TurnID)
		}
	}
	event := Event{
		ID:        *payload.ID,
		SessionID: record.AggregateID,
		Seq:       *payload.Seq,
		TurnID:    valueOrEmpty(payload.TurnID),
		Kind:      record.Kind,
		Timestamp: record.Timestamp,
		Payload:   append(json.RawMessage(nil), record.Payload...),
	}
	if err := applyTurnEvidence(turns, record, payload); err != nil {
		return err
	}
	state.events = append(state.events, event)
	state.eventIDs[event.ID] = struct{}{}
	state.session.NextSeq = *payload.Seq + 1
	if record.Kind == archivedKind {
		state.session.State = StateArchived
		archivedAt := record.Timestamp
		state.session.ArchivedAt = &archivedAt
	}
	if record.Kind == purgedKind {
		if payload.Receipt == nil || !validPurgeReceipt(*payload.Receipt) {
			return corruptRecord(record, "session.purged requires a verified break-glass receipt")
		}
		state.session.State = StatePurged
	}
	return nil
}

func (s *Service) commit(record journal.Record) (Event, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	state, ok := s.sessions[record.AggregateID]
	if !ok {
		return Event{}, fmt.Errorf("%w: session %s", ErrNotFound, record.AggregateID)
	}
	before := len(state.events)
	states := make(map[string]*sessionState, len(s.sessions))
	for key, value := range s.sessions {
		states[key] = value
	}
	turns := cloneTurnStates(s.turns)
	var order []string
	if err := applyRecord(states, turns, &order, record); err != nil {
		return Event{}, err
	}
	s.sessions = states
	s.turns = turns
	s.order = append(s.order, order...)
	updated := states[record.AggregateID]
	if len(updated.events) <= before {
		return Event{}, fmt.Errorf("%w: event was not folded", journal.ErrCorrupt)
	}
	return cloneEvent(updated.events[len(updated.events)-1]), nil
}
