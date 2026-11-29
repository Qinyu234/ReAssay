# Session and Provider Contract

Status: module 4 implementation contract. Read `FOUNDATION.md`,
`PROJECT_CONFIGURATION.md`, and `WORKSPACE.md` first.

## 1. Session domain

Module 4b creates the core types, replay, and the public operations `create`,
`append`, `read`, `grep`, `archive`, and `get/list`. Module 4c adds `send`, turns,
and tools using this service state:

```go
type Service struct {
    st            *store.Store
    configurations *configuration.Service
    workspaces    *workspace.Service
    projects      *project.Service
    providers     *provider.Factory
    mu            sync.RWMutex
    sessions      map[string]*sessionState
    turns         map[string]*turnState
    order         []string
    locks         map[string]*sync.Mutex
}
```

Module 4b leaves `configurations`, `workspaces`, `projects`, and `providers`
fields available without using them. Module 4c uses configuration/workspace/
provider fields for send; Project remains reference-only metadata. Do not
redeclare the struct in module 4c.

```go
type State string

const (
    StateActive   State = "active"
    StateArchived State = "archived"
)

type Session struct {
    ID           string           `json:"id"`
    Title        string           `json:"title"`
    ProjectID    string           `json:"project_id,omitempty"`
    WorkspaceID  string           `json:"workspace_id,omitempty"`
    State        State            `json:"state"`
    NextSeq      uint64           `json:"next_seq"` // next sequence to assign; first event is 1
    CreatedAt    clock.Timestamp  `json:"created_at"`
    ArchivedAt   *clock.Timestamp `json:"archived_at,omitempty"`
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
}

type AppendInput struct {
    ExpectedSeq uint64
    Kind        string // message.user | note | context
    Content     string
}

type SendInput struct {
    ExpectedSeq           uint64
    IdempotencyKey        string
    ConfigurationID       string
    ConfigurationRevision int
    WorkspaceID           string // optional override; caller must be authorized
    Content               string // user message appended at the fixed boundary
}

`Content` follows the Append content rule: nonempty after trimming and at most
1 MiB. `IdempotencyKey` is opaque, 1..256 characters, and never stored raw.

type Failure struct {
    Stage  string `json:"stage"` // validation, handoff, delivery, provider_response, protocol, tool, cancelled
    Outcome string `json:"outcome"` // not_sent, delivery_unknown, received, responded, failed
    Code   string `json:"code"`
    Message string `json:"message"`
}

type Turn struct {
    ID                  string           `json:"id"`
    SessionID           string           `json:"session_id"`
    IdempotencyKeyHash  string           `json:"idempotency_key_hash"`
    RequestHash         string           `json:"request_hash"`
    BoundarySeq         uint64           `json:"boundary_seq"`
    ConfigurationID     string           `json:"configuration_id"`
    ConfigurationRevision int             `json:"configuration_revision"`
    WorkspaceID         string           `json:"workspace_id,omitempty"`
    Status              string           `json:"status"` // running, responded, failed, delivery_unknown
    StartedAt           clock.Timestamp  `json:"started_at"`
    FinishedAt          *clock.Timestamp `json:"finished_at,omitempty"`
    Failure             *Failure         `json:"failure,omitempty"`
}
```

Journal aggregate type is `session`. Event kinds:

- `session.created`
- `message.user`
- `message.assistant`
- `note`
- `context`
- `turn.started`
- `turn.sent`
- `turn.received`
- `turn.responded`
- `turn.failed`
- `tool.call`
- `tool.result`
- `workspace.operation`
- `session.archived`

`Session`, `Turn`, and `Event` returned by the service are defensive copies.

## 2. Service API

```go
type Service struct { /* private */ }

func New(st *store.Store, configurations *configuration.Service, workspaces *workspace.Service, projects *project.Service, providers *provider.Factory) (*Service, error)
func (s *Service) Create(ctx context.Context, caller access.Caller, in CreateInput) (Session, error)
func (s *Service) List(ctx context.Context, caller access.Caller) ([]Session, error)
func (s *Service) Append(ctx context.Context, caller access.Caller, sessionID string, in AppendInput) (Event, error)
func (s *Service) Send(ctx context.Context, caller access.Caller, sessionID string, in SendInput) (Turn, error)
func (s *Service) Archive(ctx context.Context, caller access.Caller, sessionID string) (Session, error)
func (s *Service) Read(ctx context.Context, caller access.Caller, sessionID string, in EventRange) (SessionView, error)
func (s *Service) Grep(ctx context.Context, caller access.Caller, sessionID, query string, limit int) ([]Match, error)
func (s *Service) Get(ctx context.Context, caller access.Caller, sessionID string) (Session, error)
```

