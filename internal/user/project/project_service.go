package project

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"reassay/internal/kernel/access"
	"reassay/internal/kernel/configuration"
	"reassay/internal/kernel/id"
	"reassay/internal/kernel/journal"
	"reassay/internal/user/workspace"
)

var (
	storeLocksMu sync.Mutex
	storeLocks   = make(map[*journal.Store]*sync.Mutex)
)

func lockForStore(st *journal.Store) *sync.Mutex {
	storeLocksMu.Lock()
	defer storeLocksMu.Unlock()
	lock := storeLocks[st]
	if lock == nil {
		lock = &sync.Mutex{}
		storeLocks[st] = lock
	}
	return lock
}

type Service struct {
	st            *journal.Store
	workspaces    *workspace.Service
	configurations *configuration.Service
	mu            sync.Mutex
	projects      map[string]*projectState
	order         []string
}

func (s *Service) lockState() func() {
	lock := lockForStore(s.st)
	lock.Lock()
	s.mu.Lock()
	return func() {
		s.mu.Unlock()
		lock.Unlock()
	}
}

func New(st *journal.Store, workspaces *workspace.Service) (*Service, error) {
	if st == nil {
		return nil, errors.New("project: store is required")
	}
	if workspaces == nil {
		return nil, errors.New("project: workspace service is required")
	}
	s := &Service{
		st:         st,
		workspaces: workspaces,
		projects:   make(map[string]*projectState),
	}
	lock := lockForStore(st)
	lock.Lock()
	defer lock.Unlock()
	if err := s.reloadLocked(context.Background()); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Service) Create(ctx context.Context, caller access.Caller, in ProjectInput) (Project, error) {
	if err := requestAllowed(ctx, caller, "create"); err != nil {
		return Project{}, err
	}
	clean, err := cleanInput(in)
	if err != nil {
		return Project{}, err
	}
	projectID, err := id.New(projectIDPrefix)
	if err != nil {
		return Project{}, fmt.Errorf("project: generate project ID: %w", err)
	}

	defer s.lockState()()
	if err := s.reloadLocked(ctx); err != nil {
		return Project{}, err
	}
	record, err := s.st.Append(ctx, createdKind, projectAggregate, projectID, metadataPayload{
		Name:        &clean.Name,
		Description: &clean.Description,
	})
	if err != nil {
		return Project{}, fmt.Errorf("project: append project.created: %w", err)
	}
	if err := applyRecord(s.projects, &s.order, record); err != nil {
		return Project{}, err
	}
	return cloneProject(*s.projects[projectID]), nil
}

func (s *Service) Get(ctx context.Context, caller access.Caller, projectID string) (ProjectView, error) {
	if err := requestAllowed(ctx, caller, "read"); err != nil {
		return ProjectView{}, err
	}

	defer s.lockState()()
	if err := s.reloadLocked(ctx); err != nil {
		return ProjectView{}, err
	}
	state, ok := s.projects[projectID]
	if !ok {
		return ProjectView{}, fmt.Errorf("%w: project %s", ErrNotFound, projectID)
	}
	return s.viewLocked(ctx, state)
}

func (s *Service) List(ctx context.Context, caller access.Caller) ([]Project, error) {
	if err := requestAllowed(ctx, caller, "list"); err != nil {
		return nil, err
	}

	defer s.lockState()()
	if err := s.reloadLocked(ctx); err != nil {
		return nil, err
	}
	projects := make([]Project, 0, len(s.order))
	for _, projectID := range s.order {
		state, ok := s.projects[projectID]
		if !ok {
			return nil, fmt.Errorf("%w: project list references missing project", journal.ErrCorrupt)
		}
		projects = append(projects, cloneProject(*state))
	}
	return projects, nil
}

