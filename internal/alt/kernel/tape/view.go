package tape

import (
	"context"
	"encoding/json"
	"strings"
	"unicode/utf8"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/id"
)

func (s *Service) Read(ctx context.Context, caller access.Caller, sessionID string, input EventRange) (SessionView, error) {
	if err := ctx.Err(); err != nil {
		return SessionView{}, err
	}
	if input.Limit <= 0 {
		input.Limit = defaultReadLimit
	}
	if input.Limit > maxReadLimit {
		input.Limit = maxReadLimit
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return SessionView{}, err
	}
	current, exists := state.Sessions[sessionID]
	if !exists || !id.IsValid(sessionID, "ses") {
		return SessionView{}, ErrNotFound
	}
	if !caller.Admin && !caller.CanSession(sessionID, access.Read) {
		return SessionView{}, ErrForbidden
	}
	if current.Session.State == StatePurged {
		return SessionView{}, ErrForbidden
	}
	events := make([]Event, 0, input.Limit)
	for _, event := range current.Events {
		if event.Seq <= input.After {
			continue
		}
		events = append(events, cloneEvent(event))
		if len(events) == input.Limit {
			break
		}
	}
	nextAfter := uint64(0)
	if len(events) == input.Limit {
		last := events[len(events)-1].Seq
		for _, event := range current.Events {
			if event.Seq > last {
				nextAfter = last
				break
			}
		}
	}
	return SessionView{Session: cloneSession(current.Session), Events: events, NextAfter: nextAfter}, nil
}

func (s *Service) Grep(ctx context.Context, caller access.Caller, sessionID, query string, limit int) ([]Match, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if query == "" || utf8.RuneCountInString(query) > 256 || limit < 1 {
		return nil, ErrInvalidInput
	}
	if limit > maxGrepLimit {
		limit = maxGrepLimit
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	current, exists := state.Sessions[sessionID]
	if !exists || !id.IsValid(sessionID, "ses") {
		return nil, ErrNotFound
	}
	if !caller.Admin && !caller.CanSession(sessionID, access.Read) {
		return nil, ErrForbidden
	}
	if current.Session.State == StatePurged {
		return nil, ErrForbidden
	}
	needle := strings.ToLower(query)
	matches := make([]Match, 0)
	for _, event := range current.Events {
		var payload eventPayload
		if json.Unmarshal(event.Payload, &payload) != nil {
			continue
		}
		text := strings.Join([]string{payload.Title, payload.Content, payload.Name, payload.Arguments, payload.Message, payload.Code, payload.Outcome, payload.OperationID}, " ")
		text = strings.Join(strings.Fields(text), " ")
		lowerText := strings.ToLower(text)
		byteLocation := strings.Index(lowerText, needle)
		if byteLocation < 0 {
			continue
		}
		location := utf8.RuneCountInString(lowerText[:byteLocation])
		excerpt := excerptAt(text, location, 160)
		matches = append(matches, Match{Event: cloneEvent(event), Excerpt: excerpt})
		if len(matches) == limit {
			break
		}
	}
	return matches, nil
}

func excerptAt(text string, location, maximum int) string {
	runes := []rune(text)
	start := location - maximum/3
	if start < 0 {
		start = 0
	}
	end := start + maximum
	if end > len(runes) {
		end = len(runes)
	}
	excerpt := string(runes[start:end])
	if start > 0 {
		excerpt = "..." + excerpt
	}
	if end < len(runes) {
		excerpt += "..."
	}
	return excerpt
}
