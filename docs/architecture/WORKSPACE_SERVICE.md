# Workspace Service Orchestration Contract

Status: module 2b2 implementation contract. Read `WORKSPACE.md`,
`WORKSPACE_FS.md`, and `FOUNDATION.md` first.

## 1. Public API

The service state and constructor are implemented in module 2b2a:

```go
type Service struct {
    st            *store.Store
    mu            sync.RWMutex
    registerMu    sync.Mutex
    workspaces    map[string]Workspace
    operations    map[string]*Operation
    opByWorkspace map[string][]string
    registrationOrder []string
    locks         map[string]*sync.Mutex
    stageHook     func(int) // nil in production; narrow test seam for post-commit boundaries
}
```

Module 2b2a also creates `service_types.go` with `Registration` and `Workspace`
from `WORKSPACE.md` §2. Module 2b2b adds `execute.go` and `undo.go` using these
private fields. Do not redeclare the struct, constructor, or shared types.

Public API:

```go
func New(st *store.Store) (*Service, error)
func (s *Service) Register(ctx context.Context, caller access.Caller, in Registration) (Workspace, error)
func (s *Service) List(ctx context.Context, caller access.Caller) ([]Workspace, error)
func (s *Service) Get(ctx context.Context, caller access.Caller, workspaceID string) (Workspace, error)
func (s *Service) Resolve(ctx context.Context, workspaceID string) (Workspace, error)
func (s *Service) Execute(ctx context.Context, caller access.Caller, workspaceID, source string) (Operation, error)
func (s *Service) GetOperation(ctx context.Context, caller access.Caller, operationID string) (Operation, error)
func (s *Service) ListOperations(ctx context.Context, caller access.Caller, workspaceID string, limit int) ([]Operation, error)
func (s *Service) Undo(ctx context.Context, caller access.Caller, operationID string) (Operation, error)
```

Use the shared types and sentinels from `types.go` created in module 2b1.

## 2. State and locks

- `New` replays `workspace.registered` and `workspace_operation` transitions.
- Each Workspace has an `RWMutex`. Registration and membership state use a
  separate service mutex. Never hold the service mutex during host I/O.
- Mutations on a Workspace hold its write lock from inverse preparation through
  commit or rollback. Reads hold its read lock.
- Different Workspaces do not share a mutation lock.
- `Resolve` is trusted server-side reference resolution; it is never exported
  through HTTP and does not grant caller access.
- Module 2b2b must emit atom kinds from the exported constants in `types.go`
(`AtomKindListDir`, `AtomKindReadFile`, `AtomKindStat`, `AtomKindMkdir`,
`AtomKindWriteFile`, `AtomKindAppendFile`, `AtomKindRemoveFile`,
`AtomKindMoveFile`, `AtomKindCopyFile`). Replay derives its read-kind set from
the same constants; do not introduce aliases.

Module 2b2b must not retain `*Operation` pointers from the internal map across
  journal appends; `refresh` swaps map entries. Work from copies or local state
  and re-read after append.
- Return defensive copies of Workspaces, Operations, Stages, Atoms, maps, and
  byte slices.

## 3. Registration

- `Register` requires Admin.
- Name is trimmed, nonempty, and at most 120 characters.
- Root must exist, be a directory, and be canonicalized with `EvalSymlinks`.
- Duplicate canonical roots are `ErrConflict`.
- Assign `ws_` ID and append one `workspace.registered` record.

## 4. Journal transitions

All operation transitions use aggregate type `workspace_operation` and aggregate
ID equal to the operation ID. Payload shapes:

```json
{"workspace_id":"ws_...","source":"cat a.txt","undo_of":"","stages":[{"index":0,"raw":"cat a.txt","command":"cat"}]}
{"atom_id":"atm_...","stage_index":0,"kind":"read_file","paths":["a.txt"]}
{"atom_id":"atm_...","inverse":{"kind":"restore","before":{},"after":{}}}
{"atom_id":"atm_...","status":"succeeded","result":{},"failure":null,"after":{}}
{"atom_id":"atm_...","inverse_of":"atm_original","status":"succeeded"}
{"status":"rolled_back","stage_statuses":["succeeded","skipped"],"stage_failures":[null,null]}
{"undo_operation_id":"op_..."}
```

Kinds:

