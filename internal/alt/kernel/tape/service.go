package tape

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/configuration"
	"reassay/internal/alt/kernel/id"
	"reassay/internal/alt/kernel/journal"
	"reassay/internal/alt/kernel/provider"
)

type Service struct {
	store              *journal.Store
	configurations     *configuration.Service
	providers          *provider.Factory
	projection         *journal.Projection[tapeProjection]
	projectValidator   func(context.Context, access.Caller, string) error
	workspaceValidator func(context.Context, access.Caller, string) error
	toolExecutor       ToolExecutor
}

func New(store *journal.Store, configurations *configuration.Service, providers *provider.Factory) (*Service, error) {
	if store == nil || configurations == nil || providers == nil {
		return nil, errors.New("session: dependencies are required")
	}
	projection, err := journal.NewProjection(store, tapeProjection{Sessions: make(map[string]*tapeState)}, reduceTape)
	if err != nil {
		return nil, err
	}
	service := &Service{store: store, configurations: configurations, providers: providers, projection: projection}
	if err := service.recoverInterrupted(); err != nil {
		return nil, err
	}
	return service, nil
}

func (s *Service) SetProjectValidator(validator func(context.Context, access.Caller, string) error) {
	s.projectValidator = validator
}

func (s *Service) SetWorkspaceValidator(validator func(context.Context, access.Caller, string) error) {
	s.workspaceValidator = validator
}

func (s *Service) SetToolExecutor(executor ToolExecutor) {
	s.toolExecutor = executor
}

func (s *Service) Create(ctx context.Context, caller access.Caller, input CreateInput) (Session, error) {
	if err := ctx.Err(); err != nil {
		return Session{}, err
	}
	if !caller.Admin && access.Evaluate(caller, "session", "*", access.VerbWrite, "") != nil {
		return Session{}, ErrForbidden
	}
	title := strings.TrimSpace(input.Title)
	if title == "" || utf8.RuneCountInString(title) > 200 {
		return Session{}, ErrInvalidInput
	}
	if input.LineageKind != "" && input.LineageKind != "inherit" && input.LineageKind != "fork" && input.LineageKind != "compact" && input.LineageKind != "sub" {
		return Session{}, ErrInvalidInput
	}
	if input.ParentID != "" && !id.IsValid(input.ParentID, "ses") {
		return Session{}, ErrInvalidInput
	}
	if input.LineageSeq > 0 && input.ParentID == "" {
		return Session{}, ErrInvalidInput
	}
	if err := s.validateReferences(ctx, caller, input.ProjectID, input.WorkspaceID); err != nil {
		return Session{}, err
	}
	sessionID, err := id.New("ses")
	if err != nil {
		return Session{}, err
	}
	eventID, err := id.New("evt")
	if err != nil {
		return Session{}, err
	}
	payload := eventPayload{ID: eventID, Seq: 1, Title: title, ProjectID: input.ProjectID, WorkspaceID: input.WorkspaceID, ParentID: input.ParentID, LineageKind: input.LineageKind, LineageSeq: input.LineageSeq}
	state, err := s.projection.Commit(ctx, []journal.Event{{Kind: createdKind, AggregateType: sessionAggregate, AggregateID: sessionID, Payload: payload}}, func(state tapeProjection) tapeProjection {
		return state
	})
	if err != nil {
		return Session{}, err
	}
	return cloneSession(state.Sessions[sessionID].Session), nil
}

func (s *Service) List(ctx context.Context, caller access.Caller, projectIDs ...string) ([]Session, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(projectIDs) > 1 {
		return nil, ErrInvalidInput
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Session, 0, len(state.Order))
	for _, sessionID := range state.Order {
		session := state.Sessions[sessionID].Session
		if len(projectIDs) == 1 && projectIDs[0] != session.ProjectID {
			continue
		}
		if caller.Admin || caller.CanSession(sessionID, access.Read) {
			items = append(items, cloneSession(session))
		}
	}
	return items, nil
}

func (s *Service) Get(ctx context.Context, caller access.Caller, sessionID string) (Session, error) {
	if err := ctx.Err(); err != nil {
		return Session{}, err
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return Session{}, err
	}
	current, exists := state.Sessions[sessionID]
	if !exists || !id.IsValid(sessionID, "ses") {
		return Session{}, ErrNotFound
	}
	if !caller.Admin && !caller.CanSession(sessionID, access.Read) {
		return Session{}, ErrForbidden
	}
	return cloneSession(current.Session), nil
}

func (s *Service) Append(ctx context.Context, caller access.Caller, sessionID string, input AppendInput) (Event, error) {
	if err := ctx.Err(); err != nil {
		return Event{}, err
	}
	if !allowedAppendKind(input.Kind) || input.Content == "" || len(input.Content) > maxContentBytes {
		return Event{}, ErrInvalidInput
	}
	eventID, err := id.New("evt")
	if err != nil {
		return Event{}, err
	}
	state, err := s.projection.CommitWith(ctx, func(projection tapeProjection) ([]journal.Event, tapeProjection, error) {
		current, exists := projection.Sessions[sessionID]
		if !exists || !id.IsValid(sessionID, "ses") {
			return nil, projection, ErrNotFound
		}
		if !caller.Admin && !caller.CanSession(sessionID, access.Write) {
			return nil, projection, ErrForbidden
		}
		if current.Session.State == StateArchived {
			return nil, projection, ErrArchived
		}
		if current.Session.State == StatePurged {
			return nil, projection, ErrForbidden
		}
		if input.ExpectedSeq != current.Session.NextSeq-1 {
			return nil, projection, ErrStale
		}
		payload := eventPayload{ID: eventID, Seq: current.Session.NextSeq, Content: input.Content}
		return []journal.Event{{Kind: input.Kind, AggregateType: sessionAggregate, AggregateID: sessionID, Payload: payload}}, projection, nil
	})
	if err != nil {
		return Event{}, err
	}
	current := state.Sessions[sessionID]
	return cloneEvent(current.Events[len(current.Events)-1]), nil
}

