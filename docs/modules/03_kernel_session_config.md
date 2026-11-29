# Module 03 (Kernel Objects 2 & 3): `Session Tape` & `Configuration` (+ `provider`)

Code packages: `internal/kernel/session`, `internal/kernel/configuration`, `internal/kernel/provider`.

---

## 0. Terminology Resolution: Kernel `Session Tape` (`Tape`) vs. User-Space `Session (Thread / Lineage)`

Why did kernel `Session` and user-space `Session` feel inconsistent? Because they are two different levels of abstraction:
- **In Kernel Space (`internal/kernel/session`) — `Session Tape` (or simply `Tape`)**:
  A single, linear, append-only magnetic tape of events (`ses_...`) with a monotonic head position (`@ seq K`) and a fixed send boundary (`BoundarySeq`). A `Tape` never branches, never edits past events, and knows nothing about other tapes or Projects.
- **In User Space (`web/` & `internal/user/project`) — `Session` / `Thread` (`Session Lineage`)**:
  The conversational tree or DAG that a user interacts with during Vibe workflows. When the user forks (`fork` at `@ seq K`), compacts/continues into a new model (`inherit` / `compact`), or spawns a subagent (`sub`), user space creates a new kernel `Tape` and links them into a user-space **Session Lineage (`Thread`)**.

---

## 1. Object 3: `Configuration` (`internal/kernel/configuration`)

### 1.1 First-Principles Model
A `Configuration` (`cfg_...`) is a sequence of **immutable numbered revisions (`1..N`)** that simultaneously defines:
1. **Context-Engineering Traits**: `SystemPrompt`, `Persona`, `Skills`, and `Tools` (`ToolPolicy`).
2. **Built-in Tool Capability Construction (`ToolCap`)**: A Configuration revision compiles directly into the attenuated `access.ToolCap` handed to tools during `Send` (determining which verbs are mounted, which path globs are allowed, and whether external `T0b` tools require `PendingEscalation`).
3. **Credential Reference (`SecretRef`)**: Binds a K8s/n8n-style `secret.SecretRef{Name, Key}`.

### 1.2 Contract
```go
type ProviderSettings struct {
    Provider    string           `json:"provider"`   // mock | openai | anthropic
    BaseURL     string           `json:"base_url,omitempty"`
    Model       string           `json:"model"`
    SecretRef   secret.SecretRef `json:"secret_ref"` // K8s secretKeyRef pattern
    Temperature *float64         `json:"temperature,omitempty"`
    MaxTokens   *int             `json:"max_tokens,omitempty"`
}

type Revision struct {
    Number       int               `json:"number"` // 1..N contiguous, immutable
    Persona      string            `json:"persona,omitempty"`
    Skills       []string          `json:"skills,omitempty"`
    SystemPrompt string            `json:"system_prompt,omitempty"`
    Provider     ProviderSettings  `json:"provider"`
    Tools        ToolPolicy        `json:"tools"`
    Extensions   map[string]string `json:"extensions,omitempty"`
    CreatedAt    journal.Timestamp `json:"created_at"`
}

func New(st *journal.Store) (*Service, error)
func (s *Service) Create(ctx context.Context, caller access.ToolCap, name string, init RevisionInput) (Configuration, error)
func (s *Service) AddRevision(ctx context.Context, caller access.ToolCap, cfgID string, in RevisionInput) (Configuration, error)
func (s *Service) ResolveRevision(ctx context.Context, caller access.ToolCap, cfgID string, rev int) (Revision, error)
```

---

## 2. Object 2: `Session Tape` (`internal/kernel/session`)

### 2.1 First-Principles Model (Linear Append-Only Tape)
A `Session Tape` (`ses_...`) exposes strictly **6 primitives**: `Create`, `Append`, `Send`, `Archive`, `Read`, `Grep`.
- **Zero Lineage / Zero Project Coupling**: Stores no `parent_session_id`, `fork_seq`, `inherit`, `compact`, `sub`, or `project_id`.
- **Fixed Send Boundary (`BoundarySeq`)**: `Send` commits `message.user` and `turn.started` at `BoundarySeq` under lock, then releases the lock. The model sees only events `<= BoundarySeq`. Late appends with a stale `ExpectedSeq` fail with `ErrStale`.
- **Tool Return-Contract Recording**: When a model invokes a tool during `Send`, the tool's `access.Decision` return envelope (`applied`, `denied`, `pending_escalation`, or `halted_by_conflict`) is recorded honestly on the tape as `tool.result` so the model and user can react to denials or escape-window escalations cleanly.
- **Honest Provider Delivery States**: `not_sent`, `delivery_unknown` (timeout/drop after handoff), `received`, `responded`, `failed`.

### 2.2 Contract
```go
type ToolExecutor func(ctx context.Context, builtInCap access.ToolCap, call ToolCall) (ToolResult, access.Decision, error)

func New(st *journal.Store, cfgs *configuration.Service, prov *provider.Factory) (*Service, error)
func (s *Service) Create(ctx context.Context, caller access.ToolCap, title string) (Tape, error)
func (s *Service) Append(ctx context.Context, caller access.ToolCap, tapeID string, expectedSeq uint64, kind, content string) (Event, error)
func (s *Service) Send(ctx context.Context, caller access.ToolCap, tapeID string, in SendInput, exec ToolExecutor) (Turn, error)
func (s *Service) Archive(ctx context.Context, caller access.ToolCap, tapeID string) (Tape, error)
func (s *Service) Read(ctx context.Context, caller access.ToolCap, tapeID string, afterSeq uint64, limit int) (TapeView, error)
func (s *Service) Grep(ctx context.Context, caller access.ToolCap, tapeID, query string, limit int) ([]Match, error)
```

### 2.3 Linear-Time `Grep` Invariant (`O(N)`)
- `Grep` uses case-folded literal search or Go's linear-time RE2 `regexp` (`len(query) <= 256` bytes) with zero backtracking.

---

## 3. Acceptance Criteria & Behavioral Tests

- **[B-10] Fixed `BoundarySeq` & Stale Append Rejection**: Start `Send` at `ExpectedSeq=2` (`BoundarySeq=4`) $\rightarrow$ concurrent `Append(ExpectedSeq=2)` fails with `ErrStale` (`409`); `Append(ExpectedSeq=4)` commits as `seq=5` without leaking into the in-flight provider context.
- **[B-11] Honest `delivery_unknown` on Post-Handoff Timeout**: Simulate TCP drop after `turn.sent` $\rightarrow$ records `turn.failed` with `outcome: "delivery_unknown"`, never `not_sent`.
- **[B-12] Idempotent `Send` Deduplication**: Repeat `Send` with identical `IdempotencyKey` and payload $\rightarrow$ returns cached `Turn` without second provider call; altered payload returns `ErrConflict`.
- **[B-13] Terminal `Archive` Seal**: After `Archive`, `Append` and `Send` fail with `ErrArchived` while `Read` and `Grep` remain available.
- **[B-14] Built-in Tool Capability Return Contract & JIT Secret Egress**:
  - When a model tool call during `Send` exceeds the Configuration's built-in `ToolCap` (or requires escalation), the tool returns `Decision{Outcome: "denied" | "pending_escalation"}` as a structured `tool.result` event with zero host mutation;
  - `SecretRef` resolves in memory at outbound HTTP egress and never appears in `TapeView` or `events.jsonl`.