Errors: `ErrNotFound`, `ErrForbidden`, `ErrArchived`, `ErrStale`,
`ErrInvalidInput`, `ErrConflict`, `ErrSendActive`.

## 3. Operation rules

### Create

- Server assigns identity, creation time, active state, and empty tape.
- Title is trimmed, nonempty, at most 200 characters.
- Optional Project/Workspace references must resolve. References do not grant
  Workspace access.
- Append `session.created` as sequence 1.

### Append

- Requires Write access and `ExpectedSeq == session.NextSeq-1`.
- Only `message.user`, `note`, and `context` are public append kinds.
- Content is nonempty and at most 1 MiB.
- Server assigns event ID, sequence, and HLC timestamp.
- Reject after archive. A mismatch is `ErrStale` and appends nothing.

### Send

1. Lock the Session; reject archived, active-send, stale boundary, invalid input,
   or unauthorized Configuration/Workspace.
2. Resolve the exact immutable Configuration revision.
3. Compute SHA-256 hashes of the idempotency key and normalized request. Never
   store the raw key.
4. If the key already exists:
   - same request hash: return the existing Turn without another provider call;
   - different request hash: `ErrConflict`;
   - still running: `ErrSendActive`.
5. Append `message.user` with the supplied content, then `turn.started` with the
   fixed boundary. Boundary includes both events and excludes every later append.
6. Mark the Turn running, release the Session lock, and build an immutable
   authorized context snapshot from events `<= BoundarySeq`.
7. Append `turn.sent` immediately before invoking the provider. This records
   handoff, not delivery.
8. Invoke the provider outside the Session lock.
9. Record `turn.received` only when the provider returns a response. Record
   `message.assistant` and `turn.responded` for success.
10. On failure append `turn.failed`; never fabricate an assistant response.
11. Clear the active-send marker only after the terminal turn event is committed.

An append with the pre-send `ExpectedSeq` that arrives after step 5 is stale and
is rejected. It is not moved to the active or a later turn.

#### Send validation and idempotency

Send checks authorization, archived state, and an existing active turn before
anything is appended. It resolves the exact Configuration revision using an
internal admin caller; the Configuration is reference-only metadata and does
not grant its own permission. The effective Workspace is `WorkspaceID` from the
input when supplied, otherwise the Session's registered Workspace. When an
effective Workspace exists, the caller must hold Workspace Write and the
Workspace must resolve. Before every provider round both Session Write and the
effective Workspace Write are rechecked.

`key_hash` is lowercase hex SHA-256 of the raw idempotency key. `request_hash`
is lowercase hex SHA-256 of canonical JSON over exactly `{session_id, content,
configuration_id, configuration_revision, workspace_id}`; `ExpectedSeq` and the
raw key are excluded so a retry with the original boundary stays the same
request. Both hashes are persisted in `turn.started`; the raw key and raw
request are never journaled.

Idempotency lookup runs before the boundary check. A known `(key_hash,
request_hash)` pair returns the stored Turn without a provider call even when
the original `ExpectedSeq` is now stale. A different `request_hash` for the
same key yields `ErrConflict`. A turn with no terminal event yields
`ErrSendActive`. A new send then requires `ExpectedSeq == NextSeq-1`; mismatch
is `ErrStale` and appends nothing.

#### Persistent turn evidence

Every `turn.*`, `tool.*`, and `workspace.operation` event carries `id`, `seq`,
and `turn_id`. Additional payload fields are:

- `message.user`: `content` only, with no `turn_id`.
- `turn.started`: `key_hash`, `request_hash`, `boundary_seq`,
  `configuration_id`, `configuration_revision`, optional `workspace_id`.
  `boundary_seq` equals the sequence of `turn.started`.