func (s *Service) Update(ctx context.Context, caller access.Caller, projectID string, in ProjectInput) (Project, error) {
	if err := requestAllowed(ctx, caller, "update"); err != nil {
		return Project{}, err
	}
	clean, err := cleanInput(in)
	if err != nil {
		return Project{}, err
	}

	defer s.lockState()()
	if err := s.reloadLocked(ctx); err != nil {
		return Project{}, err
	}
	if _, ok := s.projects[projectID]; !ok {
		return Project{}, fmt.Errorf("%w: project %s", ErrNotFound, projectID)
	}
	record, err := s.st.Append(ctx, updatedKind, projectAggregate, projectID, metadataPayload{
		Name:        &clean.Name,
		Description: &clean.Description,
	})
	if err != nil {
		return Project{}, fmt.Errorf("project: append project.updated: %w", err)
	}
	if err := applyRecord(s.projects, &s.order, record); err != nil {
		return Project{}, err
	}
	return cloneProject(*s.projects[projectID]), nil
}

func (s *Service) AddMember(ctx context.Context, caller access.Caller, projectID, workspaceID string, position int) (ProjectView, error) {
	if err := requestAllowed(ctx, caller, "add member"); err != nil {
		return ProjectView{}, err
	}

	defer s.lockState()()
	if err := s.reloadLocked(ctx); err != nil {
		return ProjectView{}, err
	}
	state, ok := s.projects[projectID]
	if !ok {
		return ProjectView{}, fmt.Errorf("%w: project %s", ErrNotFound, projectID)
	}
	for _, existing := range state.WorkspaceIDs {
		if existing == workspaceID {
			return ProjectView{}, fmt.Errorf("%w: workspace %s is already a member", ErrConflict, workspaceID)
		}
	}
	if position < 0 || position > len(state.WorkspaceIDs) {
		return ProjectView{}, fmt.Errorf("%w: position %d is outside [0, %d]", ErrInvalidInput, position, len(state.WorkspaceIDs))
	}
	if _, err := s.workspaces.Resolve(ctx, workspaceID); err != nil {
		if errors.Is(err, workspace.ErrNotFound) {
			return ProjectView{}, fmt.Errorf("%w: workspace %s", ErrNotFound, workspaceID)
		}
		return ProjectView{}, fmt.Errorf("project: resolve workspace: %w", err)
	}

	record, err := s.st.Append(ctx, memberAddedKind, projectAggregate, projectID, memberAddedPayload{
		WorkspaceID: &workspaceID,
		Position:    &position,
	})
	if err != nil {
		return ProjectView{}, fmt.Errorf("project: append project.member_added: %w", err)
	}
	if err := applyRecord(s.projects, &s.order, record); err != nil {
		return ProjectView{}, err
	}
	return s.viewLocked(ctx, s.projects[projectID])
}

func (s *Service) RemoveMember(ctx context.Context, caller access.Caller, projectID, workspaceID string) (ProjectView, error) {
	if err := requestAllowed(ctx, caller, "remove member"); err != nil {
		return ProjectView{}, err
	}

	defer s.lockState()()
	if err := s.reloadLocked(ctx); err != nil {
		return ProjectView{}, err
	}
	state, ok := s.projects[projectID]
	if !ok {
		return ProjectView{}, fmt.Errorf("%w: project %s", ErrNotFound, projectID)
	}
	found := false
	for _, existing := range state.WorkspaceIDs {
		if existing == workspaceID {
			found = true
			break
		}
	}
	if !found {
		return ProjectView{}, fmt.Errorf("%w: workspace %s is not a member", ErrNotFound, workspaceID)
	}

	record, err := s.st.Append(ctx, memberRemovedKind, projectAggregate, projectID, memberRemovedPayload{
		WorkspaceID: &workspaceID,
	})
	if err != nil {
		return ProjectView{}, fmt.Errorf("project: append project.member_removed: %w", err)
	}
	if err := applyRecord(s.projects, &s.order, record); err != nil {
		return ProjectView{}, err
	}
	return s.viewLocked(ctx, s.projects[projectID])
}

func requestAllowed(ctx context.Context, caller access.Caller, operation string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return authorize(caller, operation)
}

func authorize(caller access.Caller, operation string) error {
	if !caller.Admin {
		return fmt.Errorf("%w: %s requires admin", ErrForbidden, operation)
	}
	return nil
}
