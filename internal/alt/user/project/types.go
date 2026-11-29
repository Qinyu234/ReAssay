package project

import (
	"errors"

	"reassay/internal/alt/kernel/clock"
)

var (
	ErrNotFound     = errors.New("project: not found")
	ErrForbidden    = errors.New("project: forbidden")
	ErrInvalidInput = errors.New("project: invalid input")
	ErrConflict     = errors.New("project: conflict")
)

type ProjectInput struct {
	Name        string
	Description string
}

type Member struct {
	WorkspaceID string `json:"workspace_id"`
	Available   bool   `json:"available"`
	Name        string `json:"name,omitempty"`
}

type SessionSummary struct {
	ID    string `json:"id"`
	Title string `json:"title"`
	State string `json:"state"`
}

type Project struct {
	ID                    string          `json:"id"`
	Name                  string          `json:"name"`
	Description           string          `json:"description,omitempty"`
	WorkspaceIDs          []string        `json:"workspace_ids"`
	CreatedAt             clock.Timestamp `json:"created_at"`
	UpdatedAt             clock.Timestamp `json:"updated_at"`
	ConfigurationID       string          `json:"configuration_id,omitempty"`
	ConfigurationRevision int             `json:"configuration_revision,omitempty"`
	ActiveConfigurationID string          `json:"active_configuration_id,omitempty"`
	ActiveRevision        int             `json:"active_revision,omitempty"`
}

type ProjectView struct {
	Project
	Members    []Member         `json:"members"`
	SessionIDs []string         `json:"session_ids"`
	Sessions   []SessionSummary `json:"sessions"`
}

type projectProjection struct {
	Projects map[string]Project                   `json:"projects"`
	Order    []string                             `json:"order"`
	Sessions map[string]map[string]SessionSummary `json:"sessions"`
}

type metadataPayload struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type memberAddedPayload struct {
	WorkspaceID string `json:"workspace_id"`
	Position    int    `json:"position"`
}

type memberRemovedPayload struct {
	WorkspaceID string `json:"workspace_id"`
}

type workflowPayload struct {
	ConfigurationID string `json:"configuration_id"`
	Revision        int    `json:"revision"`
}

type sessionAttachedPayload struct {
	SessionID string `json:"session_id"`
}
