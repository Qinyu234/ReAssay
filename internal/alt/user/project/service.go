package project

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"unicode/utf8"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/configuration"
	"reassay/internal/alt/kernel/id"
	"reassay/internal/alt/kernel/journal"
	"reassay/internal/alt/user/workspace"
)

const (
	projectAggregate     = "project"
	createdKind          = "project.created"
	updatedKind          = "project.updated"
	memberAddedKind      = "project.member_added"
	memberRemovedKind    = "project.member_removed"
	workflowReplacedKind = "project.workflow_replaced"
	sessionAttachedKind  = "project.session_attached"
	maxNameRunes         = 120
	maxDescriptionRunes  = 2000
)

type Service struct {
	store          *journal.Store
	workspaces     *workspace.Service
	configurations *configuration.Service
	projection     *journal.Projection[projectProjection]
}

func New(store *journal.Store, workspaces *workspace.Service, configurations *configuration.Service) (*Service, error) {
	if store == nil || workspaces == nil || configurations == nil {
		return nil, errors.New("project: dependencies are required")
	}
	projection, err := journal.NewProjection(store, projectProjection{Projects: make(map[string]Project), Sessions: make(map[string]map[string]SessionSummary)}, reduceProject)
	if err != nil {
		return nil, err
	}
	return &Service{store: store, workspaces: workspaces, configurations: configurations, projection: projection}, nil
}

func (s *Service) Create(ctx context.Context, caller access.Caller, input ProjectInput) (Project, error) {
	if err := ctx.Err(); err != nil {
		return Project{}, err
	}
	if access.Evaluate(caller, "project", "*", access.VerbWrite, "") != nil {
		return Project{}, ErrForbidden
	}
	clean, err := cleanInput(input)
	if err != nil {
		return Project{}, err
	}
	projectID, err := id.New("prj")
	if err != nil {
		return Project{}, err
	}
	state, err := s.projection.Commit(ctx, []journal.Event{{Kind: createdKind, AggregateType: projectAggregate, AggregateID: projectID, Payload: clean}}, func(state projectProjection) projectProjection {
		return cloneProjection(state)
	})
	if err != nil {
		return Project{}, err
	}
	return cloneProject(state.Projects[projectID]), nil
}

func (s *Service) Get(ctx context.Context, caller access.Caller, projectID string) (ProjectView, error) {
	if err := ctx.Err(); err != nil {
		return ProjectView{}, err
	}
	if !id.IsValid(projectID, "prj") {
		return ProjectView{}, ErrNotFound
	}
	if access.Evaluate(caller, "project", projectID, access.VerbRead, "") != nil {
		return ProjectView{}, ErrForbidden
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return ProjectView{}, err
	}
	project, exists := state.Projects[projectID]
	if !exists {
		return ProjectView{}, ErrNotFound
	}
	return s.view(ctx, project, state.Sessions[projectID])
}

func (s *Service) List(ctx context.Context, caller access.Caller) ([]Project, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if access.Evaluate(caller, "project", "*", access.VerbRead, "") != nil {
		return nil, ErrForbidden
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Project, 0, len(state.Order))
	for _, projectID := range state.Order {
		items = append(items, cloneProject(state.Projects[projectID]))
	}
	return items, nil
}

func (s *Service) Update(ctx context.Context, caller access.Caller, projectID string, input ProjectInput) (Project, error) {
	if err := ctx.Err(); err != nil {
		return Project{}, err
	}
	if access.Evaluate(caller, "project", projectID, access.VerbWrite, "") != nil {
		return Project{}, ErrForbidden
	}
	clean, err := cleanInput(input)
	if err != nil {
		return Project{}, err
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return Project{}, err
	}
	if _, exists := state.Projects[projectID]; !exists {
		return Project{}, ErrNotFound
	}
	state, err = s.projection.Commit(ctx, []journal.Event{{Kind: updatedKind, AggregateType: projectAggregate, AggregateID: projectID, Payload: clean}}, func(state projectProjection) projectProjection {
		return cloneProjection(state)
	})
	if err != nil {
		return Project{}, err
	}
	return cloneProject(state.Projects[projectID]), nil
}

