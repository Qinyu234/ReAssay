package tape

import (
	"context"
	"errors"
	"fmt"
	"unicode/utf8"

	"reassay/internal/kernel/access"
	"reassay/internal/kernel/configuration"
	"reassay/internal/kernel/id"
	"reassay/internal/kernel/provider"
	"reassay/internal/user/workspace"
)

func (s *Service) Send(ctx context.Context, caller access.Caller, sessionID string, in SendInput) (Turn, error) {
	if err := authorizeWrite(caller, sessionID); err != nil {
		return Turn{}, err
	}
	if err := ctx.Err(); err != nil {
		return Turn{}, err
	}
	if !id.IsValid(sessionID, sessionIDPrefix) {
		return Turn{}, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	if !validContent(in.Content) {
		return Turn{}, fmt.Errorf("%w: content must be nonempty and at most 1 MiB", ErrInvalidInput)
	}
	if size := utf8.RuneCountInString(in.IdempotencyKey); size < 1 || size > maxKeyRunes {
		return Turn{}, fmt.Errorf("%w: idempotency key must contain 1..%d characters", ErrInvalidInput, maxKeyRunes)
	}
	if !id.IsValid(in.ConfigurationID, configurationIDPrefix) {
		return Turn{}, fmt.Errorf("%w: configuration %s", ErrNotFound, in.ConfigurationID)
	}
	if in.ConfigurationRevision < 1 {
		return Turn{}, fmt.Errorf("%w: configuration revision %d", ErrNotFound, in.ConfigurationRevision)
	}
	revision, err := s.resolveRevision(ctx, in.ConfigurationID, in.ConfigurationRevision)
	if err != nil {
		return Turn{}, err
	}
	workspaceID, err := s.effectiveWorkspace(ctx, caller, sessionID, in.WorkspaceID)
	if err != nil {
		return Turn{}, err
	}
	keyHash := hashKey(in.IdempotencyKey)
	requestHash, err := hashRequest(sessionID, in.Content, in.ConfigurationID, in.ConfigurationRevision, workspaceID)
	if err != nil {
		return Turn{}, err
	}

	lock, ok := s.sessionLock(sessionID)
	if !ok {
		return Turn{}, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	lock.Lock()
	s.mu.RLock()
	state, exists := s.sessions[sessionID]
	if !exists {
		s.mu.RUnlock()
		lock.Unlock()
		return Turn{}, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	archived := state.session.State == StateArchived || state.session.State == StatePurged
	nextSeq := state.session.NextSeq
	active := findActiveTurn(s.turns, sessionID)
	known := findTurnByKeyHash(s.turns, keyHash)
	var stored Turn
	if known != nil {
		stored = cloneTurn(known.turn)
	}
	s.mu.RUnlock()
	if archived {
		lock.Unlock()
		return Turn{}, fmt.Errorf("%w: session %s", ErrArchived, sessionID)
	}
	if active != nil {
		lock.Unlock()
		return Turn{}, fmt.Errorf("%w: session %s", ErrSendActive, sessionID)
	}
	if known != nil {
		lock.Unlock()
		if known.requestHash == requestHash {
			return stored, nil
		}
		return Turn{}, fmt.Errorf("%w: idempotency key was used for a different request", ErrConflict)
	}
	if in.ExpectedSeq != nextSeq-1 {
		lock.Unlock()
		return Turn{}, fmt.Errorf("%w: expected sequence %d", ErrStale, nextSeq-1)
	}

	journalCtx := context.WithoutCancel(ctx)
	content := in.Content
	if _, err := s.appendSessionEventLocked(ctx, sessionID, userMessageKind, "", func(p *eventPayload, _ uint64) {
		p.Content = &content
	}); err != nil {
		lock.Unlock()
		return Turn{}, err
	}
	turnID, err := id.New(turnIDPrefix)
	if err != nil {
		lock.Unlock()
		return Turn{}, fmt.Errorf("session: generate turn ID: %w", err)
	}
	configID := in.ConfigurationID
	configRevision := in.ConfigurationRevision
	started, err := s.appendSessionEventLocked(ctx, sessionID, turnStartedKind, turnID, func(p *eventPayload, seq uint64) {
		p.KeyHash = &keyHash
		p.RequestHash = &requestHash
		p.BoundarySeq = &seq
		p.ConfigID = &configID
		p.ConfigRev = &configRevision
		p.WorkspaceID = optionalString(workspaceID)
	})
	lock.Unlock()
	if err != nil {
		return Turn{}, err
	}
	return s.runTurn(ctx, journalCtx, caller, sessionID, turnID, workspaceID, revision, started)
}

func (s *Service) runTurn(ctx context.Context, journalCtx context.Context, caller access.Caller, sessionID, turnID, workspaceID string, revision configuration.Revision, started Event) (Turn, error) {
	events, err := s.snapshot(ctx, sessionID, started.Seq)
	if err != nil {
		return Turn{}, err
	}
	request := buildProviderRequest(events, revision, workspaceID)
	messages := request.Messages
	toolsEnabled := revision.Tools.AllowWorkspaceTools && workspaceID != ""
	maxRounds := revision.Tools.MaxToolRounds
	if err := s.reauthorize(ctx, caller, sessionID, workspaceID); err != nil {
		return s.recordFailure(journalCtx, sessionID, turnID, planFailure(err))
	}
	if _, err := s.appendSessionEvent(journalCtx, sessionID, turnSentKind, turnID, nil); err != nil {
		return Turn{}, err
	}
	for round := 1; ; round++ {
		if round > 1 {
			if err := s.reauthorize(ctx, caller, sessionID, workspaceID); err != nil {
				return s.recordFailure(journalCtx, sessionID, turnID, planFailure(err))
			}
		}
		request.Messages = messages
		response, err := s.callProvider(ctx, journalCtx, sessionID, turnID, revision.Provider, request)
		if err != nil {
			if errors.Is(ctx.Err(), context.Canceled) {
				return s.recordFailure(journalCtx, sessionID, turnID, planCancelled())
			}
			return s.recordFailure(journalCtx, sessionID, turnID, planProviderFailure(err))
		}
		if assistant := boundAssistantContent(response.Content); assistant != "" {
			if err := s.recordAssistant(journalCtx, sessionID, turnID, assistant); err != nil {
				return Turn{}, err
			}
			messages = append(messages, provider.Message{Role: provider.RoleAssistant, Content: assistant})
		}
		if len(response.ToolCalls) == 0 {
			return s.recordResponded(journalCtx, sessionID, turnID)
		}
		if !toolsEnabled {
			plan := newFailurePlan(stageTool, outcomeFailed, codeInvalidTool, messageInvalidTool, StatusFailed)
			return s.recordFailure(journalCtx, sessionID, turnID, plan)
		}
		for _, call := range response.ToolCalls {
			if err := ctx.Err(); err != nil {
				return s.recordFailure(journalCtx, sessionID, turnID, planCancelled())
			}
			summary, plan := s.executeToolCall(ctx, journalCtx, caller, sessionID, turnID, workspaceID, call)
			if plan != nil {
				return s.recordFailure(journalCtx, sessionID, turnID, *plan)
			}
			messages = append(messages, provider.Message{Role: provider.RoleTool, Content: summary, ToolCallID: call.ID})
		}
		if round >= maxRounds {
			plan := newFailurePlan(stageTool, outcomeFailed, codeMaxToolRounds, messageToolLimit, StatusFailed)
			return s.recordFailure(journalCtx, sessionID, turnID, plan)
		}
	}
}

func (s *Service) resolveRevision(ctx context.Context, configurationID string, revision int) (configuration.Revision, error) {
	if s.configurations == nil {
		return configuration.Revision{}, fmt.Errorf("%w: configuration %s", ErrNotFound, configurationID)
	}
	resolved, err := s.configurations.ResolveRevision(ctx, access.Owner("session"), configurationID, revision)
	if err != nil {
		if errors.Is(err, configuration.ErrNotFound) {
			return configuration.Revision{}, fmt.Errorf("%w: configuration revision %d of %s", ErrNotFound, revision, configurationID)
		}
		return configuration.Revision{}, fmt.Errorf("session: resolve configuration revision: %w", err)
	}
	return resolved, nil
}

func (s *Service) effectiveWorkspace(ctx context.Context, caller access.Caller, sessionID, override string) (string, error) {
	workspaceID := override
	if workspaceID == "" {
		s.mu.RLock()
		state, ok := s.sessions[sessionID]
		s.mu.RUnlock()
		if !ok {
			return "", fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
		}
		workspaceID = state.session.WorkspaceID
	}
	if workspaceID == "" {
		return "", nil
	}
	if !id.IsValid(workspaceID, workspaceIDPrefix) || !caller.CanWorkspace(workspaceID, access.Write) {
		return "", fmt.Errorf("%w: write workspace %s", ErrForbidden, workspaceID)
	}
	if s.workspaces == nil {
		return "", fmt.Errorf("%w: workspace %s", ErrNotFound, workspaceID)
	}
	if _, err := s.workspaces.Resolve(ctx, workspaceID); err != nil {
		if errors.Is(err, workspace.ErrNotFound) {
			return "", fmt.Errorf("%w: workspace %s", ErrNotFound, workspaceID)
		}
		return "", fmt.Errorf("session: resolve workspace: %w", err)
	}
	return workspaceID, nil
}

func (s *Service) reauthorize(ctx context.Context, caller access.Caller, sessionID, workspaceID string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if !caller.CanSession(sessionID, access.Write) {
		return fmt.Errorf("%w: write session %s", ErrForbidden, sessionID)
	}
	if workspaceID != "" && !caller.CanWorkspace(workspaceID, access.Write) {
		return fmt.Errorf("%w: write workspace %s", ErrForbidden, workspaceID)
	}
	s.mu.RLock()
	state, ok := s.sessions[sessionID]
	s.mu.RUnlock()
	if !ok {
		return fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	if state.session.State == StateArchived || state.session.State == StatePurged {
		return fmt.Errorf("%w: session %s", ErrArchived, sessionID)
	}
	if workspaceID != "" {
		if _, err := s.workspaces.Resolve(ctx, workspaceID); err != nil {
			if errors.Is(err, workspace.ErrNotFound) {
				return fmt.Errorf("%w: workspace %s", ErrNotFound, workspaceID)
			}
			return err
		}
	}
	return nil
}
