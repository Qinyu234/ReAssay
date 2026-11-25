package modelserver

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"reassay/store"
)

type ReadReceipt struct {
	Path   string `json:"path"`
	Digest string `json:"digest,omitempty"`
	Bytes  int    `json:"bytes,omitempty"`
	Lines  int    `json:"lines,omitempty"`
	Offset int    `json:"offset,omitempty"`
	Limit  int    `json:"limit,omitempty"`
	Via    string `json:"via"`
	Call   string `json:"call,omitempty"`
	Dir    bool   `json:"dir,omitempty"`
}

type SessionEvent struct {
	ID            string       `json:"id,omitempty"`
	Type          string       `json:"type,omitempty"`
	Dir           string       `json:"dir,omitempty"`
	Role          string       `json:"role,omitempty"`
	Content       string       `json:"content,omitempty"`
	ToolCalls     []ToolCall   `json:"tool_calls,omitempty"`
	ToolCallID    string       `json:"tool_call_id,omitempty"`
	FsSeq         int64        `json:"fs_seq,omitempty"`
	FsGroup       string       `json:"fs_group,omitempty"`
	ContextDigest string       `json:"context_digest,omitempty"`
	PrefixDigest  string       `json:"prefix_digest,omitempty"`
	Read          *ReadReceipt `json:"read,omitempty"`
	Usage         *Usage       `json:"usage,omitempty"`
}

type SessionSummary struct {
	ID        string `json:"id"`
	Project   string `json:"project"`
	Cwd       string `json:"cwd"`
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	CreatedAt int64  `json:"created_at"`
	Events    int    `json:"events"`
	Killed    bool   `json:"killed"`
}

type SessionView struct {
	SessionSummary
	Records []SessionEvent `json:"records"`
}

