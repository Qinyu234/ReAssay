package tape

import (
	"encoding/json"
	"errors"

	"reassay/internal/kernel/clock"
)

type State string

const (
	StateActive   State = "active"
	StateArchived State = "archived"
)

type Status = string

const (
	StatusRunning         Status = "running"
	StatusResponded       Status = "responded"
	StatusFailed          Status = "failed"
	StatusDeliveryUnknown Status = "delivery_unknown"
)

const (
	sessionAggregate  = "session"
	sessionIDPrefix   = "ses"
	eventIDPrefix     = "evt"
	turnIDPrefix      = "turn"
	workspaceIDPrefix = "ws"
	projectIDPrefix   = "prj"

	configurationIDPrefix  = "cfg"
	operationIDPrefix      = "op"
	createdKind            = "tape.created"
	archivedKind           = "tape.archived"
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

	maxTitleRunes         = 200
	maxContentBytes       = 1 << 20
	maxQueryRunes         = 256
	maxKeyRunes           = 256
	hashHexRunes          = 64
	maxToolSourceBytes    = 64 << 10
	maxToolArgumentsBytes = 256 << 10
	maxToolSummaryBytes   = 4 << 10
	excerptRunes          = 160
	defaultReadLimit      = 100
	maxReadLimit          = 1000
	defaultGrepLimit      = 100
	maxGrepLimit          = 100
)

const (
	stageValidation       = "validation"
	stageHandoff          = "handoff"
	stageDelivery         = "delivery"
	stageProviderResponse = "provider_response"
	stageProtocol         = "protocol"
	stageTool             = "tool"
	stageCancelled        = "cancelled"
)

const (
	outcomeNotSent         = "not_sent"
	outcomeDeliveryUnknown = "delivery_unknown"
	outcomeReceived        = "received"
	outcomeResponded       = "responded"
	outcomeFailed          = "failed"
)

const (
	codeNotSent       = "not_sent"
	codeTimeout       = "timeout"
	codeRejected      = "rejected"
	codeUnavailable   = "unavailable"
	codeProtocol      = "protocol"
	codeCancelled     = "cancelled"
	codeInvalidTool   = "invalid_tool"
	codeToolFailed    = "tool_failed"
	codeMaxToolRounds = "max_tool_rounds"
	codeForbidden     = "forbidden"
	codeNotFound      = "not_found"
	codeArchived      = "archived"
	codeValidation    = "validation"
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
	State       State            `json:"state"`
	NextSeq     uint64           `json:"next_seq"`
	CreatedAt   clock.Timestamp  `json:"created_at"`
	ArchivedAt  *clock.Timestamp `json:"archived_at,omitempty"`
	ParentID    string           `json:"parent_id,omitempty"`
	LineageKind string           `json:"lineage_kind,omitempty"`
	LineageSeq  int              `json:"lineage_seq,omitempty"`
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
	Events []Event `json:"events"`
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
	LineageSeq  int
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

type sessionState struct {
	session  Session
	events   []Event
	eventIDs map[string]struct{}
	turnIDs  map[string]struct{}
}

type turnState struct {
	turn        Turn
	keyHash     string
	requestHash string
	active      bool
}
