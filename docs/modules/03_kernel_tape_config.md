# Module 03 (Kernel Objects 2 & 3): `Tape` & `Configuration` (+ `provider`)

> **Status: FROZEN BASELINE (`docs/FROZEN.lock`)** — Kernel ends of Axis 2 (`Brief`) and Axis 3 (`Assay`). Global invariants in [`docs/README.md`](../README.md) apply.

Code packages: `internal/kernel/tape`, `internal/kernel/configuration`, `internal/kernel/provider`.

---

## 1. Object 3: `Configuration` & `Workflow` DAG (`internal/kernel/configuration`)

A `Configuration` (`cfg_...`) is a sequence of immutable revisions (`1..N`) spanning the **Data-to-Coroutine Continuum** (0th-order knobs $\rightarrow$ 1st-order context projections $\rightarrow$ higher-order `async/await` workflow coroutines) and compiling into a classic inspectable **Workflow Stage-Step DAG** for the `Assay` page:

```go
type ProviderSettings struct {
    Provider    string           `json:"provider"`   // mock | openai | anthropic
    BaseURL     string           `json:"base_url,omitempty"`
    Model       string           `json:"model"`
    SecretRef   secret.SecretRef `json:"secret_ref"` // resolved JIT at provider egress
    Temperature *float64         `json:"temperature,omitempty"`
    MaxTokens   *int             `json:"max_tokens,omitempty"`
}

type ToolPolicy struct {
    RegisteredAtoms    []string `json:"registered_atoms,omitempty"`
    RegisteredGrammars []string `json:"registered_grammars,omitempty"` // bash.registered | ts.async | py.async | browser.subset
    MaxToolRounds      int      `json:"max_tool_rounds"`
}

type WorkflowNode struct {
    ID          string   `json:"id"`          // step_...
    Kind        string   `json:"kind"`        // await_tape_send | await_tape_read | await_fs_exec | parallel_all | branch
    Label       string   `json:"label"`
    Primitive   string   `json:"primitive"`   // bound pre-registered kernel primitive
    DependsOn   []string `json:"depends_on,omitempty"`
}

type WorkflowSpec struct {
    Language   string         `json:"language"`    // declarative | bash.registered | ts.async | py.async
    Source     string         `json:"source"`      // script source; all awaits must target registered kernel primitives
    SourceHash string         `json:"source_hash"` // SHA-256
    Nodes      []WorkflowNode `json:"nodes"`       // compiled classic DAG nodes for Assay Observe/Operate view
}

type Revision struct {
    Number       int               `json:"number"` // 1..N contiguous, immutable
    Persona      string            `json:"persona,omitempty"`
    Skills       []string          `json:"skills,omitempty"`
    SystemPrompt string            `json:"system_prompt,omitempty"`
    Provider     ProviderSettings  `json:"provider"`
    Tools        ToolPolicy        `json:"tools"`
    Workflow     WorkflowSpec      `json:"workflow"`
    Extensions   map[string]string `json:"extensions,omitempty"`
    CreatedAt    journal.Timestamp `json:"created_at"`
}

func New(st *journal.Store) (*Service, error)
func (s *Service) Create(ctx context.Context, name string, init RevisionInput) (Configuration, error)
func (s *Service) AddRevision(ctx context.Context, cfgID string, in RevisionInput) (Configuration, error)
func (s *Service) ResolveRevision(ctx context.Context, cfgID string, rev int) (Revision, error)
```

---

## 2. Object 2: `Tape` (`internal/kernel/tape`)

A `Tape` (`tape_...`) is a linear, append-only magnetic tape of **model API `Message`s and model requests** with a monotonic head (`@ seq K`) and fixed `BoundarySeq` (maximizing KV prefix-cache reuse). It has **zero awareness** of user-space `Session` lineage, `Project`s, or tool-execution loops.

```go
type Message struct {
    Seq        uint64            `json:"seq"`                    // 1..K monotonic, append-only
    Role       string            `json:"role"`                   // system | user | assistant | tool
    Content    string            `json:"content"`                // model API message content
    ToolCalls  []ToolCall        `json:"tool_calls,omitempty"`   // assistant tool_calls payload
    ToolCallID string            `json:"tool_call_id,omitempty"` // tool result correlation ID
    Request    *RequestReceipt   `json:"request,omitempty"`      // model API request & delivery receipt
    Timestamp  journal.Timestamp `json:"timestamp"`
}

func New(st *journal.Store, cfgs *configuration.Service, prov *provider.Factory) (*Service, error)
func (s *Service) Create(ctx context.Context, title string) (Tape, error)
func (s *Service) Append(ctx context.Context, tapeID string, expectedSeq uint64, msg MessageInput) (Message, error)
func (s *Service) Send(ctx context.Context, tapeID string, in SendInput) (Message, error)
func (s *Service) Archive(ctx context.Context, tapeID string) (Tape, error)
func (s *Service) Read(ctx context.Context, tapeID string, afterSeq uint64, limit int) (TapeView, error)
func (s *Service) Grep(ctx context.Context, tapeID, query string, limit int) ([]Match, error) // RE2 O(N), len <= 256B
func (s *Service) PurgeWithPledge(ctx context.Context, tapeID string, receipt access.BreakGlassReceipt) error
```
- **Delivery outcomes**: `not_sent` (failed before handoff), `delivery_unknown` (timeout/drop after `turn.sent`), `received`, `responded`, `failed`.
- Behavioral tests: **`[B-10]`..`[B-14]`** in [`ROADMAP.md`](../../ROADMAP.md).