- `turn.sent`, `turn.received`: identity fields only.
- `message.assistant`: `content` with `turn_id`.
- `turn.responded`: `outcome` = `responded`.
- `turn.failed`: `stage`, `outcome`, `code`, `message`.
- `tool.call`: `tool_call_id`, `name`, `arguments`.
- `tool.result`: `tool_call_id`, `content`.
- `workspace.operation`: `operation_id` only; never backup or quarantine paths.

Replay reconstructs Turns from this evidence and fails closed on a missing or
malformed hash, a `boundary_seq` that does not match its event, an invalid
Configuration ID or revision, an unknown turn reference, a second terminal
event for one Turn, or an invalid operation ID. A Turn without a terminal event
is active after restart, so retry and archive return `ErrSendActive`.

Provider and tool failures map to `turn.failed` as follows:

| Cause | Stage | Outcome | Code |
|---|---|---|---|
| `provider.Error{NotSent}` | `handoff` | `not_sent` | `not_sent` |
| `provider.Error{Timeout}` | `delivery` | `delivery_unknown` | `timeout` |
| `provider.Error{Rejected}` | `delivery` | `received` | `rejected` |
| `provider.Error{Unavailable}` | `delivery` | `received` | `unavailable` |
| `provider.Error{Protocol}` | `provider_response` | `received` | `protocol` |
| context cancellation | `cancelled` | `failed` | `cancelled` |
| invalid tool or tool failure | `tool` | `failed` | `invalid_tool` / `tool_failed` |
| round limit exceeded | `tool` | `failed` | `max_tool_rounds` |

`turn.received` is recorded only when the provider returns a Response. No
assistant message is fabricated on failure. Failure messages are bounded and
contain no credentials, headers, raw key, or host path.

#### Tool loop evidence

When the revision enables Workspace tools and an effective Workspace exists,
the request exposes exactly one `workspace_exec` tool. Tool-call IDs and names
are provider evidence; only `workspace_exec` is accepted. Arguments are strict
JSON with exactly one nonempty `source` string of at most 64 KiB. `tool.call`
is appended before a mutation and `tool.result` after execution; a returned
operation ID gets its own `workspace.operation` event. Tool results are bounded
to 4 KiB summaries containing status, stage indexes, command names, and failure
codes only. A bounded tool failure is fed back to the model for recovery;
exceeding `MaxToolRounds` appends `turn.failed` with stage `tool`. Cancellation
stops new rounds and records stage `cancelled` using a detached context for the
journal append.

### Archive

- Reject while a send is active with `ErrSendActive`.
- Append terminal `session.archived`, set state archived, and seal the tape.
- Later append/send fail. Read, grep, and get remain available.

### Read and grep

- Read is ordered by Session sequence. Default limit 100, maximum 1000.
- Grep uses case-insensitive literal substring matching, not regex. Query is
  1..256 characters. Default/maximum results are 100.
- Excerpts are bounded to 160 characters around the first match.
- Neither operation mutates state or sequence numbers.

## 4. Context and authorization

The effective model context contains:

- the Configuration revision's system prompt;
- prior `message.user` and `message.assistant` events up to the fixed boundary;
- prior `tool.result` events as tool messages;
- no secrets, raw idempotency keys, internal failures, or unrelated Sessions.

Before each provider round, recheck Session Write access and, when present,
Workspace access. Foundation grants are immutable during a call, but the check
remains explicit so a future grant source can change.

The provider request records Configuration ID/revision in the Turn, not in a
provider-specific Session event.

## 5. Provider boundary

There are two real adapters, so an interface is justified.

