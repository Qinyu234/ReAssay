package project

import (
	"context"
	"errors"
	"fmt"

	"reassay/internal/user/workspace"
)

func (s *Service) viewLocked(ctx context.Context, state *projectState) (ProjectView, error) {
	view := ProjectView{
		Project:  cloneProject(*state),
		Members:  make([]Member, 0, len(state.WorkspaceIDs)),
		Sessions: make([]SessionRef, 0, len(state.SessionIDs)),
	}
	for _, sessionID := range state.SessionIDs {
		view.Sessions = append(view.Sessions, SessionRef{ID: sessionID})
	}
	for _, workspaceID := range state.WorkspaceIDs {
		member := Member{WorkspaceID: workspaceID}
		ws, err := s.workspaces.Resolve(ctx, workspaceID)
		switch {
		case err == nil:
			member.Available = true
			member.Name = ws.Name
		case errors.Is(err, workspace.ErrNotFound):

		default:
			return ProjectView{}, fmt.Errorf("project: resolve member %s: %w", workspaceID, err)
		}
		view.Members = append(view.Members, member)
	}
	return view, nil
}

func cloneProject(state projectState) Project {
	ids := make([]string, len(state.WorkspaceIDs))
	copy(ids, state.WorkspaceIDs)
	return Project{
		ID:                   state.ID,
		Name:                 state.Name,
		Description:          state.Description,
		WorkspaceIDs:         ids,
		CreatedAt:            state.CreatedAt,
		UpdatedAt:            state.UpdatedAt,
		ConfigurationID:      state.ConfigurationID,
		ConfigurationRevision: state.ConfigurationRevision,
		SessionIDs:           append([]string(nil), state.SessionIDs...),
	}
}
