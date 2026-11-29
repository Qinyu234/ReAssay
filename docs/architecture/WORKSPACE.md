# Workspace and Access Contract

Status: module 2 implementation contract. Read `FOUNDATION.md` first.

## 1. Access

`internal/access` is a concrete value type, not a policy framework.

```go
type Permission uint8

const (
    None Permission = iota
    Read
    Write
)

type Caller struct {
    Subject     string
    Admin       bool
    Workspaces  map[string]Permission
    Sessions    map[string]Permission
}

func Owner(subject string) Caller
func (c Caller) CanWorkspace(workspaceID string, required Permission) bool
func (c Caller) CanSession(sessionID string, required Permission) bool
func (p Permission) Valid() bool
```

- `Admin` grants all registered resources.
- Resource grants are exact IDs. There is no path-prefix permission in this
  module.
- A Write grant implies Read. A Read grant does not imply Write.
- None and unknown values grant nothing.
- Maps are treated as immutable by convention. Constructors and service code do
  not mutate a caller after creation.

## 2. Workspace service public API

```go
type Registration struct {
    Name string
    Root string
}

type Workspace struct {
    ID           string
    Name         string
    Root         string
    RegisteredAt clock.Timestamp
}

type Service struct { /* private */ }

func New(st *store.Store) (*Service, error)
func (s *Service) Register(ctx context.Context, caller access.Caller, in Registration) (Workspace, error)
func (s *Service) List(ctx context.Context, caller access.Caller) ([]Workspace, error)
func (s *Service) Get(ctx context.Context, caller access.Caller, workspaceID string) (Workspace, error)
func (s *Service) Resolve(ctx context.Context, workspaceID string) (Workspace, error) // trusted server-side reference resolution; not an HTTP-facing authorization bypass
func (s *Service) Execute(ctx context.Context, caller access.Caller, workspaceID, source string) (Operation, error)
func (s *Service) GetOperation(ctx context.Context, caller access.Caller, operationID string) (Operation, error)
func (s *Service) ListOperations(ctx context.Context, caller access.Caller, workspaceID string, limit int) ([]Operation, error)
func (s *Service) Undo(ctx context.Context, caller access.Caller, operationID string) (Operation, error)
```

`New` replays journal records for aggregate type `workspace`. Registration emits
`workspace.registered`. Operation transitions use aggregate type
`workspace_operation` and the operation ID as aggregate ID.

Authorization rules:

- `Register` requires `Admin`.
- `List` returns only Workspaces the caller can Read; Admin sees all.
- `Get`, `Execute`, `GetOperation`, and `ListOperations` require Read, Write,
  Read, and Read respectively on the owning Workspace.
- `Undo` requires Write.
- `Resolve` is trusted server-side reference resolution and is never exposed as
  an HTTP authorization bypass.

`ListOperations` defaults to 50 when `limit <= 0` and caps the result at 200.
`List` and `ListOperations` return deterministic order: registration/operation
journal sequence ascending.

`PathState.Kind` is one of `absent`, `file`, `dir`, or `other`. `Mode` is the
permission bits. `Size` and `SHA256` are set only for regular files; the digest
is lowercase hex of SHA-256 over file bytes. Symlinks, junctions, devices, FIFOs,
and sockets are `other` and are rejected by mutation operations.

Failure codes are stable strings: `invalid_command`, `path_unsafe`, `too_large`,
`unsupported`, `precondition_failed`, `io`, `cancelled`, `conflict`, and
`unresolved`. They are recorded in `Failure.Code` and used by API error mapping.

Errors are sentinel values wrapped with `%w`:

```go
ErrNotFound
ErrForbidden
ErrInvalidRoot
ErrInvalidCommand
ErrPathUnsafe
ErrTooLarge
ErrUnsupported
ErrConflict
ErrUnresolved
```

A parse/validation failure happens before host mutation and does not create an
operation. Once execution starts, every accepted stage receives an outcome,
including failed and skipped stages.

## 3. Parser API

```go
type Command struct {
    Name       string
    Line       int
    Raw        string
    Path       string
    SourcePath string
    TargetPath string
    Text       string
    Long       bool
}

type ParseError struct {
    Line    int
    Column  int
    Message string
}

func (e *ParseError) Error() string
func Parse(source string) ([]Command, error)
```

