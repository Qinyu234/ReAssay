package tape

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"reassay/internal/kernel/access"
	"reassay/internal/kernel/configuration"
	"reassay/internal/kernel/id"
	"reassay/internal/user/project"
	"reassay/internal/kernel/provider"
	"reassay/internal/kernel/journal"
	"reassay/internal/user/workspace"
)

type Service struct {
	st             *journal.Store
	configurations *configuration.Service
	workspaces     *workspace.Service
	projects       *project.Service
	providers      *provider.Factory
	mu             sync.RWMutex
	sessions       map[string]*sessionState
	turns          map[string]*turnState
	order          []string
	locks          map[string]*sync.Mutex
}

func New(st *journal.Store, configurations *configuration.Service, workspaces *workspace.Service, projects *project.Service, providers *provider.Factory) (*Service, error) {
	if st == nil {
		return nil, errors.New("session: store is required")
	}
	if providers == nil {
		return nil, errors.New("session: provider factory is required")
	}
	records, err := st.Read(context.Background(), journal.Filter{AggregateType: sessionAggregate})
	if err != nil {
		return nil, fmt.Errorf("session: read journal: %w", err)
	}
	states, turns, order, err := replayRecords(records)
	if err != nil {
		return nil, err
	}
	locks := make(map[string]*sync.Mutex, len(states))
	for sessionID := range states {
		locks[sessionID] = &sync.Mutex{}
	}
	return &Service{
		st:             st,
		configurations: configurations,
		workspaces:     workspaces,
		projects:       projects,
		providers:      providers,
		sessions:       states,
		turns:          turns,
		order:          order,
		locks:          locks,
	}, nil
}

