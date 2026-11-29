package tape

import (
	"context"
	"encoding/json"
	"fmt"
	"unicode"
	"unicode/utf8"

	"reassay/internal/kernel/access"
	"reassay/internal/kernel/id"
)

func (s *Service) Read(ctx context.Context, caller access.Caller, sessionID string, in EventRange) (SessionView, error) {
	if err := authorizeRead(caller, sessionID); err != nil {
		return SessionView{}, err
	}
	if err := ctx.Err(); err != nil {
		return SessionView{}, err
	}
	if !id.IsValid(sessionID, sessionIDPrefix) {
		return SessionView{}, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	state, ok := s.sessions[sessionID]
	if !ok {
		return SessionView{}, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	limit := normalizeLimit(in.Limit, defaultReadLimit, maxReadLimit)
	events := make([]Event, 0, limit)
	for _, event := range state.events {
		if event.Seq <= in.After {
			continue
		}
		events = append(events, cloneEvent(event))
		if len(events) == limit {
			break
		}
	}
	return SessionView{Session: cloneSession(state.session), Events: events}, nil
}

func (s *Service) Grep(ctx context.Context, caller access.Caller, sessionID, query string, limit int) ([]Match, error) {
	if err := authorizeRead(caller, sessionID); err != nil {
		return nil, err
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if !id.IsValid(sessionID, sessionIDPrefix) {
		return nil, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	if size := utf8.RuneCountInString(query); size < 1 || size > maxQueryRunes {
		return nil, fmt.Errorf("%w: query must contain 1..%d characters", ErrInvalidInput, maxQueryRunes)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	state, ok := s.sessions[sessionID]
	if !ok {
		return nil, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	needle := foldRunes([]rune(query))
	limit = normalizeLimit(limit, defaultGrepLimit, maxGrepLimit)
	matches := make([]Match, 0, limit)
	for _, event := range state.events {
		content := eventContent(event)
		if content == "" {
			continue
		}
		runes := []rune(content)
		position := indexFolded(foldRunes(runes), needle)
		if position < 0 {
			continue
		}
		matches = append(matches, Match{Event: cloneEvent(event), Excerpt: makeExcerpt(runes, position, len(needle))})
		if len(matches) == limit {
			break
		}
	}
	return matches, nil
}

func normalizeLimit(limit, fallback, maximum int) int {
	if limit <= 0 {
		return fallback
	}
	if limit > maximum {
		return maximum
	}
	return limit
}

func eventContent(event Event) string {
	if len(event.Payload) == 0 {
		return ""
	}
	var payload eventPayload
	if err := json.Unmarshal(event.Payload, &payload); err != nil {
		return ""
	}
	return valueOrEmpty(payload.Content)
}

func foldRunes(in []rune) []rune {
	out := make([]rune, len(in))
	for index, value := range in {
		out[index] = unicode.ToLower(value)
	}
	return out
}

func indexFolded(haystack, needle []rune) int {
	if len(needle) == 0 || len(needle) > len(haystack) {
		return -1
	}
	for start := 0; start+len(needle) <= len(haystack); start++ {
		matched := true
		for offset, value := range needle {
			if haystack[start+offset] != value {
				matched = false
				break
			}
		}
		if matched {
			return start
		}
	}
	return -1
}

func makeExcerpt(runes []rune, position, matchRunes int) string {
	start := position - excerptRunes/2
	if start < 0 {
		start = 0
	}
	end := start + excerptRunes
	if end > len(runes) {
		end = len(runes)
	}
	if matchRunes <= excerptRunes && position+matchRunes > end {
		end = position + matchRunes
		if end > len(runes) {
			end = len(runes)
		}
		start = end - excerptRunes
		if start < 0 {
			start = 0
		}
	}
	return string(runes[start:end])
}

func cloneSession(in Session) Session {
	if in.ArchivedAt != nil {
		archivedAt := *in.ArchivedAt
		in.ArchivedAt = &archivedAt
	}
	return in
}

func cloneEvent(in Event) Event {
	in.Payload = append(json.RawMessage(nil), in.Payload...)
	return in
}

func cloneView(in SessionView) SessionView {
	in.Session = cloneSession(in.Session)
	events := make([]Event, len(in.Events))
	for index, event := range in.Events {
		events[index] = cloneEvent(event)
	}
	in.Events = events
	return in
}

func cloneMatch(in Match) Match {
	in.Event = cloneEvent(in.Event)
	return in
}

func cloneTurn(in Turn) Turn {
	if in.FinishedAt != nil {
		finishedAt := *in.FinishedAt
		in.FinishedAt = &finishedAt
	}
	if in.Failure != nil {
		failure := *in.Failure
		in.Failure = &failure
	}
	return in
}