func (s *Service) AddMember(ctx context.Context, caller access.Caller, projectID, workspaceID string, position int) (ProjectView, error) {
	if err := ctx.Err(); err != nil {
		return ProjectView{}, err
	}
	if access.Evaluate(caller, "project", projectID, access.VerbWrite, "") != nil {
		return ProjectView{}, ErrForbidden
	}
	if _, err := s.workspaces.Resolve(ctx, workspaceID); err != nil {
		return ProjectView{}, err
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return ProjectView{}, err
	}
	project, exists := state.Projects[projectID]
	if !exists {
		return ProjectView{}, ErrNotFound
	}
	for _, existing := range project.WorkspaceIDs {
		if existing == workspaceID {
			return ProjectView{}, ErrConflict
		}
	}
	if position < 0 || position > len(project.WorkspaceIDs) {
		return ProjectView{}, ErrInvalidInput
	}
	state, err = s.projection.Commit(ctx, []journal.Event{{Kind: memberAddedKind, AggregateType: projectAggregate, AggregateID: projectID, Payload: memberAddedPayload{WorkspaceID: workspaceID, Position: position}}}, func(state projectProjection) projectProjection {
		return cloneProjection(state)
	})
	if err != nil {
		return ProjectView{}, err
	}
	return s.view(ctx, state.Projects[projectID], state.Sessions[projectID])
}

func (s *Service) RemoveMember(ctx context.Context, caller access.Caller, projectID, workspaceID string) (ProjectView, error) {
	if err := ctx.Err(); err != nil {
		return ProjectView{}, err
	}
	if access.Evaluate(caller, "project", projectID, access.VerbWrite, "") != nil {
		return ProjectView{}, ErrForbidden
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return ProjectView{}, err
	}
	project, exists := state.Projects[projectID]
	if !exists {
		return ProjectView{}, ErrNotFound
	}
	found := false
	for _, existing := range project.WorkspaceIDs {
		if existing == workspaceID {
			found = true
		}
	}
	if !found {
		return ProjectView{}, ErrNotFound
	}
	state, err = s.projection.Commit(ctx, []journal.Event{{Kind: memberRemovedKind, AggregateType: projectAggregate, AggregateID: projectID, Payload: memberRemovedPayload{WorkspaceID: workspaceID}}}, func(state projectProjection) projectProjection {
		return cloneProjection(state)
	})
	if err != nil {
		return ProjectView{}, err
	}
	return s.view(ctx, state.Projects[projectID], state.Sessions[projectID])
}

func (s *Service) MigrateWorkspace(ctx context.Context, caller access.Caller, projectID, fromWorkspaceID, toWorkspaceID string) (ProjectView, error) {
	if err := ctx.Err(); err != nil {
		return ProjectView{}, err
	}
	if access.Evaluate(caller, "project", projectID, access.VerbWrite, "") != nil {
		return ProjectView{}, ErrForbidden
	}
	if _, err := s.workspaces.Resolve(ctx, toWorkspaceID); err != nil {
		return ProjectView{}, err
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return ProjectView{}, err
	}
	project, exists := state.Projects[projectID]
	if !exists {
		return ProjectView{}, ErrNotFound
	}
	position := -1
	for index, existing := range project.WorkspaceIDs {
		if existing == fromWorkspaceID {
			position = index
		}
		if existing == toWorkspaceID {
			return ProjectView{}, ErrConflict
		}
	}
	if position < 0 {
		return ProjectView{}, ErrNotFound
	}
	events := []journal.Event{
		{Kind: memberRemovedKind, AggregateType: projectAggregate, AggregateID: projectID, Payload: memberRemovedPayload{WorkspaceID: fromWorkspaceID}},
		{Kind: memberAddedKind, AggregateType: projectAggregate, AggregateID: projectID, Payload: memberAddedPayload{WorkspaceID: toWorkspaceID, Position: position}},
	}
	state, err = s.projection.Commit(ctx, events, func(state projectProjection) projectProjection {
		return cloneProjection(state)
	})
	if err != nil {
		return ProjectView{}, err
	}
	return s.view(ctx, state.Projects[projectID], state.Sessions[projectID])
}

func (s *Service) ReplaceWorkflow(ctx context.Context, caller access.Caller, projectID, configurationID string, revision int) (ProjectView, error) {
	if err := ctx.Err(); err != nil {
		return ProjectView{}, err
	}
	if access.Evaluate(caller, "project", projectID, access.VerbWrite, "") != nil {
		return ProjectView{}, ErrForbidden
	}
	if _, err := s.configurations.ResolveRevision(ctx, caller, configurationID, revision); err != nil {
		return ProjectView{}, err
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return ProjectView{}, err
	}
	if _, exists := state.Projects[projectID]; !exists {
		return ProjectView{}, ErrNotFound
	}
	state, err = s.projection.Commit(ctx, []journal.Event{{Kind: workflowReplacedKind, AggregateType: projectAggregate, AggregateID: projectID, Payload: workflowPayload{ConfigurationID: configurationID, Revision: revision}}}, func(state projectProjection) projectProjection {
		return cloneProjection(state)
	})
	if err != nil {
		return ProjectView{}, err
	}
	return s.view(ctx, state.Projects[projectID], state.Sessions[projectID])
}

