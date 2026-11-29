package project

import (
	"context"
	"encoding/json"
	"fmt"

	"reassay/internal/kernel/id"
	"reassay/internal/kernel/journal"
)

type metadataPayload struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

type memberAddedPayload struct {
	WorkspaceID *string `json:"workspace_id"`
	Position    *int    `json:"position"`
}

type memberRemovedPayload struct {
	WorkspaceID *string `json:"workspace_id"`
}

func (s *Service) reloadLocked(ctx context.Context) error {
	records, err := s.st.Read(ctx, journal.Filter{AggregateType: projectAggregate})
	if err != nil {
		return fmt.Errorf("project: read journal: %w", err)
	}
	projects := make(map[string]*projectState, len(s.projects))
	var order []string
	for _, record := range records {
		if err := applyRecord(projects, &order, record); err != nil {
			return err
		}
	}
	s.projects = projects
	s.order = order
	return nil
}

func decodePayload(record journal.Record, target any) error {
	if len(record.Payload) == 0 {
		return corruptRecord(record, "empty payload")
	}
	if err := json.Unmarshal(record.Payload, target); err != nil {
		return corruptRecord(record, "invalid payload: %v", err)
	}
	return nil
}

func applyRecord(projects map[string]*projectState, order *[]string, record journal.Record) error {
	if !id.IsValid(record.AggregateID, projectIDPrefix) {
		return corruptRecord(record, "invalid project ID %q", record.AggregateID)
	}
	switch record.Kind {
	case createdKind:
		return applyCreated(projects, order, record)
	case updatedKind:
		return applyUpdated(projects, record)
	case memberAddedKind:
		return applyMemberAdded(projects, record)
	case memberRemovedKind:
		return applyMemberRemoved(projects, record)
	case workflowReplacedKind:
		return applyWorkflowReplaced(projects, record)
	case workspaceMigratedKind:
		return applyWorkspaceMigrated(projects, record)
	case sessionAttachedKind:
		return applySessionAttached(projects, record)
	default:
		return corruptRecord(record, "unknown project event %q", record.Kind)
	}
}

func applyWorkflowReplaced(projects map[string]*projectState, record journal.Record) error {
	var payload workflowPayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	if payload.ConfigurationID == nil || !id.IsValid(*payload.ConfigurationID, "cfg") || payload.Revision == nil || *payload.Revision < 1 {
		return corruptRecord(record, "project.workflow_replaced requires a valid configuration and revision")
	}
	state, ok := projects[record.AggregateID]
	if !ok {
		return corruptRecord(record, "project.workflow_replaced before project.created")
	}
	state.ConfigurationID = *payload.ConfigurationID
	state.ConfigurationRevision = *payload.Revision
	state.UpdatedAt = record.Timestamp
	return nil
}

func applyWorkspaceMigrated(projects map[string]*projectState, record journal.Record) error {
	var payload migrationPayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	if payload.FromWorkspaceID == nil || payload.ToWorkspaceID == nil || payload.Position == nil ||
		!id.IsValid(*payload.FromWorkspaceID, workspaceIDPrefix) || !id.IsValid(*payload.ToWorkspaceID, workspaceIDPrefix) {
		return corruptRecord(record, "project.workspace_migrated requires valid workspace ids and a position")
	}
	state, ok := projects[record.AggregateID]
	if !ok {
		return corruptRecord(record, "project.workspace_migrated before project.created")
	}
	index := -1
	for i, existing := range state.WorkspaceIDs {
		if existing == *payload.FromWorkspaceID {
			index = i
			break
		}
	}
	if index < 0 || *payload.Position != index {
		return corruptRecord(record, "project.workspace_migrated has a stale position")
	}
	for _, existing := range state.WorkspaceIDs {
		if existing == *payload.ToWorkspaceID {
			return corruptRecord(record, "project.workspace_migrated names an existing member")
		}
	}
	ids := make([]string, 0, len(state.WorkspaceIDs))
	ids = append(ids, state.WorkspaceIDs[:index]...)
	ids = append(ids, *payload.ToWorkspaceID)
	ids = append(ids, state.WorkspaceIDs[index+1:]...)
	state.WorkspaceIDs = ids
	state.UpdatedAt = record.Timestamp
	return nil
}