- `workspace.operation_started`
- `workspace.atom_started`
- `workspace.atom_prepared`
- `workspace.atom_finished`
- `workspace.atom_undo_started`
- `workspace.atom_undo_finished`
- `workspace.operation_finished`
- `workspace.operation_undone`

Replay reconstructs derived state only:

- `Operation.Sequence` is the sequence of `operation_started`.
- Atom and operation timestamps come from the corresponding transition record.
- `atom_finished.after` is copied into the atom's `Inverse.After` when present.
- `atom_undo_finished` changes the original atom's derived status to
  `rolled_back` on success or `undo_failed` on failure.
- `operation_undone` sets `Operation.UndoneBy`.
- Missing/out-of-order/unknown transitions make `New` fail; never guess state.
- Mutation atoms require `atom_prepared`. Read atoms (`list_dir`, `read_file`,
  `stat`) may omit it.
- `workspace.operation_undone` requires a finished undo operation with a non-absent,
  consistent `undo_of` and no prior undo. Replay must not backfill missing
  evidence.
- `operation_started` must reference a registered Workspace.

## 5. Execute

1. Check Write access and archive/close-independent preconditions.
2. Parse source first. A parse failure returns `ErrInvalidCommand` wrapped with
   line/column information and writes no journal record.
3. Generate operation and atom IDs server-side. Assign stage indexes from the
   parsed command order.
4. Append `operation_started` before any host mutation.
5. For each stage, in order:
   - append `atom_started`;
   - fingerprint affected paths;
   - for mutations, call `prepareInverse`, append `atom_prepared`, then
     `apply`; for reads, call `apply` directly;
   - append `atom_finished` with result, failure, and resulting path state.
6. On first failure, mark that stage failed, later stages skipped without
   atoms, and undo committed mutation atoms in reverse commit order. Record
   each undo start/finish. Finish as `rolled_back` if all undos are confirmed,
   otherwise `unresolved`.
7. Append `operation_finished` with final stage statuses.
8. Return the reconstructed Operation.

A cancellation after a mutation is committed must still attempt rollback; if
undo cannot be confirmed, report unresolved. Never claim rollback without
confirmation.

## 6. Failure evidence

`Failure.Code` uses the stable codes in `WORKSPACE.md`. `Failure.Message` is a
short code-owned sentence. Do not place raw error text, host paths, command
source, file content, backup paths, or token values into failure messages.

## 7. Undo

- Check Write access and that the operation is finished, not already undone,
  not itself an undo operation, and has committed reversible mutations.
- Lock the owning Workspace.
- Preflight every affected path using `verifyAfter`, grouped so the last
  committed atom affecting each path determines the expected current state.
- Create a new operation with `UndoOf` set and source `undo <operation-id>`.
- Apply inverse atoms in reverse commit order, recording undo transitions.
- On success append `operation_undone`, then remove consumed evidence via the
  host primitive. On failure keep evidence and return `ErrUnresolved` or
  `ErrConflict` as appropriate; the new operation finishes `unresolved` or
  `failed`.
- Double undo is `ErrConflict`.

## 8. Authorization and queries

- `GetOperation` requires Read on the owning Workspace; `ListOperations`
  requires Read and returns only that Workspace's operations, default limit 50,
  maximum 200.
- `List` returns only Workspaces the caller may Read, ordered by registration
  sequence.
- `Get` requires Read; `Execute` and `Undo` require Write.
- `archive`, delete, truncate, and reorder are not part of this service.

## 9. Required tests

- Register validation, canonical-root dedupe, authorization, replay after restart.
- Full composite execution with read and mutation stages; exact stage/atom mapping,
  order, timestamps, and start/finish records.
- Inverse prepared before mutation evidence in journal order; overwrite/restore,
  append truncation, rm quarantine, mv/cp no-overwrite, mkdir removal.
- First-stage failure stops later stages, reverse rollback order, unresolved when
  undo fails; no path/content leakage in Failure.Message.
- Undo preflight conflicts, repeated mutations on one path, reverse order, double
  undo, undo-of-undo rejection, replay after restart.
- Concurrent mutations on one Workspace serialize; unrelated Workspaces proceed;
  concurrent reads see only committed operations.
- Invalid/unknown/out-of-order transitions fail `New`.
- All public methods return defensive copies.

No irreversible external operation is implemented in this module. Do not claim
an operation is irreversible-reversible beyond its declared file content and
mode scope.
