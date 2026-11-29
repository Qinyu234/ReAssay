package project

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"reassay/internal/kernel/clock"
)

const (
	projectAggregate  = "project"
	projectIDPrefix   = "prj"
	workspaceIDPrefix = "ws"

	createdKind       = "project.created"
	updatedKind       = "project.updated"
	memberAddedKind   = "project.member_added"
	memberRemovedKind = "project.member_removed"

	maxNameRunes        = 120
	maxDescriptionRunes = 2000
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

type Project struct {
	ID                   string          `json:"id"`
	Name                 string          `json:"name"`
	Description          string          `json:"description,omitempty"`
	WorkspaceIDs         []string        `json:"workspace_ids"`
	CreatedAt            clock.Timestamp `json:"created_at"`
	UpdatedAt            clock.Timestamp `json:"updated_at"`
	ConfigurationID      string          `json:"configuration_id,omitempty"`
	ConfigurationRevision int            `json:"configuration_revision,omitempty"`
	SessionIDs           []string        `json:"session_ids,omitempty"`
}

type ProjectView struct {
	Project
	Members  []Member      `json:"members"`
	Sessions []SessionRef  `json:"sessions,omitempty"`
}

type projectState struct {
	ID                   string
	Name                 string
	Description          string
	WorkspaceIDs         []string
	CreatedAt            clock.Timestamp
	UpdatedAt            clock.Timestamp
	ConfigurationID      string
	ConfigurationRevision int
	SessionIDs           []string
}

func cleanInput(in ProjectInput) (ProjectInput, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) > maxNameRunes {
		return ProjectInput{}, fmt.Errorf("%w: name must contain 1..%d characters", ErrInvalidInput, maxNameRunes)
	}
	description := strings.TrimSpace(in.Description)
	if utf8.RuneCountInString(description) > maxDescriptionRunes {
		return ProjectInput{}, fmt.Errorf("%w: description must not exceed %d characters", ErrInvalidInput, maxDescriptionRunes)
	}
	return ProjectInput{Name: name, Description: description}, nil
}

func validMetadata(name, description string) bool {
	return name != "" && strings.TrimSpace(name) == name &&
		strings.TrimSpace(description) == description &&
		utf8.RuneCountInString(name) <= maxNameRunes &&
		utf8.RuneCountInString(description) <= maxDescriptionRunes
}