`Parse` implements the closed vocabulary in `FOUNDATION.md`. It returns typed,
fully validated commands; services never interpret raw tokens again. Quoted
text supports `\n`, `\r`, `\t`, `\\`, `\"`, and `\'`. Unknown escapes are rejected.

## 4. Operation evidence

```go
type Status string

const (
    StatusPending     Status = "pending"
    StatusRunning     Status = "running"
    StatusSucceeded   Status = "succeeded"
    StatusFailed      Status = "failed"
    StatusSkipped     Status = "skipped"
    StatusRolledBack  Status = "rolled_back"
    StatusUndoFailed  Status = "undo_failed"
    StatusUnresolved  Status = "unresolved"
)

type Failure struct {
    Code    string `json:"code"`
    Message string `json:"message"`
}

type PathState struct {
    Exists  bool   `json:"exists"`
    Kind    string `json:"kind"` // absent, file, dir, other
    Size    int64  `json:"size"`
    Mode    uint32 `json:"mode"`
    SHA256  string `json:"sha256,omitempty"`
}

type Inverse struct {
    Kind        string     `json:"kind"` // remove, restore, truncate, rename_back, remove_copy
    Backup      string     `json:"backup,omitempty"` // relative to data dir; never a host workspace path
    Before      PathState  `json:"before"`
    After       PathState  `json:"after"`
    SourcePath  string     `json:"source_path,omitempty"`
    TargetPath  string     `json:"target_path,omitempty"`
    PreviousLen int64      `json:"previous_len,omitempty"`
}

type Atom struct {
    ID         string          `json:"id"`
    Kind       string          `json:"kind"`
    StageIndex int             `json:"stage_index"`
    Paths      []string        `json:"paths"`
    Status     Status          `json:"status"`
    StartedAt  *clock.Timestamp `json:"started_at,omitempty"`
    PreparedAt *clock.Timestamp `json:"prepared_at,omitempty"`
    FinishedAt *clock.Timestamp `json:"finished_at,omitempty"`
    Inverse    *Inverse        `json:"inverse,omitempty"`
    Result     json.RawMessage `json:"result,omitempty"`
    Failure    *Failure        `json:"failure,omitempty"`
}

type Stage struct {
    Index   int    `json:"index"`
    Raw     string `json:"raw"`
    Command string `json:"command"`
    Status  Status `json:"status"`
    Atoms   []Atom `json:"atoms"`
    Failure *Failure `json:"failure,omitempty"`
}

type Operation struct {
    ID         string           `json:"id"`
    WorkspaceID string          `json:"workspace_id"`
    Source     string           `json:"source"`
    Sequence   uint64           `json:"sequence"` // journal sequence of operation_started
    Status     Status           `json:"status"`
    StartedAt  clock.Timestamp  `json:"started_at"`
    FinishedAt *clock.Timestamp `json:"finished_at,omitempty"`
    Stages     []Stage          `json:"stages"`
    UndoneBy   string           `json:"undone_by,omitempty"`
    UndoOf     string           `json:"undo_of,omitempty"`
}
```

Journal transition kinds:

- `workspace.operation_started`
- `workspace.atom_started`
- `workspace.atom_prepared`
- `workspace.atom_finished`
- `workspace.atom_undo_started`
- `workspace.atom_undo_finished`
- `workspace.operation_finished`
- `workspace.operation_undone`

Transition payloads are private storage shapes, but their meaning is fixed:

```json
{"source":"...","stages":[{"index":0,"raw":"...","command":"cat"}]}
{"atom_id":"...","stage_index":0,"kind":"read_file","paths":["a.txt"]}
{"atom_id":"...","inverse":{"kind":"restore","before":{},"after":{}}}
{"atom_id":"...","status":"succeeded","result":{},"failure":null,"after":{"exists":true,"kind":"file","size":3,"mode":420,"sha256":"..."}}
{"atom_id":"...","inverse_of":"..."}
{"atom_id":"...","status":"succeeded","failure":null}
{"status":"succeeded"}
{"undo_operation_id":"..."}
```