func (s *Service) AttachSession(ctx context.Context, caller access.Caller, projectID, sessionID string) (ProjectView, error) {
	if err := ctx.Err(); err != nil {
		return ProjectView{}, err
	}
	if access.Evaluate(caller, "project", projectID, access.VerbWrite, "") != nil {
		return ProjectView{}, ErrForbidden
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return ProjectView{}, err
	}
	if _, exists := state.Projects[projectID]; !exists {
		return ProjectView{}, ErrNotFound
	}
	if _, exists := state.Sessions[projectID][sessionID]; !exists {
		return ProjectView{}, ErrNotFound
	}
	state, err = s.projection.Commit(ctx, []journal.Event{{Kind: sessionAttachedKind, AggregateType: projectAggregate, AggregateID: projectID, Payload: sessionAttachedPayload{SessionID: sessionID}}}, func(state projectProjection) projectProjection {
		return cloneProjection(state)
	})
	if err != nil {
		return ProjectView{}, err
	}
	return s.view(ctx, state.Projects[projectID], state.Sessions[projectID])
}

func (s *Service) view(ctx context.Context, project Project, sessions map[string]SessionSummary) (ProjectView, error) {
	view := ProjectView{Project: cloneProject(project), Members: make([]Member, 0, len(project.WorkspaceIDs)), SessionIDs: make([]string, 0, len(sessions)), Sessions: make([]SessionSummary, 0, len(sessions))}
	for _, workspaceID := range project.WorkspaceIDs {
		member := Member{WorkspaceID: workspaceID, Available: false}
		registered, err := s.workspaces.Resolve(ctx, workspaceID)
		if err == nil {
			member.Available = true
			member.Name = registered.Name
		}
		view.Members = append(view.Members, member)
	}
	for sessionID, session := range sessions {
		view.SessionIDs = append(view.SessionIDs, sessionID)
		view.Sessions = append(view.Sessions, session)
	}
	sortStrings(view.SessionIDs)
	sort.Slice(view.Sessions, func(left, right int) bool { return view.Sessions[left].ID < view.Sessions[right].ID })
	return view, nil
}

func cleanInput(input ProjectInput) (ProjectInput, error) {
	name := strings.TrimSpace(input.Name)
	description := strings.TrimSpace(input.Description)
	if name == "" || utf8.RuneCountInString(name) > maxNameRunes || utf8.RuneCountInString(description) > maxDescriptionRunes {
		return ProjectInput{}, ErrInvalidInput
	}
	return ProjectInput{Name: name, Description: description}, nil
}

