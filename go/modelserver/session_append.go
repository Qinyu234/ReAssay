package modelserver

import (
	"strings"

	"reassay/store"
)

func validateAppend(event AppendEventRequest) error {
	if strings.Contains(event.ID, ":") {
		return fail(errInvalid, "event id uses a reserved server namespace")
	}
	if event.Type == "message" {
		return validateMessage(event)
	}
	if event.Type == "tool" || event.Type == "skill_return" {
		return validateReturn(event)
	}
	return fail(errInvalid, "append accepts only message, tool, or skill_return events")
}

func validateMessage(event AppendEventRequest) error {
	if event.Dir != "out" || (event.Role != "user" && event.Role != "tool") {
		return fail(errInvalid, "public messages must be outbound user or tool events")
	}
	if event.Role == "tool" && event.ToolCallID == "" {
		return fail(errInvalid, "tool messages require tool_call_id")
	}
	return nil
}

func validateReturn(event AppendEventRequest) error {
	if event.Dir != "in" || strings.TrimSpace(event.Content) == "" {
		return fail(errInvalid, "return events must be inbound and carry content")
	}
	if event.Read != nil && (event.Read.Path == "" || event.Read.Via == "") {
		return fail(errInvalid, "read receipts require path and via")
	}
	return nil
}

func appendEventOnce(st *store.Store, session *store.Session, event store.Event) error {
	for _, existing := range session.Events {
		if existing.ID != event.ID {
			continue
		}
		if sameEvent(existing, event) {
			return nil
		}
		return fail(errConflict, "event id %s is already used for different content", event.ID)
	}
	return st.Append(session, event)
}