func (s *Service) Create(ctx context.Context, caller access.Caller, in CreateInput) (Session, error) {
	if err := ctx.Err(); err != nil {
		return Session{}, err
	}
	if !caller.Admin {
		return Session{}, fmt.Errorf("%w: create requires write access", ErrForbidden)
	}
	title := strings.TrimSpace(in.Title)
	if !validTitle(title) {
		return Session{}, fmt.Errorf("%w: title must contain 1..%d characters", ErrInvalidInput, maxTitleRunes)
	}
	if err := s.validateReferences(ctx, in); err != nil {
		return Session{}, err
	}
	lineageKind, lineageSeq, err := s.validateLineage(ctx, in)
	if err != nil {
		return Session{}, err
	}
	sessionID, err := id.New(sessionIDPrefix)
	if err != nil {
		return Session{}, fmt.Errorf("session: generate session ID: %w", err)
	}
	eventID, err := id.New(eventIDPrefix)
	if err != nil {
		return Session{}, fmt.Errorf("session: generate event ID: %w", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	seq := uint64(1)
	payload := eventPayload{
		ID:          &eventID,
		Seq:         &seq,
		Title:       &title,
		ProjectID:   optionalString(in.ProjectID),
		WorkspaceID: optionalString(in.WorkspaceID),
		ParentID:    optionalString(in.ParentID),
		LineageKind: optionalString(lineageKind),
		LineageSeq:  &lineageSeq,
	}
	record, err := s.st.Append(ctx, createdKind, sessionAggregate, sessionID, payload)
	if err != nil {
		return Session{}, fmt.Errorf("session: append tape.created: %w", err)
	}
	states := make(map[string]*sessionState, len(s.sessions)+1)
	for key, value := range s.sessions {
		states[key] = value
	}
	turns := cloneTurnStates(s.turns)
	var order []string
	if err := applyRecord(states, turns, &order, record); err != nil {
		return Session{}, err
	}
	s.sessions = states
	s.turns = turns
	s.order = append(s.order, order...)
	s.locks[sessionID] = &sync.Mutex{}
	return cloneSession(s.sessions[sessionID].session), nil
}

func (s *Service) validateReferences(ctx context.Context, in CreateInput) error {
	if in.WorkspaceID != "" {
		if !id.IsValid(in.WorkspaceID, workspaceIDPrefix) || s.workspaces == nil {
			return fmt.Errorf("%w: workspace %s", ErrNotFound, in.WorkspaceID)
		}
		if _, err := s.workspaces.Resolve(ctx, in.WorkspaceID); err != nil {
			if errors.Is(err, workspace.ErrNotFound) {
				return fmt.Errorf("%w: workspace %s", ErrNotFound, in.WorkspaceID)
			}
			return fmt.Errorf("session: resolve workspace: %w", err)
		}
	}
	if in.ProjectID != "" {
		if !id.IsValid(in.ProjectID, projectIDPrefix) || s.projects == nil {
			return fmt.Errorf("%w: project %s", ErrNotFound, in.ProjectID)
		}
		if _, err := s.projects.Get(ctx, access.Owner("session"), in.ProjectID); err != nil {
			if errors.Is(err, project.ErrNotFound) {
				return fmt.Errorf("%w: project %s", ErrNotFound, in.ProjectID)
			}
			return fmt.Errorf("session: get project: %w", err)
		}
	}
	return nil
}

func (s *Service) List(ctx context.Context, caller access.Caller) ([]Session, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	sessions := make([]Session, 0, len(s.order))
	for _, sessionID := range s.order {
		state, ok := s.sessions[sessionID]
		if !ok {
			return nil, fmt.Errorf("%w: session list references missing session", journal.ErrCorrupt)
		}
		if !caller.CanSession(sessionID, access.Read) {
			continue
		}
		sessions = append(sessions, cloneSession(state.session))
	}
	return sessions, nil
}

func (s *Service) Get(ctx context.Context, caller access.Caller, sessionID string) (Session, error) {
	if err := authorizeRead(caller, sessionID); err != nil {
		return Session{}, err
	}
	if err := ctx.Err(); err != nil {
		return Session{}, err
	}
	if !id.IsValid(sessionID, sessionIDPrefix) {
		return Session{}, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	state, ok := s.sessions[sessionID]
	if !ok {
		return Session{}, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	return cloneSession(state.session), nil
}

func (s *Service) Append(ctx context.Context, caller access.Caller, sessionID string, in AppendInput) (Event, error) {
	if err := authorizeWrite(caller, sessionID); err != nil {
		return Event{}, err
	}
	if err := ctx.Err(); err != nil {
		return Event{}, err
	}
	if !id.IsValid(sessionID, sessionIDPrefix) {
		return Event{}, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	if !publicAppendKinds[in.Kind] {
		return Event{}, fmt.Errorf("%w: kind %q", ErrInvalidInput, in.Kind)
	}
	if !validContent(in.Content) {
		return Event{}, fmt.Errorf("%w: content must be nonempty and at most 1 MiB", ErrInvalidInput)
	}
	lock, ok := s.sessionLock(sessionID)
	if !ok {
		return Event{}, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	lock.Lock()
	defer lock.Unlock()
	s.mu.RLock()
	state, ok := s.sessions[sessionID]
	s.mu.RUnlock()
	if !ok {
		return Event{}, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	if state.session.State == StateArchived || state.session.State == StatePurged {
		return Event{}, fmt.Errorf("%w: session %s", ErrArchived, sessionID)
	}
	if in.ExpectedSeq != state.session.NextSeq-1 {
		return Event{}, fmt.Errorf("%w: expected sequence %d", ErrStale, state.session.NextSeq-1)
	}
	eventID, err := id.New(eventIDPrefix)
	if err != nil {
		return Event{}, fmt.Errorf("session: generate event ID: %w", err)
	}
	seq := state.session.NextSeq
	payload := eventPayload{ID: &eventID, Seq: &seq, Content: &in.Content}
	record, err := s.st.Append(ctx, in.Kind, sessionAggregate, sessionID, payload)
	if err != nil {
		return Event{}, fmt.Errorf("session: append %s: %w", in.Kind, err)
	}
	return s.commit(record)
}

func (s *Service) Archive(ctx context.Context, caller access.Caller, sessionID string) (Session, error) {
	if err := authorizeWrite(caller, sessionID); err != nil {
		return Session{}, err
	}
	if err := ctx.Err(); err != nil {
		return Session{}, err
	}
	if !id.IsValid(sessionID, sessionIDPrefix) {
		return Session{}, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	lock, ok := s.sessionLock(sessionID)
	if !ok {
		return Session{}, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	lock.Lock()
	defer lock.Unlock()
	s.mu.RLock()
	state, ok := s.sessions[sessionID]
	s.mu.RUnlock()
	if !ok {
		return Session{}, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	if state.session.State == StateArchived || state.session.State == StatePurged {
		return Session{}, fmt.Errorf("%w: session %s", ErrArchived, sessionID)
	}
	s.mu.RLock()
	active := findActiveTurn(s.turns, sessionID)
	s.mu.RUnlock()
	if active != nil {
		return Session{}, fmt.Errorf("%w: session %s", ErrSendActive, sessionID)
	}
	eventID, err := id.New(eventIDPrefix)
	if err != nil {
		return Session{}, fmt.Errorf("session: generate event ID: %w", err)
	}
	seq := state.session.NextSeq
	payload := eventPayload{ID: &eventID, Seq: &seq}
	record, err := s.st.Append(ctx, archivedKind, sessionAggregate, sessionID, payload)
	if err != nil {
		return Session{}, fmt.Errorf("session: append tape.archived: %w", err)
	}
	if _, err := s.commit(record); err != nil {
		return Session{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	return cloneSession(s.sessions[sessionID].session), nil
}

func (s *Service) sessionLock(sessionID string) (*sync.Mutex, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	lock, ok := s.locks[sessionID]
	return lock, ok
}

func authorizeWrite(caller access.Caller, sessionID string) error {
	if !caller.CanSession(sessionID, access.Write) {
		return fmt.Errorf("%w: write session %s", ErrForbidden, sessionID)
	}
	return nil
}

func authorizeRead(caller access.Caller, sessionID string) error {
	if !caller.CanSession(sessionID, access.Read) {
		return fmt.Errorf("%w: read session %s", ErrForbidden, sessionID)
	}
	return nil
}
