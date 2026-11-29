package api

import (
	"context"
	"errors"
	"net/http"
	"sync"
	"time"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/configuration"
	"reassay/internal/alt/kernel/journal"
	"reassay/internal/alt/kernel/secret"
	"reassay/internal/alt/kernel/tape"
	"reassay/internal/alt/user/project"
	"reassay/internal/alt/user/telemetry"
	"reassay/internal/alt/user/workspace"
)

type Options struct {
	Root            string
	Token           string
	Version         string
	TurnRunDeadline time.Duration
}

type Server struct {
	token           string
	version         string
	turnRunDeadline time.Duration
	store           *journal.Store
	vault           *secret.Vault
	workspaces      *workspace.Service
	projects        *project.Service
	configurations  *configuration.Service
	tapes           *tape.Service
	telemetry       *telemetry.Recorder
	handler         http.Handler
	closeOnce       sync.Once
	closeErr        error
}

type callerContextKey struct{}

type workspaceContextKey struct{}

type apiFailure struct {
	code    string
	status  int
	message string
	cause   error
}

func (f *apiFailure) Error() string {
	return f.message
}

func (f *apiFailure) Unwrap() error {
	return f.cause
}

func failure(code string, status int, message string) *apiFailure {
	return &apiFailure{code: code, status: status, message: message}
}

func contextWithCaller(ctx context.Context, caller access.Caller) context.Context {
	return context.WithValue(ctx, callerContextKey{}, caller)
}

func callerFromContext(ctx context.Context) access.Caller {
	caller, ok := ctx.Value(callerContextKey{}).(access.Caller)
	if !ok {
		return access.Caller{}
	}
	return caller
}

func workspaceFromContext(ctx context.Context) string {
	value, _ := ctx.Value(workspaceContextKey{}).(string)
	return value
}

var errRequestBody = errors.New("invalid JSON request body")

type createWorkspaceInput struct {
	Name string `json:"name"`
	Root string `json:"root"`
}

type workspaceOperationInput struct {
	Source string `json:"source"`
}

type createProjectInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type projectMemberInput struct {
	WorkspaceID string `json:"workspace_id"`
	Position    int    `json:"position"`
}

type projectWorkflowInput struct {
	ConfigurationID string `json:"configuration_id"`
	Revision        int    `json:"revision"`
}

type createConfigurationInput struct {
	Name     string                      `json:"name"`
	Revision configuration.RevisionInput `json:"revision"`
}

type createSessionInput struct {
	Title       string `json:"title"`
	ProjectID   string `json:"project_id"`
	WorkspaceID string `json:"workspace_id"`
	ParentID    string `json:"parent_id"`
	LineageKind string `json:"lineage_kind"`
	LineageSeq  uint64 `json:"lineage_seq"`
}

type appendSessionInput struct {
	ExpectedSeq uint64 `json:"expected_seq"`
	Kind        string `json:"kind"`
	Content     string `json:"content"`
}

type sendSessionInput struct {
	ExpectedSeq           uint64 `json:"expected_seq"`
	IdempotencyKey        string `json:"idempotency_key"`
	ConfigurationID       string `json:"configuration_id"`
	ConfigurationRevision int    `json:"configuration_revision"`
	WorkspaceID           string `json:"workspace_id"`
	Content               string `json:"content"`
}
