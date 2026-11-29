package project

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"reassay/internal/kernel/access"
	"reassay/internal/kernel/configuration"
	"reassay/internal/kernel/id"
	"reassay/internal/user/workspace"
)

const (
	workflowReplacedKind = "project.workflow_replaced"
	workspaceMigratedKind = "project.workspace_migrated"
	sessionAttachedKind  = "project.session_attached"
)

type SessionRef struct {
	ID    string `json:"id"`
	Title string `json:"title,omitempty"`
	State string `json:"state,omitempty"`
}

func (s *Service) SetConfigurations(service *configuration.Service) {
	s.mu.Lock()
	s.configurations = service
	s.mu.Unlock()
}

func (s *Service) ReplaceWorkflow(ctx context.Context, caller access.Caller, projectID, configurationID string, revision int) (ProjectView, error) {
	if err := requestAllowed(ctx, caller, "replace workflow"); err != nil {
		return ProjectView{}, err
	}
	if !id.IsValid(configurationID, "cfg") || revision < 1 {
		return ProjectView{}, fmt.Errorf("%w: configuration id and revision are required", ErrInvalidInput)
	}
	s.mu.Lock()
	configurations := s.configurations
	s.mu.Unlock()
	if configurations != nil {
		if _, err := configurations.ResolveRevision(ctx, access.Owner("project"), configurationID, revision); err != nil {
			if errors.Is(err, configuration.ErrNotFound) {
				return ProjectView{}, fmt.Errorf("%w: configuration %s revision %d", ErrNotFound, configurationID, revision)
			}
			return ProjectView{}, fmt.Errorf("project: resolve workflow: %w", err)
		}
	}
	defer s.lockState()()
	if err := s.reloadLocked(ctx); err != nil {
		return ProjectView{}, err
	}
	_, ok := s.projects[projectID]
	if !ok {
		return ProjectView{}, fmt.Errorf("%w: project %s", ErrNotFound, projectID)
	}
	record, err := s.st.Append(ctx, workflowReplacedKind, projectAggregate, projectID, workflowPayload{
		ConfigurationID: &configurationID,
		Revision:        &revision,
	})
	if err != nil {
		return ProjectView{}, fmt.Errorf("project: append project.workflow_replaced: %w", err)
	}
	if err := applyRecord(s.projects, &s.order, record); err != nil {
		return ProjectView{}, err
	}
	return s.viewLocked(ctx, s.projects[projectID])
}

func (s *Service) MigrateWorkspace(ctx context.Context, caller access.Caller, projectID, fromID, toID string) (ProjectView, error) {
	if err := requestAllowed(ctx, caller, "migrate workspace"); err != nil {
		return ProjectView{}, err
	}
	if !id.IsValid(fromID, workspaceIDPrefix) || !id.IsValid(toID, workspaceIDPrefix) || fromID == toID {
		return ProjectView{}, fmt.Errorf("%w: migration requires two distinct workspace ids", ErrInvalidInput)
	}
	defer s.lockState()()
	if err := s.reloadLocked(ctx); err != nil {
		return ProjectView{}, err
	}
	state, ok := s.projects[projectID]
	if !ok {
		return ProjectView{}, fmt.Errorf("%w: project %s", ErrNotFound, projectID)
	}
	index := -1
	for i, existing := range state.WorkspaceIDs {
		if existing == fromID {
			index = i
			break
		}
	}
	if index < 0 {
		return ProjectView{}, fmt.Errorf("%w: workspace %s is not a member", ErrNotFound, fromID)
	}
	for _, existing := range state.WorkspaceIDs {
		if existing == toID {
			return ProjectView{}, fmt.Errorf("%w: workspace %s is already a member", ErrConflict, toID)
		}
	}
	if _, err := s.workspaces.Resolve(ctx, toID); err != nil {
		if errors.Is(err, workspace.ErrNotFound) {
			return ProjectView{}, fmt.Errorf("%w: workspace %s", ErrNotFound, toID)
		}
		return ProjectView{}, fmt.Errorf("project: resolve workspace: %w", err)
	}
	record, err := s.st.Append(ctx, workspaceMigratedKind, projectAggregate, projectID, migrationPayload{
		FromWorkspaceID: &fromID,
		ToWorkspaceID:   &toID,
		Position:        &index,
	})
	if err != nil {
		return ProjectView{}, fmt.Errorf("project: append project.workspace_migrated: %w", err)
	}
	if err := applyRecord(s.projects, &s.order, record); err != nil {
		return ProjectView{}, err
	}
	return s.viewLocked(ctx, s.projects[projectID])
}

func (s *Service) AttachSession(ctx context.Context, caller access.Caller, projectID, sessionID string) (ProjectView, error) {
	if err := requestAllowed(ctx, caller, "attach session"); err != nil {
		return ProjectView{}, err
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return ProjectView{}, fmt.Errorf("%w: session id is required", ErrInvalidInput)
	}
	defer s.lockState()()
	if err := s.reloadLocked(ctx); err != nil {
		return ProjectView{}, err
	}
	state, ok := s.projects[projectID]
	if !ok {
		return ProjectView{}, fmt.Errorf("%w: project %s", ErrNotFound, projectID)
	}
	for _, existing := range state.SessionIDs {
		if existing == sessionID {
			return s.viewLocked(ctx, state)
		}
	}
	record, err := s.st.Append(ctx, sessionAttachedKind, projectAggregate, projectID, sessionPayload{SessionID: &sessionID})
	if err != nil {
		return ProjectView{}, fmt.Errorf("project: append project.session_attached: %w", err)
	}
	if err := applyRecord(s.projects, &s.order, record); err != nil {
		return ProjectView{}, err
	}
	return s.viewLocked(ctx, s.projects[projectID])
}

type workflowPayload struct {
	ConfigurationID *string `json:"configuration_id"`
	Revision        *int    `json:"revision"`
}

type migrationPayload struct {
	FromWorkspaceID *string `json:"from_workspace_id"`
	ToWorkspaceID   *string `json:"to_workspace_id"`
	Position        *int    `json:"position"`
}

type sessionPayload struct {
	SessionID *string `json:"session_id"`
}