```go
package provider

type Role string
const (
    RoleSystem Role = "system"
    RoleUser Role = "user"
    RoleAssistant Role = "assistant"
    RoleTool Role = "tool"
)

type Message struct {
    Role       Role     `json:"role"`
    Content    string   `json:"content"`
    ToolCallID string   `json:"tool_call_id,omitempty"`
}

type ToolCall struct {
    ID        string `json:"id"`
    Name      string `json:"name"`
    Arguments string `json:"arguments"`
}

type Response struct {
    Content      string     `json:"content"`
    ToolCalls    []ToolCall `json:"tool_calls,omitempty"`
    FinishReason string     `json:"finish_reason,omitempty"`
}

type Request struct {
    Model       string    `json:"model"`
    System      string    `json:"system,omitempty"`
    Messages    []Message `json:"messages"`
    Tools       []Tool    `json:"tools,omitempty"`
    Temperature *float64  `json:"temperature,omitempty"`
    MaxTokens   *int      `json:"max_tokens,omitempty"`
    Traceparent string    `json:"traceparent,omitempty"`
}

type Tool struct {
    Name        string         `json:"name"`
    Description string         `json:"description"`
    Parameters  map[string]any `json:"parameters"`
}

type Client interface {
    Chat(context.Context, Request) (Response, error)
}

type ErrorKind string
const (
    NotSent ErrorKind = "not_sent"
    Rejected ErrorKind = "rejected"
    Timeout ErrorKind = "timeout"
    Unavailable ErrorKind = "unavailable"
    Protocol ErrorKind = "protocol"
)

type Error struct {
    Kind       ErrorKind
    StatusCode int
    Message    string
    Err        error
}

func (e *Error) Error() string
func (e *Error) Unwrap() error

type Factory struct { /* private */ }
func NewFactory() *Factory
func (f *Factory) New(settings configuration.ProviderSettings) (Client, error)
```

### Mock adapter

- Deterministic and offline.
- Returns `mock: ` plus the last user/tool message content, bounded to 4 KiB.
- No tool calls.
- Used for tests and local development without credentials.

### OpenAI-compatible adapter

- Reads the credential from `settings.APIKeyEnv` at client creation. A missing
  or empty environment-variable name, or a missing value, returns
  `provider.Error{Kind: NotSent}` without a request. Base URLs with a query or
  fragment are rejected.
- Calls `POST <base_url>/chat/completions` with JSON and Bearer authentication.
- Honors context cancellation/deadline.
- A timeout or connection failure after request handoff is `Timeout`, treated by
  Session as delivery-unknown.
- HTTP 4xx is `Rejected`; 5xx is `Unavailable`. Both prove receipt but not a
  successful model response.
- Malformed success JSON is `Protocol`.
- Error messages are bounded and never include authorization headers, API keys,
  or raw response bodies.

## 6. Workspace tool loop

When the Configuration enables Workspace tools and a Workspace is selected,
expose one tool:

```json
{
  "name": "workspace_exec",
  "description": "Execute one restricted ReAssay filesystem command source in the selected Workspace.",
  "parameters": {
    "type": "object",
    "properties": {
      "source": { "type": "string" }
    },
    "required": ["source"],
    "additionalProperties": false
  }
}
```

- Maximum rounds is `ToolPolicy.MaxToolRounds`.
- Tool-call IDs and names are provider-supplied evidence. Only
  `workspace_exec` is accepted.
- Arguments are strict JSON with exactly one nonempty `source` string.
- Append `tool.call` before execution and `tool.result` after execution, including
  failures. A Workspace-changing call goes through `workspace.Service.Execute`.
- Append a separate `workspace.operation` reference event when an operation ID is
  returned. Do not embed backup/quarantine paths.
- A tool failure is returned to the model as a bounded tool result; the model may
  recover. Exceeding the round limit appends `turn.failed` with stage `tool`.
- Cancellation stops new rounds and records an explicit unresolved/failure event.

## 7. Required tests

- Session create/replay/defensive copies; reference validation and authorization.
- Append allowed kinds, bounds, stale rejection, archive sealing.
- Concurrent append versus send: exactly one wins the fixed boundary; late input
  is stale; provider snapshot excludes it.
- Idempotent retry returns one Turn; changed request conflicts; concurrent retry
  cannot duplicate provider work.
- Provider success, explicit rejection, timeout/delivery-unknown, malformed
  response, cancellation, missing credential.
- Distinct event evidence for user, handoff, receipt, response, tool call/result,
  Workspace operation, and failure.
- Context includes only events up to the boundary and contains no secret values.
- Tool loop authorization, invalid tool name/arguments, max rounds, Workspace
  mutation routed through Workspace service.
- Read ranges, grep literal behavior/excerpts, post-archive queries.
- Restart/replay rejects sequence gaps, duplicate sequences, events after archive,
  invalid turn references, and malformed payloads.
