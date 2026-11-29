package tape

import (
	"context"
	"encoding/json"
	"errors"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/clock"
	"reassay/internal/alt/kernel/provider"
)

type State string

const (
	StateActive   State = "active"
	StateArchived State = "archived"
	StatePurged   State = "purged"
)

type Status = string

const (
	StatusRunning         Status = "running"
	StatusResponded       Status = "responded"
	StatusFailed          Status = "failed"
	StatusDeliveryUnknown Status = "delivery_unknown"
)

const (
	sessionAggregate       = "session"
	createdKind            = "session.created"
	archivedKind           = "session.archived"
	purgedKind             = "session.purged"
	userMessageKind        = "message.user"
	assistantMessageKind   = "message.assistant"
	noteKind               = "note"
	contextKind            = "context"
	turnStartedKind        = "turn.started"
	turnSentKind           = "turn.sent"
	turnReceivedKind       = "turn.received"
	turnRespondedKind      = "turn.responded"
	turnFailedKind         = "turn.failed"
	toolCallKind           = "tool.call"
	toolResultKind         = "tool.result"
	workspaceOperationKind = "workspace.operation"
	maxContentBytes        = 1 << 20
	defaultReadLimit       = 100
	maxReadLimit           = 1000
	defaultGrepLimit       = 100
	maxGrepLimit           = 100
)

var (
	ErrNotFound     = errors.New("session: not found")
	ErrForbidden    = errors.New("session: forbidden")
	ErrArchived     = errors.New("session: archived")
	ErrStale        = errors.New("session: stale sequence")
	ErrInvalidInput = errors.New("session: invalid input")
	ErrConflict     = errors.New("session: conflict")
	ErrSendActive   = errors.New("session: send active")
)

type Session struct {
	ID          string           `json:"id"`
	Title       string           `json:"title"`
	ProjectID   string           `json:"project_id,omitempty"`
	WorkspaceID string           `json:"workspace_id,omitempty"`
	ParentID    string           `json:"parent_id,omitempty"`
	LineageKind string           `json:"lineage_kind,omitempty"`
	LineageSeq  uint64           `json:"lineage_seq,omitempty"`
	State       State            `json:"state"`
	NextSeq     uint64           `json:"next_seq"`
	CreatedAt   clock.Timestamp  `json:"created_at"`
	ArchivedAt  *clock.Timestamp `json:"archived_at,omitempty"`
}

type Event struct {
	ID        string          `json:"id"`
	SessionID string          `json:"session_id"`
	Seq       uint64          `json:"seq"`
	TurnID    string          `json:"turn_id,omitempty"`
	Kind      string          `json:"kind"`
	Timestamp clock.Timestamp `json:"timestamp"`
	Payload   json.RawMessage `json:"payload"`
}

type EventRange struct {
	After uint64
	Limit int
}

type SessionView struct {
	Session
	Events    []Event `json:"events"`
	NextAfter uint64  `json:"next_after"`
}

type Match struct {
	Event   Event  `json:"event"`
	Excerpt string `json:"excerpt"`
}

type CreateInput struct {
	Title       string
	ProjectID   string
	WorkspaceID string
	ParentID    string
	LineageKind string
	LineageSeq  uint64
}

type AppendInput struct {
	ExpectedSeq uint64
	Kind        string
	Content     string
}

type SendInput struct {
	ExpectedSeq           uint64
	IdempotencyKey        string
	ConfigurationID       string
	ConfigurationRevision int
	WorkspaceID           string
	Content               string
}

type Failure struct {
	Stage   string `json:"stage"`
	Outcome string `json:"outcome"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type Turn struct {
	ID                    string           `json:"id"`
	SessionID             string           `json:"session_id"`
	IdempotencyKeyHash    string           `json:"idempotency_key_hash"`
	RequestHash           string           `json:"request_hash"`
	BoundarySeq           uint64           `json:"boundary_seq"`
	ConfigurationID       string           `json:"configuration_id"`
	ConfigurationRevision int              `json:"configuration_revision"`
	WorkspaceID           string           `json:"workspace_id,omitempty"`
	Status                Status           `json:"status"`
	StartedAt             clock.Timestamp  `json:"started_at"`
	FinishedAt            *clock.Timestamp `json:"finished_at,omitempty"`
	Failure               *Failure         `json:"failure,omitempty"`
}

type eventPayload struct {
	ID                    string `json:"id"`
	Seq                   uint64 `json:"seq"`
	Title                 string `json:"title,omitempty"`
	ProjectID             string `json:"project_id,omitempty"`
	WorkspaceID           string `json:"workspace_id,omitempty"`
	ParentID              string `json:"parent_id,omitempty"`
	LineageKind           string `json:"lineage_kind,omitempty"`
	LineageSeq            uint64 `json:"lineage_seq,omitempty"`
	Content               string `json:"content,omitempty"`
	TurnID                string `json:"turn_id,omitempty"`
	KeyHash               string `json:"key_hash,omitempty"`
	RequestHash           string `json:"request_hash,omitempty"`
	BoundarySeq           uint64 `json:"boundary_seq,omitempty"`
	ConfigurationID       string `json:"configuration_id,omitempty"`
	ConfigurationRevision int    `json:"configuration_revision,omitempty"`
	Outcome               string `json:"outcome,omitempty"`
	Stage                 string `json:"stage,omitempty"`
	Code                  string `json:"code,omitempty"`
	Message               string `json:"message,omitempty"`
	ToolCallID            string `json:"tool_call_id,omitempty"`
	Name                  string `json:"name,omitempty"`
	Arguments             string `json:"arguments,omitempty"`
	OperationID           string `json:"operation_id,omitempty"`
}

type tapeProjection struct {
	Sessions map[string]*tapeState `json:"sessions"`
	Order    []string              `json:"order"`
}

type tapeState struct {
	Session  Session             `json:"session"`
	Events   []Event             `json:"events"`
	EventIDs map[string]struct{} `json:"event_ids"`
	Turns    map[string]Turn     `json:"turns"`
	TurnIDs  map[string]struct{} `json:"turn_ids"`
	Keys     map[string]string   `json:"keys"`
}

type ToolResult struct {
	Content     string `json:"content"`
	OperationID string `json:"operation_id,omitempty"`
}

type ToolExecutor func(context.Context, access.Caller, provider.ToolCall) (ToolResult, access.Decision, error)

type TraceContextKey struct{}

func WithTraceparent(ctx context.Context, value string) context.Context {
	return context.WithValue(ctx, TraceContextKey{}, value)
}

func Traceparent(ctx context.Context) string {
	value, _ := ctx.Value(TraceContextKey{}).(string)
	return value
}

type Tape = Session
type TapeView = SessionView
