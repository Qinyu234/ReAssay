package modelserver

import (
	"fmt"

	"reassay/store"
)

func summarizeSession(session *store.Session) SessionSummary {
	return SessionSummary{
		ID: session.ID(), Project: session.Header.Project, Cwd: session.Header.Cwd,
		Provider: session.Header.Provider, Model: session.Header.Model,
		CreatedAt: session.Header.CreatedAt, Events: len(session.Events), Killed: session.Killed(),
	}
}

func viewSession(session *store.Session) SessionView {
	records := make([]SessionEvent, 0, len(session.Events))
	for _, event := range session.Events {
		records = append(records, fromStoreEvent(event))
	}
	return SessionView{SessionSummary: summarizeSession(session), Records: records}
}

func fromStoreEvent(event store.Event) SessionEvent {
	out := SessionEvent{
		ID: event.ID, Type: event.Type, Dir: event.Dir, Role: event.Role, Content: event.Content,
		ToolCallID: event.ToolCallID, FsSeq: event.FsSeq, FsGroup: event.FsGroup,
		ContextDigest: event.ContextDigest, PrefixDigest: event.PrefixDigest,
		UserID: event.UserID, BaseSeq: event.BaseSeq, RequestDigest: event.RequestDigest,
	}
	for _, call := range event.ToolCalls {
		out.ToolCalls = append(out.ToolCalls, ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments})
	}
	if event.Read != nil {
		out.Read = &ReadReceipt{
			Path: event.Read.Path, Digest: event.Read.Digest, Bytes: event.Read.Bytes,
			Lines: event.Read.Lines, Offset: event.Read.Offset, Limit: event.Read.Limit,
			Via: event.Read.Via, Call: event.Read.Call, Dir: event.Read.Dir,
		}
	}
	if event.Input != 0 || event.Output != 0 || event.Cached != 0 || event.CacheWrite != 0 || event.Reasoning != 0 {
		out.Usage = &Usage{Input: event.Input, Output: event.Output, CacheRead: event.Cached, CacheWrite: event.CacheWrite, Reasoning: event.Reasoning}
	}
	return out
}

func sessionMessages(session *store.Session) []Message {
	out := make([]Message, 0, len(session.Events))
	for _, event := range session.Events {
		if event.Type != "message" {
			continue
		}
		message := Message{Role: event.Role, Text: event.Content, ToolCallID: event.ToolCallID}
		for _, call := range event.ToolCalls {
			message.ToolCalls = append(message.ToolCalls, ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments})
		}
		out = append(out, message)
	}
	return out
}

func sameEvent(left, right store.Event) bool {
	return left.Type == right.Type && left.Dir == right.Dir && left.Role == right.Role &&
		left.Content == right.Content && left.ToolCallID == right.ToolCallID &&
		left.FsSeq == right.FsSeq && left.FsGroup == right.FsGroup &&
		left.ContextDigest == right.ContextDigest && left.PrefixDigest == right.PrefixDigest
}

func assistantEvent(requestID string, response ChatResponse) store.Event {
	calls := make([]store.ToolCall, 0, len(response.ToolCalls))
	for _, call := range response.ToolCalls {
		calls = append(calls, store.ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments})
	}
	return store.Event{
		ID: requestID, Type: "message", Dir: "in", Role: "assistant", Content: response.Text,
		ToolCalls: calls, Ms: response.Ms, TTFTMs: response.TTFTMs,
		Input: response.Usage.Input, Cached: response.Usage.CacheRead,
		CacheWrite: response.Usage.CacheWrite, Output: response.Usage.Output,
		Reasoning: response.Usage.Reasoning,
	}
}

func appendAssistantOnce(st *store.Store, id, requestID string, response ChatResponse) error {
	session, err := st.Load(id)
	if err != nil {
		return err
	}
	event := assistantEvent(requestID, response)
	for _, existing := range session.Events {
		if existing.ID == requestID && existing.Type == "message" && existing.Role == "assistant" {
			if !sameAssistant(existing, event) {
				return fmt.Errorf("assistant replay content differs for request %s", requestID)
			}
			return nil
		}
	}
	return st.Append(session, event)
}

func sameAssistant(left, right store.Event) bool {
	return left.Content == right.Content && left.ToolCallID == right.ToolCallID &&
		len(left.ToolCalls) == len(right.ToolCalls)
}