type CreateSessionRequest struct {
	Cwd      string `json:"cwd"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

type AppendSessionRequest struct {
	Events []SessionEvent `json:"events"`
}

type KillSessionRequest struct {
	Reason string `json:"reason"`
}

type SendSessionRequest struct {
	ID            string            `json:"id,omitempty"`
	Prompt        string            `json:"prompt,omitempty"`
	System        string            `json:"system"`
	Tools         []Tool            `json:"tools,omitempty"`
	MaxTokens     int               `json:"max_tokens,omitempty"`
	Temperature   *float64          `json:"temperature,omitempty"`
	Stream        bool              `json:"stream,omitempty"`
	TimeoutMs     int               `json:"timeout_ms,omitempty"`
	Configuration *ConfigurationRef `json:"configuration,omitempty"`
}

func (s *Server) lockSession(id string) func() {
	value, _ := s.sessionLocks.LoadOrStore(id, &sync.Mutex{})
	mutex := value.(*sync.Mutex)
	mutex.Lock()
	return mutex.Unlock
}

func (s *Server) handleSessionCreate(w http.ResponseWriter, r *http.Request) {
	if !s.require(w, r) {
		return
	}
	var req CreateSessionRequest
	if err := decodeSessionJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	session, err := s.sessions.Create(req.Cwd, req.Provider, req.Model)
	if err != nil {
		writeSessionError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, summarizeSession(session))
}

func (s *Server) handleSessionRead(w http.ResponseWriter, r *http.Request) {
	if !s.require(w, r) {
		return
	}
	session, err := s.sessions.Load(r.PathValue("id"))
	if err != nil {
		writeSessionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, viewSession(session))
}

func (s *Server) handleSessionSearch(w http.ResponseWriter, r *http.Request) {
	if !s.require(w, r) {
		return
	}
	query := r.URL.Query().Get("q")
	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed <= 0 {
			writeError(w, http.StatusBadRequest, "limit must be a positive integer")
			return
		}
		limit = parsed
	}
	sessions, err := s.sessions.Search(query, limit)
	if err != nil {
		writeSessionError(w, err)
		return
	}
	out := make([]SessionSummary, 0, len(sessions))
	for _, session := range sessions {
		out = append(out, summarizeSession(session))
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": out})
}

func (s *Server) handleSessionAppend(w http.ResponseWriter, r *http.Request) {
	if !s.require(w, r) {
		return
	}
	id := r.PathValue("id")
	unlock := s.lockSession(id)
	defer unlock()
	session, err := s.sessions.Load(id)
	if err != nil {
		writeSessionError(w, err)
		return
	}
	var req AppendSessionRequest
	if err := decodeSessionJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(req.Events) == 0 {
		writeError(w, http.StatusBadRequest, "events must not be empty")
		return
	}
	events := make([]store.Event, 0, len(req.Events))
	for _, event := range req.Events {
		events = append(events, toStoreEvent(event))
	}
	if err := s.sessions.Append(session, events...); err != nil {
		writeSessionError(w, err)
		return
	}
	loaded, err := s.sessions.Load(id)
	if err != nil {
		writeSessionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, viewSession(loaded))
}

func (s *Server) handleSessionKill(w http.ResponseWriter, r *http.Request) {
	if !s.require(w, r) {
		return
	}
	id := r.PathValue("id")
	unlock := s.lockSession(id)
	defer unlock()
	session, err := s.sessions.Load(id)
	if err != nil {
		writeSessionError(w, err)
		return
	}
	var req KillSessionRequest
	if err := decodeSessionJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := session.Kill(req.Reason); err != nil {
		writeSessionError(w, err)
		return
	}
	loaded, err := s.sessions.Load(id)
	if err != nil {
		writeSessionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, viewSession(loaded))
}

func (s *Server) handleSessionSend(w http.ResponseWriter, r *http.Request) {
	if !s.require(w, r) {
		return
	}
	id := r.PathValue("id")
	unlock := s.lockSession(id)
	defer unlock()
	var req SendSessionRequest
	if err := decodeSessionJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	response, err := s.sendSession(r.Context(), id, req)
	if err != nil {
		writeSessionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) sendSession(ctx context.Context, id string, req SendSessionRequest) (*ChatResponse, error) {
	session, err := s.sessions.Load(id)
	if err != nil {
		return nil, err
	}
	if session.Killed() {
		return nil, store.ErrKilled
	}
	if strings.TrimSpace(req.System) == "" {
		return nil, errors.New("system prefix must not be empty")
	}
	if req.ID == "" {
		req.ID = NewRequestID()
	}
	if strings.TrimSpace(req.Prompt) != "" {
		if err := appendEventOnce(s.sessions, session, store.Event{
			ID: req.ID + ":prompt", Type: "message", Dir: "out", Role: "user", Content: req.Prompt,
		}); err != nil {
			return nil, err
		}
		session, err = s.sessions.Load(id)
		if err != nil {
			return nil, err
		}
	}

	chat := ChatRequest{
		ID: req.ID, Provider: session.Header.Provider, Model: session.Header.Model,
		System: req.System, Messages: sessionMessages(session), Tools: sortedTools(req.Tools),
		MaxTokens: req.MaxTokens, Temperature: req.Temperature, Stream: req.Stream,
		TimeoutMs: req.TimeoutMs, Configuration: req.Configuration,
	}
	if err := s.bindChat(&chat); err != nil {
		return nil, err
	}
	if chat.Provider == "" || chat.Model == "" {
		return nil, errors.New("provider and model are required")
	}
	prefixDigest, err := prefixDigest(chat.System, chat.Tools)
	if err != nil {
		return nil, err
	}
	digest := ""
	contextID := req.ID + ":context"
	for _, event := range session.Events {
		if event.PrefixDigest != "" && event.PrefixDigest != prefixDigest {
			return nil, fmt.Errorf("session prefix changed: append-only sessions require a stable system and tool prefix")
		}
		if event.ID == contextID {
			digest = event.ContextDigest
		}
	}
	if digest == "" {
		digest = requestDigest(chat)
		if err := appendEventOnce(s.sessions, session, store.Event{
			ID: contextID, Type: "context", Dir: "out", ContextDigest: digest, PrefixDigest: prefixDigest,
		}); err != nil {
			return nil, err
		}
	}

	replay, leader, flight, err := s.begin(req.ID, digest)
	if err != nil {
		return nil, err
	}
	if replay != nil {
		if err := appendAssistantOnce(s.sessions, id, req.ID, replay.Response); err != nil {
			return nil, err
		}
		response := replay.Response
		response.Replayed = true
		return &response, nil
	}
	if !leader {
		<-flight.done
		if flight.err != nil {
			return nil, flight.err
		}
		if err := appendAssistantOnce(s.sessions, id, req.ID, flight.receipt.Response); err != nil {
			return nil, err
		}
		response := flight.receipt.Response
		response.Replayed = true
		return &response, nil
	}

	if req.TimeoutMs > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(req.TimeoutMs)*time.Millisecond)
		defer cancel()
	}
	response, deltas, err := s.call(ctx, chat, nil)
	if err != nil {
		s.finish(req.ID, flight, nil, err)
		return nil, err
	}
	s.publish(chat, digest, response, deltas, flight)
	if err := appendAssistantOnce(s.sessions, id, req.ID, *response); err != nil {
		return nil, err
	}
	return response, nil
}

func appendEventOnce(st *store.Store, session *store.Session, event store.Event) error {
	for _, existing := range session.Events {
		if existing.ID != event.ID {
			continue
		}
		if sameEvent(existing, event) {
			return nil
		}
		return fmt.Errorf("event id %s is already used for different content", event.ID)
	}
	return st.Append(session, event)
}

func sameEvent(left, right store.Event) bool {
	return left.Type == right.Type && left.Dir == right.Dir && left.Role == right.Role &&
		left.Content == right.Content && left.ToolCallID == right.ToolCallID &&
		left.FsSeq == right.FsSeq && left.FsGroup == right.FsGroup &&
		left.ContextDigest == right.ContextDigest && left.PrefixDigest == right.PrefixDigest
}

func appendAssistantOnce(st *store.Store, id, requestID string, response ChatResponse) error {
	session, err := st.Load(id)
	if err != nil {
		return err
	}
	for _, event := range session.Events {
		if event.ID == requestID && event.Type == "message" && event.Role == "assistant" {
			return nil
		}
	}
	calls := make([]store.ToolCall, 0, len(response.ToolCalls))
	for _, call := range response.ToolCalls {
		calls = append(calls, store.ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments})
	}
	return st.Append(session, store.Event{
		ID: requestID, Type: "message", Dir: "in", Role: "assistant", Content: response.Text,
		ToolCalls: calls, Ms: response.Ms, TTFTMs: response.TTFTMs,
		Input: response.Usage.Input, Cached: response.Usage.CacheRead,
		CacheWrite: response.Usage.CacheWrite, Output: response.Usage.Output,
		Reasoning: response.Usage.Reasoning,
	})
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

func sortedTools(tools []Tool) []Tool {
	out := append([]Tool(nil), tools...)
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func prefixDigest(system string, tools []Tool) (string, error) {
	payload := struct {
		System string `json:"system"`
		Tools  []Tool `json:"tools"`
	}{System: system, Tools: tools}
	raw, err := json.Marshal(payload)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}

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

func toStoreEvent(event SessionEvent) store.Event {
	out := store.Event{
		ID: event.ID, Type: event.Type, Dir: event.Dir, Role: event.Role, Content: event.Content,
		ToolCallID: event.ToolCallID, FsSeq: event.FsSeq, FsGroup: event.FsGroup,
		ContextDigest: event.ContextDigest, PrefixDigest: event.PrefixDigest,
	}
	for _, call := range event.ToolCalls {
		out.ToolCalls = append(out.ToolCalls, store.ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments})
	}
	if event.Read != nil {
		out.Read = &store.ReadRef{
			Path: event.Read.Path, Digest: event.Read.Digest, Bytes: event.Read.Bytes,
			Lines: event.Read.Lines, Offset: event.Read.Offset, Limit: event.Read.Limit,
			Via: event.Read.Via, Call: event.Read.Call, Dir: event.Read.Dir,
		}
	}
	return out
}

func fromStoreEvent(event store.Event) SessionEvent {
	out := SessionEvent{
		ID: event.ID, Type: event.Type, Dir: event.Dir, Role: event.Role, Content: event.Content,
		ToolCallID: event.ToolCallID, FsSeq: event.FsSeq, FsGroup: event.FsGroup,
		ContextDigest: event.ContextDigest, PrefixDigest: event.PrefixDigest,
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

func decodeSessionJSON(w http.ResponseWriter, r *http.Request, target any) error {
	raw, err := io.ReadAll(io.LimitReader(r.Body, maxBody+1))
	if err != nil {
		return err
	}
	if len(raw) > maxBody {
		return fmt.Errorf("request body exceeds %d bytes", maxBody)
	}
	return json.Unmarshal(raw, target)
}

func writeSessionError(w http.ResponseWriter, err error) {
	status := http.StatusInternalServerError
	switch {
	case errors.Is(err, store.ErrKilled):
		status = http.StatusConflict
	case strings.Contains(err.Error(), "no session named"):
		status = http.StatusNotFound
	case strings.Contains(err.Error(), "session prefix changed"), strings.Contains(err.Error(), "already used for different content"):
		status = http.StatusConflict
	case strings.Contains(err.Error(), "must not be empty"), strings.Contains(err.Error(), "required"):
		status = http.StatusBadRequest
	}
	writeError(w, status, err.Error())
}