func applySessionAttached(projects map[string]*projectState, record journal.Record) error {
	var payload sessionPayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	if payload.SessionID == nil || *payload.SessionID == "" {
		return corruptRecord(record, "project.session_attached requires a session id")
	}
	state, ok := projects[record.AggregateID]
	if !ok {
		return corruptRecord(record, "project.session_attached before project.created")
	}
	for _, existing := range state.SessionIDs {
		if existing == *payload.SessionID {
			return corruptRecord(record, "project.session_attached names a duplicate session")
		}
	}
	state.SessionIDs = append(state.SessionIDs, *payload.SessionID)
	state.UpdatedAt = record.Timestamp
	return nil
}

func applyCreated(projects map[string]*projectState, order *[]string, record journal.Record) error {
	var payload metadataPayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	if payload.Name == nil || payload.Description == nil || !validMetadata(*payload.Name, *payload.Description) {
		return corruptRecord(record, "project.created requires a valid name and description")
	}
	if _, exists := projects[record.AggregateID]; exists {
		return corruptRecord(record, "duplicate project ID")
	}
	state := &projectState{
		ID:           record.AggregateID,
		Name:         *payload.Name,
		Description:  *payload.Description,
		WorkspaceIDs: []string{},
		CreatedAt:    record.Timestamp,
		UpdatedAt:    record.Timestamp,
	}
	projects[state.ID] = state
	*order = append(*order, state.ID)
	return nil
}

func applyUpdated(projects map[string]*projectState, record journal.Record) error {
	var payload metadataPayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	if payload.Name == nil || payload.Description == nil || !validMetadata(*payload.Name, *payload.Description) {
		return corruptRecord(record, "project.updated requires a valid name and description")
	}
	state, ok := projects[record.AggregateID]
	if !ok {
		return corruptRecord(record, "project.updated before project.created")
	}
	state.Name = *payload.Name
	state.Description = *payload.Description
	state.UpdatedAt = record.Timestamp
	return nil
}

func applyMemberAdded(projects map[string]*projectState, record journal.Record) error {
	var payload memberAddedPayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	if payload.WorkspaceID == nil || !id.IsValid(*payload.WorkspaceID, workspaceIDPrefix) || payload.Position == nil {
		return corruptRecord(record, "project.member_added requires a valid workspace_id and position")
	}
	state, ok := projects[record.AggregateID]
	if !ok {
		return corruptRecord(record, "project.member_added before project.created")
	}
	for _, existing := range state.WorkspaceIDs {
		if existing == *payload.WorkspaceID {
			return corruptRecord(record, "duplicate workspace member %q", *payload.WorkspaceID)
		}
	}
	position := *payload.Position
	if position < 0 {
		position = len(state.WorkspaceIDs)
	}
	if position > len(state.WorkspaceIDs) {
		return corruptRecord(record, "member position %d is out of range", *payload.Position)
	}
	ids := make([]string, 0, len(state.WorkspaceIDs)+1)
	ids = append(ids, state.WorkspaceIDs[:position]...)
	ids = append(ids, *payload.WorkspaceID)
	ids = append(ids, state.WorkspaceIDs[position:]...)
	state.WorkspaceIDs = ids
	state.UpdatedAt = record.Timestamp
	return nil
}

func applyMemberRemoved(projects map[string]*projectState, record journal.Record) error {
	var payload memberRemovedPayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	if payload.WorkspaceID == nil || !id.IsValid(*payload.WorkspaceID, workspaceIDPrefix) {
		return corruptRecord(record, "project.member_removed requires a valid workspace_id")
	}
	state, ok := projects[record.AggregateID]
	if !ok {
		return corruptRecord(record, "project.member_removed before project.created")
	}
	index := -1
	for i, existing := range state.WorkspaceIDs {
		if existing == *payload.WorkspaceID {
			index = i
			break
		}
	}
	if index < 0 {
		return corruptRecord(record, "project.member_removed names a non-member")
	}
	ids := make([]string, 0, len(state.WorkspaceIDs)-1)
	ids = append(ids, state.WorkspaceIDs[:index]...)
	ids = append(ids, state.WorkspaceIDs[index+1:]...)
	state.WorkspaceIDs = ids
	state.UpdatedAt = record.Timestamp
	return nil
}

func corruptRecord(record journal.Record, format string, args ...any) error {
	return fmt.Errorf("%w: record %d (%s): %s", journal.ErrCorrupt, record.Seq, record.Kind, fmt.Sprintf(format, args...))
}