func reduceProject(state projectProjection, record journal.Record) (projectProjection, error) {
	next := cloneProjection(state)
	if record.AggregateType == "session" {
		if record.Kind != "session.created" && record.Kind != "session.archived" {
			return state, nil
		}
		var payload struct {
			ProjectID string `json:"project_id"`
			Title     string `json:"title"`
		}
		if err := json.Unmarshal(record.Payload, &payload); err != nil || payload.ProjectID == "" {
			return state, nil
		}
		if _, exists := next.Projects[payload.ProjectID]; !exists {
			return state, nil
		}
		if next.Sessions[payload.ProjectID] == nil {
			next.Sessions[payload.ProjectID] = make(map[string]SessionSummary)
		}
		summary := next.Sessions[payload.ProjectID][record.AggregateID]
		summary.ID = record.AggregateID
		if payload.Title != "" {
			summary.Title = payload.Title
		}
		if record.Kind == "session.created" {
			summary.State = "active"
		} else {
			summary.State = "archived"
		}
		next.Sessions[payload.ProjectID][record.AggregateID] = summary
		return next, nil
	}
	if record.AggregateType != projectAggregate {
		return state, nil
	}
	if !id.IsValid(record.AggregateID, "prj") {
		return state, errors.New("project: invalid identity")
	}
	switch record.Kind {
	case createdKind:
		if _, exists := next.Projects[record.AggregateID]; exists {
			return state, errors.New("project: duplicate creation")
		}
		var input ProjectInput
		if err := json.Unmarshal(record.Payload, &input); err != nil {
			return state, errors.New("project: invalid metadata")
		}
		clean, err := cleanInput(input)
		if err != nil {
			return state, err
		}
		next.Projects[record.AggregateID] = Project{ID: record.AggregateID, Name: clean.Name, Description: clean.Description, WorkspaceIDs: []string{}, CreatedAt: record.Timestamp, UpdatedAt: record.Timestamp}
		next.Order = append(next.Order, record.AggregateID)
	case updatedKind:
		project, exists := next.Projects[record.AggregateID]
		if !exists {
			return state, errors.New("project: update without creation")
		}
		var input ProjectInput
		if err := json.Unmarshal(record.Payload, &input); err != nil {
			return state, errors.New("project: invalid metadata")
		}
		clean, err := cleanInput(input)
		if err != nil {
			return state, err
		}
		project.Name = clean.Name
		project.Description = clean.Description
		project.UpdatedAt = record.Timestamp
		next.Projects[record.AggregateID] = project
	case memberAddedKind:
		project, exists := next.Projects[record.AggregateID]
		if !exists {
			return state, errors.New("project: membership without creation")
		}
		var payload memberAddedPayload
		if err := json.Unmarshal(record.Payload, &payload); err != nil || !id.IsValid(payload.WorkspaceID, "ws") || payload.Position < 0 || payload.Position > len(project.WorkspaceIDs) {
			return state, errors.New("project: invalid membership")
		}
		for _, existing := range project.WorkspaceIDs {
			if existing == payload.WorkspaceID {
				return state, errors.New("project: duplicate membership")
			}
		}
		project.WorkspaceIDs = append(project.WorkspaceIDs, "")
		copy(project.WorkspaceIDs[payload.Position+1:], project.WorkspaceIDs[payload.Position:])
		project.WorkspaceIDs[payload.Position] = payload.WorkspaceID
		project.UpdatedAt = record.Timestamp
		next.Projects[record.AggregateID] = project
	case memberRemovedKind:
		project, exists := next.Projects[record.AggregateID]
		if !exists {
			return state, errors.New("project: membership without creation")
		}
		var payload memberRemovedPayload
		if err := json.Unmarshal(record.Payload, &payload); err != nil {
			return state, errors.New("project: invalid membership")
		}
		position := -1
		for index, existing := range project.WorkspaceIDs {
			if existing == payload.WorkspaceID {
				position = index
			}
		}
		if position < 0 {
			return state, errors.New("project: missing membership")
		}
		project.WorkspaceIDs = append(project.WorkspaceIDs[:position], project.WorkspaceIDs[position+1:]...)
		project.UpdatedAt = record.Timestamp
		next.Projects[record.AggregateID] = project
	case workflowReplacedKind:
		project, exists := next.Projects[record.AggregateID]
		if !exists {
			return state, errors.New("project: workflow without creation")
		}
		var payload workflowPayload
		if err := json.Unmarshal(record.Payload, &payload); err != nil || !id.IsValid(payload.ConfigurationID, "cfg") || payload.Revision < 1 {
			return state, errors.New("project: invalid workflow")
		}
		project.ConfigurationID = payload.ConfigurationID
		project.ConfigurationRevision = payload.Revision
		project.ActiveConfigurationID = payload.ConfigurationID
		project.ActiveRevision = payload.Revision
		project.UpdatedAt = record.Timestamp
		next.Projects[record.AggregateID] = project
	case sessionAttachedKind:
		if _, exists := next.Projects[record.AggregateID]; !exists {
			return state, errors.New("project: session attachment without creation")
		}
		var payload sessionAttachedPayload
		if err := json.Unmarshal(record.Payload, &payload); err != nil || payload.SessionID == "" {
			return state, errors.New("project: invalid session attachment")
		}
		if next.Sessions[record.AggregateID] == nil {
			next.Sessions[record.AggregateID] = make(map[string]SessionSummary)
		}
		if _, exists := next.Sessions[record.AggregateID][payload.SessionID]; !exists {
			return state, errors.New("project: unknown session attachment")
		}
		project := next.Projects[record.AggregateID]
		project.UpdatedAt = record.Timestamp
		next.Projects[record.AggregateID] = project
	default:
		return state, errors.New("project: unknown event")
	}
	return next, nil
}

func cloneProjection(state projectProjection) projectProjection {
	next := projectProjection{Projects: make(map[string]Project, len(state.Projects)), Order: append([]string(nil), state.Order...), Sessions: make(map[string]map[string]SessionSummary, len(state.Sessions))}
	for key, project := range state.Projects {
		next.Projects[key] = cloneProject(project)
	}
	for projectID, sessions := range state.Sessions {
		next.Sessions[projectID] = make(map[string]SessionSummary, len(sessions))
		for sessionID, session := range sessions {
			next.Sessions[projectID][sessionID] = session
		}
	}
	return next
}

func cloneProject(project Project) Project {
	project.WorkspaceIDs = append([]string{}, project.WorkspaceIDs...)
	return project
}

func sortStrings(values []string) {
	for index := 1; index < len(values); index++ {
		for current := index; current > 0 && values[current] < values[current-1]; current-- {
			values[current], values[current-1] = values[current-1], values[current]
		}
	}
}
