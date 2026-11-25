package modelserver

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"reassay/store"
)

func (s *Server) sendSession(ctx context.Context, id string, req SendSessionRequest) (*ChatResponse, error) {
	session, err := s.sessions.Load(id)
	if err != nil {
		return nil, storeError(err)
	}
	if session.Killed() {
		return nil, storeError(store.ErrKilled)
	}
	if strings.TrimSpace(req.System) == "" {
		return nil, fail(errInvalid, "system prefix must not be empty")
	}
	if req.ID == "" {
		req.ID = NewRequestID()
	}
	if strings.TrimSpace(req.Prompt) != "" {
		if err := appendEventOnce(s.sessions, session, store.Event{
			ID: req.ID + ":prompt", Type: "message", Dir: "out", Role: "user", Content: req.Prompt,
		}); err != nil {
			return nil, storeError(err)
		}
		session, err = s.sessions.Load(id)
		if err != nil {
			return nil, storeError(err)
		}
	}
	chat, digest, err := s.prepareSessionChat(id, session, req)
	if err != nil {
		return nil, err
	}
	return s.deliverSessionChat(ctx, id, chat, digest)
}

func (s *Server) prepareSessionChat(id string, session *store.Session, req SendSessionRequest) (ChatRequest, string, error) {
	chat := ChatRequest{
		ID: req.ID, Provider: session.Header.Provider, Model: session.Header.Model,
		System: req.System, Messages: sessionMessages(session), Tools: sortedTools(req.Tools),
		MaxTokens: req.MaxTokens, Temperature: req.Temperature, Stream: req.Stream,
		TimeoutMs: req.TimeoutMs, Configuration: req.Configuration, sessionID: id,
	}
	if err := s.bindChat(&chat); err != nil {
		return ChatRequest{}, "", err
	}
	if err := s.bindEndpoint(&chat); err != nil {
		return ChatRequest{}, "", err
	}
	digest, err := s.sessionContext(session, chat)
	if err != nil {
		return ChatRequest{}, "", err
	}
	chat.ContextDigest = digest
	return chat, digest, nil
}

func (s *Server) sessionContext(session *store.Session, chat ChatRequest) (string, error) {
	prefix, err := prefixDigest(chat.System, chat.Tools)
	if err != nil {
		return "", err
	}
	contextID := chat.ID + ":context"
	for _, event := range session.Events {
		if event.PrefixDigest != "" && event.PrefixDigest != prefix {
			return "", fail(errConflict, "session prefix changed")
		}
		if event.ID == contextID {
			if event.RequestDigest != "" {
				return event.RequestDigest, nil
			}
			return event.ContextDigest, nil
		}
	}
	digest := requestDigest(chat)
	if err := appendEventOnce(s.sessions, session, store.Event{
		ID: contextID, Type: "context", Dir: "out", ContextDigest: digest,
		PrefixDigest: prefix, RequestDigest: digest,
	}); err != nil {
		return "", storeError(err)
	}
	return digest, nil
}

func (s *Server) deliverSessionChat(ctx context.Context, id string, chat ChatRequest, digest string) (*ChatResponse, error) {
	outcome, err := s.begin(id, chat.ID, digest)
	if err != nil {
		return nil, err
	}
	if outcome.replay != nil {
		return s.replaySession(id, chat.ID, outcome.replay)
	}
	if !outcome.leader {
		receipt, err := waitFlight(ctx, outcome.pending)
		if err != nil {
			return nil, err
		}
		return s.replaySession(id, chat.ID, receipt)
	}
	return s.runSessionChat(ctx, id, chat, digest, outcome.pending)
}

func (s *Server) replaySession(id, requestID string, receipt *Receipt) (*ChatResponse, error) {
	if err := appendAssistantOnce(s.sessions, id, requestID, receipt.Response); err != nil {
		return nil, storeError(err)
	}
	response := receipt.Response
	response.Replayed = true
	return &response, nil
}

func (s *Server) runSessionChat(ctx context.Context, id string, chat ChatRequest, digest string, pending *flight) (*ChatResponse, error) {
	if chat.TimeoutMs > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(chat.TimeoutMs)*time.Millisecond)
		defer cancel()
	}
	response, deltas, err := s.call(ctx, chat, nil)
	if err != nil {
		s.flights.finish(receiptKey(id, chat.ID), pending, nil, err)
		return nil, err
	}
	s.publish(chat, digest, response, deltas, pending)
	if err := appendAssistantOnce(s.sessions, id, chat.ID, *response); err != nil {
		return nil, storeError(err)
	}
	return response, nil
}

func sessionSendError(err error) error {
	if errors.Is(err, store.ErrKilled) {
		return fail(errConflict, "session has already been killed")
	}
	return fmt.Errorf("session send: %w", err)
}