func (s *Service) Archive(ctx context.Context, caller access.Caller, sessionID string) (Session, error) {
	if err := ctx.Err(); err != nil {
		return Session{}, err
	}
	eventID, err := id.New("evt")
	if err != nil {
		return Session{}, err
	}
	state, err := s.projection.CommitWith(ctx, func(projection tapeProjection) ([]journal.Event, tapeProjection, error) {
		current, exists := projection.Sessions[sessionID]
		if !exists || !id.IsValid(sessionID, "ses") {
			return nil, projection, ErrNotFound
		}
		if !caller.Admin && !caller.CanSession(sessionID, access.Write) {
			return nil, projection, ErrForbidden
		}
		if current.Session.State == StateArchived {
			return nil, projection, ErrArchived
		}
		if current.Session.State == StatePurged {
			return nil, projection, ErrForbidden
		}
		if hasActiveTurn(current) {
			return nil, projection, ErrSendActive
		}
		payload := eventPayload{ID: eventID, Seq: current.Session.NextSeq}
		return []journal.Event{{Kind: archivedKind, AggregateType: sessionAggregate, AggregateID: sessionID, Payload: payload}}, projection, nil
	})
	if err != nil {
		return Session{}, err
	}
	return cloneSession(state.Sessions[sessionID].Session), nil
}

func (s *Service) PurgeWithPledge(ctx context.Context, caller access.Caller, sessionID string, receipt access.BreakGlassReceipt) error {
	if !caller.Admin {
		return ErrForbidden
	}
	if receipt.TargetAction != "purge_tape" || receipt.TargetID != sessionID {
		return access.ErrInvalidPledge
	}
	if err := access.VerifyReceipt(receipt); err != nil {
		return err
	}
	eventID, err := id.New("evt")
	if err != nil {
		return err
	}
	_, err = s.projection.CommitWith(ctx, func(projection tapeProjection) ([]journal.Event, tapeProjection, error) {
		current, exists := projection.Sessions[sessionID]
		if !exists {
			return nil, projection, ErrNotFound
		}
		if current.Session.State == StatePurged {
			return nil, projection, ErrConflict
		}
		if hasActiveTurn(current) {
			return nil, projection, ErrSendActive
		}
		payload := eventPayload{ID: eventID, Seq: current.Session.NextSeq}
		return []journal.Event{{Kind: purgedKind, AggregateType: sessionAggregate, AggregateID: sessionID, Payload: payload}}, projection, nil
	})
	return err
}

func (s *Service) validateReferences(ctx context.Context, caller access.Caller, projectID, workspaceID string) error {
	if projectID != "" {
		if !id.IsValid(projectID, "prj") {
			return ErrInvalidInput
		}
		if s.projectValidator != nil {
			if err := s.projectValidator(ctx, caller, projectID); err != nil {
				return err
			}
		}
	}
	if workspaceID != "" {
		if !id.IsValid(workspaceID, "ws") {
			return ErrInvalidInput
		}
		if s.workspaceValidator != nil {
			if err := s.workspaceValidator(ctx, caller, workspaceID); err != nil {
				return err
			}
		}
	}
	return nil
}

func allowedAppendKind(kind string) bool {
	switch kind {
	case userMessageKind, assistantMessageKind, noteKind, contextKind:
		return true
	default:
		return false
	}
}

func (s *Service) recoverInterrupted() error {
	state, err := s.projection.Snapshot(context.Background())
	if err != nil {
		return err
	}
	for _, sessionID := range state.Order {
		current := state.Sessions[sessionID]
		for _, turn := range current.Turns {
			if turn.Status != StatusRunning {
				continue
			}
			eventID, err := id.New("evt")
			if err != nil {
				return err
			}
			payload := eventPayload{ID: eventID, Seq: current.Session.NextSeq, TurnID: turn.ID, Stage: "provider_response", Outcome: "delivery_unknown", Code: "interrupted", Message: "the previous process ended before delivery was confirmed"}
			if _, err := s.projection.Commit(context.Background(), []journal.Event{{Kind: turnFailedKind, AggregateType: sessionAggregate, AggregateID: sessionID, Payload: payload}}, func(state tapeProjection) tapeProjection { return state }); err != nil {
				return err
			}
		}
	}
	return nil
}

func requestHash(sessionID, content, configurationID string, revision int, workspaceID string) string {
	hash := sha256.New()
	_, _ = hash.Write([]byte(fmt.Sprintf("%s\x00%s\x00%s\x00%d\x00%s", sessionID, content, configurationID, revision, workspaceID)))
	return hex.EncodeToString(hash.Sum(nil))
}

func keyHash(key string) string {
	hash := sha256.Sum256([]byte(key))
	return hex.EncodeToString(hash[:])
}