Transitions are immutable. `Operation` is reconstructed state, not a mutable
journal row. `workspace.operation_undone` references both the original operation
and the undo operation; it does not rewrite the original event.

## 5. Mutation protocol

For each mutation atom, in order:

1. Append `workspace.atom_started`.
2. Capture path preconditions and prepare durable inverse evidence.
   - `write` on an existing file copies prior bytes to
     `.reassay/workspace-backups/<operation-id>/<atom-id>` with owner-only
     permissions.
   - `rm` moves the file to
     `.reassay/workspace-quarantine/<operation-id>/<atom-id>`.
   - `append` records the previous byte length.
   - `mv` and `cp` require a missing target. Both accept only regular-file sources
  in the foundation release; directory moves and recursive copies are unsupported.
- `write` allows an empty file. `append` requires nonempty text.
   - `mkdir` requires a missing target.
3. Append `workspace.atom_prepared` before the visible host mutation.
4. Apply the atomic filesystem operation.
5. Capture the resulting path state and append `workspace.atom_finished`.

For read atoms, steps 2 and 3 are omitted. The result is bounded JSON such as a
file's text, a directory listing, or metadata. Host file contents may appear in
read results because they are requested evidence; API handlers must not log
them.

On the first mutation failure:

- append a failed atom result;
- mark the failing stage failed;
- mark later stages skipped;
- undo previously committed mutation atoms in reverse commit order;
- record each undo start and finish;
- finish as `rolled_back` only if every undo is confirmed, otherwise
  `unresolved`;
- do not start later dependent work.

A composite containing only reads finishes `succeeded` if all reads succeed.

## 6. Undo protocol

`Undo` creates a new operation with source `undo <operation-id>` and `UndoOf` set.
It never edits the original operation.

- Only a finished, non-undone operation containing reversible mutations can be
  undone. An undo operation itself cannot be undone again.
- Group committed atoms by canonical affected path. Before changing anything,
  verify that each path's current state equals the `After` state of the last
  committed atom affecting that path. This handles repeated mutations such as
  `write` followed by `append` on the same file.
- During reverse application, verify each atom's `After` state again before its
  inverse runs. Any difference is `ErrConflict`; no inverse for that atom runs.
- Apply inverses in reverse atom commit order, reusing the same durable
  backup/quarantine protocol.
- On success append `workspace.operation_undone`, then remove consumed
  backup/quarantine evidence.
- On failure keep evidence and report unresolved. Never claim rollback without
  confirmation.

## 7. Filesystem rules

- Use `os.OpenRoot` for all operations beneath a registered root.
- Reject absolute paths, volume names, `.`/`..` traversal, NUL, and empty file
  targets.
- Reject symlinks and reparse points at the target and in existing ancestors.
- Registration canonicalizes an existing directory with `EvalSymlinks` and
  stores the canonical absolute root.
- One mutation lock per Workspace serializes its mutations. Reads may run
  concurrently when they do not race a mutation; a read/write lock per Workspace
  is acceptable for the foundation.
- Create replacement files with the intended mode at creation time. Do not use
  path-based `Chmod` after rename as an inverse step; it introduces an avoidable
  symlink TOCTOU window on Unix.
- Do not recursively delete directories.
- File operations are bounded to 8 MiB; command source to 1 MiB.
- Do not expose backup/quarantine paths in operation API results. They are
  internal inverse evidence and remain local.

## 8. Required tests

- Lexer: quoting, supported escapes, malformed quotes, unknown escapes,
  commands, flags, arity, operators, redirects, globs, substitution.
- Access: admin, exact resource grants, Read/Write implication, None/unknown.
- Registration: missing/non-directory root, canonical root, authorization.
- Path security: absolute, `..`, symlink/junction, reparse point, Windows volume
  and reserved-name behavior where applicable.
- Mutation protocol: inverse durable before effect, overwrite/restore, append
  truncation, rm quarantine/restore, mv/cp no-overwrite, mkdir/remove.
- Composite: sequential execution, first failure stops later stages, reverse
  rollback, unresolved when inverse cannot be confirmed.
- Undo: preflight conflict, reverse order, double undo, replay after restart.
- Concurrency: conflicting mutations serialize; unrelated Workspaces proceed
  independently; concurrent appends remain contiguous.
