# Backend Design: Rust Core (`reassayd`)

> **Status**: design draft, owner-directed rebuild 2026-12-08. Grounded in the frozen core at commit `9f528f0e` (six objects, three cross-cutting, two pages). Where this file and a core doc disagree, the core doc wins and this file is the defect.
> **Stack**: one native Rust binary. The UI holds no core state; the frontend is pending rewrite. Workflow and script source is a restricted Python subset, parsed and lowered by the Rust core, never executed as CPython.
> **Non-goals for S1**: multidevice sync, replication, cross-device locking, multiplayer principals. Core docs exclude them by design.

## 0. Staging

The full surface cannot be built in one pass without producing unreviewable code. Five stages, each independently shippable and each gated by tests.

| Stage | Delivers | Depends on | Exit gate |
|---|---|---|---|
| **S1 Read core** | `path`, Tier 1 read atoms, `workspace` mounts + overlay resolution, HLC, trace + snapshot projection, JSON-RPC read port | — | fuzz green on path/pattern, mutation ≥ 80% on `path`, CRAP ≤ 30 |
| **S2 Write core** | Tier 1 write atoms, Tier 2 lowering, batch commit as one trace, explicit compensation | S1 | compensation round-trip property, stale-commit fail-closed test |
| **S3 Authority + concurrency** | read registration, write claims, takeover, CAS commit, model-vs-human surfaces | S2 | contention tests, takeover revokes prior claim |
| **S4 Brief** | `context` (5 base instructions), `session` (5 base + composites), model send via one provider adapter | S3 | append-only invariants, sequence fail-closed, archived-read |
| **S5 Assay** | `workflow` define/start/read/cancel/fork, restricted-Python → graph IR, `experiment` study/cell/oracle/compare | S4 | IR determinism, oracle read-only, failed cells retained |

S1 and S2 are what this document specifies down to types. S3–S5 are specified at contract level, refined when their stage opens.

## 1. Process and runtime shape

```text
reassayd (single process)
├── data dir: <root>/.reassay/
│   ├── meta.db              SQLite (WAL): traces, snapshots, workspaces, grants, contexts, sessions, runs
│   └── blobs/ab/cd/<sha256> content-addressed file bytes
├── RPC: JSON-RPC 2.0 on 127.0.0.1:<ephemeral>, Host/Origin allowlist, per-boot token
└── no shell-out, no git binary, no external process for registered commands
```

Rules:

1. **One writer.** SQLite in WAL mode is the single metadata writer; the process serialises commits through one `Store` handle. Concurrency correctness does not come from SQLite locking; it comes from the expected-state check (§8).
2. **Bytes before commit.** Computed file bytes land in `blobs/` before the metadata commit. The host tree is materialised only after commit, by atomic temp-file rename.
3. **Never write the host tree inside the transaction.** A failed commit must leave the host tree untouched.
4. **Secrets never enter `meta.db`.** Keys live in the OS keychain or process memory.

## 2. Module map and dependency direction

```text
bin/reassayd ──> rpc ──> { session, workflow, experiment, workspace, fsatoms, trace }
                          session ──> { context, authority }
                          context ──> { trace, provider }
                          workflow ──> { authority, trace, pyflow }
                          experiment ──> { workflow, trace }
                          workspace ──> { path }
                          fsatoms ──> { path, trace }
                          trace ──> { hlc, store }
                          authority ──> { store }
                          hlc, path, store, pyflow: no first-party dependency
```

| Crate | Responsibility | Public surface |
|---|---|---|
| `path` | Canonical relative path validation, containment, segment rules | `RelPath::parse`, `RelPath::join`, `RelPath::is_within` |
| `hlc` | Hybrid logical clock, monotonic, persisted high-water mark | `Hlc::tick`, `Hlc::observe`, `Hlc::persist` |
| `store` | SQLite schema, migrations, append-only enforcement, page cursors | `Store::open`, `Store::tx`, `Store::page` |
| `trace` | Trace rows, snapshot projection, content-addressed trees | `Trace::append`, `Snapshot::project`, `Snapshot::read_file` |
| `fsatoms` | Tier 1 atoms, Tier 2 lowering, bash subset parser | `Atom::run`, `Program::parse`, `Program::lower` |
| `workspace` | Named mount lists, ordered overlay, resolve to root handle | `Workspace::mount`, `Workspace::resolve`, `Workspace::list` |
| `authority` | Read registration, write claims, takeover, script registration | `Authority::check_read`, `Authority::claim_write`, `Authority::register_script` |
| `context` | Append-only context event streams | `Context::create`, `Context::append`, `Context::read` |
| `session` | Context continuum, agent spec pinning | `Session::create`, `Session::append`, `Session::send` |
| `pyflow` | Restricted-Python parse → validated AST → immutable graph IR | `pyflow::compile`, `pyflow::hash` |
| `workflow` | Spec registry, runs, step events, cancel/signal/fork | `Workflow::define`, `Workflow::start`, `Workflow::append` |
| `experiment` | Studies, cells, oracles, comparison | `Experiment::define`, `Experiment::run_cell`, `Experiment::compare` |
| `rpc` | JSON-RPC envelope, auth, method dispatch, error mapping | `rpc::serve`, `rpc::dispatch` |

Dependency rules are one-way; a lower crate never imports a higher one. `hlc`, `path`, `store`, and `pyflow` import no first-party crate.

## 3. Core types (S1, concrete)

```rust
pub struct RelPath(String);

impl RelPath {
    pub fn parse(raw: &str) -> Result<RelPath, PathError>;
    pub fn as_str(&self) -> &str;
    pub fn parent(&self) -> Option<RelPath>;
    pub fn join(&self, child: &str) -> Result<RelPath, PathError>;
}

pub enum PathError {
    Empty, Absolute, ParentSegment, DotSegment, Nul, Backslash, Colon,
    TrailingSpace, TrailingDot, ReservedName, TooLong,
}

pub struct Hlc { pub wall_ms: u64, pub counter: u32 }

pub struct TraceId([u8; 16]);

pub struct Trace {
    pub trace_id: TraceId,
    pub hlc: Hlc,
    pub instruction: InstructionName,
    pub principal: Principal,
    pub input_snapshot: Option<SnapshotId>,
    pub output_snapshot: Option<SnapshotId>,
    pub status: TraceStatus,
    pub error: Option<ErrorCode>,
}

pub enum TraceStatus { Ok, Rejected, Failed }

pub struct SnapshotId([u8; 32]);      // root tree hash
pub struct BlobId([u8; 32]);          // file content hash

pub struct Root {                      // opaque to the model
    source: PathBuf,
    rel: RelPath,
}

pub enum Atom {
    Stat { path: RelPath },
    Cat { path: RelPath, line: Option<u32>, ch: Option<u32>, chars: Option<u32> },
    Ls { dir: RelPath, ignore: Vec<String>, respect_ignore: bool, limit: Option<u32> },
    Grep { pattern: String, path: RelPath, recursive: bool, flags: GrepFlags },
    Sed { path: RelPath, old: Vec<u8>, new: Vec<u8>, line: Option<u32>, all: bool },
    SedInsert { path: RelPath, at: (u32, u32), text: Vec<u8> },
    SedDelete { path: RelPath, at: (u32, u32), count: u32 },
    Tee { path: RelPath, content: Vec<u8>, append: bool, create_parents: bool, expect_absent: bool },
    Rm { path: RelPath },
    Mv { src: RelPath, dst: RelPath },
    Mkdir { dir: RelPath },
    Rmdir { dir: RelPath },
    Chmod { path: RelPath, exec: bool },
}
```

`Root` never appears in a model-facing result or error. `RelPath` is validated once at the boundary and is then trusted inside the crate.

## 4. Data model

```sql
PRAGMA journal_mode = WAL;
PRAGMA foreign_keys = ON;
PRAGMA busy_timeout = 5000;

CREATE TABLE traces (
  trace_id        BLOB PRIMARY KEY,
  hlc_wall_ms     INTEGER NOT NULL,
  hlc_counter     INTEGER NOT NULL,
  instruction     TEXT NOT NULL,
  principal       TEXT NOT NULL,
  input_snapshot  BLOB,
  output_snapshot BLOB,
  status          TEXT NOT NULL CHECK (status IN ('ok','rejected','failed')),
  error_code      TEXT,
  UNIQUE (hlc_wall_ms, hlc_counter)
);

CREATE TABLE snapshots (
  snapshot_id  BLOB PRIMARY KEY,
  wp_id        TEXT NOT NULL,
  parent       BLOB,
  root_tree    BLOB NOT NULL,
  hlc_wall_ms  INTEGER NOT NULL,
  hlc_counter  INTEGER NOT NULL
);

CREATE TABLE trees (
  tree_id      BLOB PRIMARY KEY,
  entries_json TEXT NOT NULL
);

CREATE TABLE blobs (
  blob_id     BLOB PRIMARY KEY,
  raw_size    INTEGER NOT NULL,
  stored_size INTEGER NOT NULL
);

CREATE TABLE workspaces (
  wp_id        TEXT PRIMARY KEY,
  name         TEXT NOT NULL UNIQUE,
  created_hlc_wall_ms INTEGER NOT NULL,
  created_hlc_counter INTEGER NOT NULL
);

CREATE TABLE mounts (
  wp_id       TEXT NOT NULL REFERENCES workspaces(wp_id),
  mount_path  TEXT NOT NULL,
  source_root TEXT NOT NULL,
  snapshot_id BLOB,
  PRIMARY KEY (wp_id, mount_path)
);

CREATE TABLE grants (
  grant_id    BLOB PRIMARY KEY,
  principal   TEXT NOT NULL,
  scope_json  TEXT NOT NULL,
  exec_allow  TEXT NOT NULL DEFAULT '[]',
  exec_deny   TEXT NOT NULL DEFAULT '[]',
  hlc_wall_ms INTEGER NOT NULL,
  hlc_counter INTEGER NOT NULL
);

CREATE TABLE claims (
  scope       TEXT PRIMARY KEY,
  principal   TEXT NOT NULL,
  expected    BLOB NOT NULL,
  hlc_wall_ms INTEGER NOT NULL,
  hlc_counter INTEGER NOT NULL
);
```

Append-only enforcement is a database trigger, not a convention:

```sql
CREATE TRIGGER traces_no_update BEFORE UPDATE ON traces
BEGIN SELECT RAISE(ABORT, 'traces is append-only'); END;
CREATE TRIGGER traces_no_delete BEFORE DELETE ON traces
BEGIN SELECT RAISE(ABORT, 'traces is append-only'); END;
```

`snapshots`, `trees`, `blobs`, and `grants` behave the same way: rows are inserted, never rewritten. A correction is a new trace.

## 5. Instruction surface

S1 exposes read instructions only, plus workspace arrangement. Write instructions exist in the type system but are rejected by authority at S1 (the model has no write registration, per `workspace.md`).

| Group | Instructions (S1 live) |
|---|---|
| Filesystem read | `stat`, `cat`, `ls`, `grep`, `diff`, `sha256sum` |
| Tier 2 read | `head`, `tail`, `find`, `wc`, `sort`, `uniq`, `cut`, `basename`, `dirname` |
| Workspace | `workspace.create`, `workspace.open`, `workspace.mount`, `workspace.unmount`, `workspace.list`, `workspace.refresh`, `workspace.resolve` |
| Traceability | `trace.read` (paged over `traces`), `trace.get` |

Delivered later: `tee`, `sed`, `mkdir`, `mv`, `rm`, `rmdir`, `chmod`, `cp`, `touch`, `truncate` (S2); `authority.*`, claims (S3); `context.*`, `session.*` (S4); `workflow.*`, `experiment.*`, `authority.register_script` (S5).

## 6. Errors

One closed error set, mapped one-to-one to the wire:

| Code | Raised by |
|---|---|
| `invalid_path` | `path` |
| `not_found` | `fsatoms`, `workspace` |
| `exists` | `fsatoms` (write atoms, S2) |
| `wrong_kind` | `fsatoms` |
| `not_empty` | `rmdir` |
| `unsupported` | parser, unimplemented instruction |
| `invalid_pattern` | `grep`, globs |
| `io` | OS errors, wrapped with the failing path |
| `not_under_mount` | `workspace.resolve` |
| `denied` | `authority` |
| `stale` | claim/CAS mismatch |
| `invalid_instruction` | JSON name/field/type/range rejection |

An error names the instruction and the virtual path. A host source path never appears in a model-facing error.

## 7. Overlay resolution (workspace)

Resolution is deterministic and total:

1. Candidate mounts are those whose `mount_path` is a prefix of the requested virtual path.
2. Sort candidates by descending prefix length; equal lengths are ordered by mount insertion order, later first.
3. For a read, take the first layer where the path exists.
4. For a listing, merge names from all layers; a name is shown once, from the highest layer that owns it.
5. A write (S2) targets only the top layer and never falls through.

`resolve` returns `Root { source, rel }` where `rel` is the remainder after the mount prefix. A path not under any mount is `not_under_mount`, never a silent host-path read.

**Snapshot view is the default.** `mount` records the current `snapshot_id`; `refresh` re-projects from source. There is no background sync and no live follow.

## 8. Concurrency and tamper rules

- A write claim names principal, scope, and expected snapshot; commit is compare-and-swap on the expected snapshot.
- A stale claim fails closed with `stale`; the caller re-reads and retries explicitly. No last-writer-wins.
- No silent lease expiry and no lock stealing. Releasing a stuck claim requires explicit takeover, which revokes the prior claim and makes the prior holder's later writes fail closed.
- HLC orders events; it never resolves a conflict.

## 9. RPC port (for the frontend projection)

- JSON-RPC 2.0 over `127.0.0.1` on an ephemeral port, `Host` and `Origin` allowlisted.
- One method per instruction name; request `params` mirror the instruction arguments; result carries either a value or `{ err, detail }`.
- Keyset pagination only: `cursor` in, `next_cursor` + `has_more` out. No offsets.
- Notifications carry ids and HLC only, never payloads.
- The UI is a projection client: it never computes history or holds a store handle.

## 10. Workflow IR and experiment (S5 contract level)

- `workflow.define` parses restricted Python, validates the AST against an allowlist, and compiles to graph IR. Forbidden: dynamic eval, dynamic import, reflection, ambient env, host shell calls, unknown libraries.
- IR is content-addressed; identical source yields the same `workflow_id`, changed source yields a new one. A run pins the hash and never mutates.
- Graph combinators are `series`, bounded `loop` (requires `max_iterations` and budget), `fanout(all|race)` (requires an explicit join mode).
- A run is append-only; retry appends a new attempt. `fork` copies a recorded prefix, never live side effects.
- `experiment` starts or references workflow runs, applies read-only oracles, and aggregates comparisons. It never executes steps and never grades by writing the graded lane.

## 11. Test strategy (mapped to gates)

| Gate | Targets | Invariant |
|---|---|---|
| Fuzz | `RelPath::parse`, `Program::parse` (bash subset), `grep` pattern compile, `pyflow::compile` | containment (parsed path never escapes root), round-trip (join/parse), no panic on arbitrary bytes |
| Mutation | `path`, `fsatoms` (atom semantics), `workspace` (overlay order) | security-boundary crates target near-total kill; survivors documented as equivalent |
| CRAP | every function | ≤ 8 for boundary crates, ≤ 30 elsewhere |
| Differential | overlay resolution vs a naive reference implementation; Tier 2 lowering vs direct Tier 1 composition | identical results |

Fuzz targets are seeded from the corpus of past failures and the corpus is committed. A test that only asserts "does not error" is rejected.

## 12. MVP model provider: local Ollama (`qwen3.5:4b`)

**Build or reuse: BUILD.** `docs/reference/` covers vendor *harness tool surfaces* (Anthropic, OpenAI Responses, Codex, Gemini CLI, DSH, ZCode, Kimi, Qwen Code) and shell/coreutils semantics. None of it specifies a model-serving wire protocol, and `docs/reference/upstream/` holds no Ollama capture. There is therefore no source to reuse for this adapter; it is written fresh and kept behind one trait so a second provider can reuse the same seam.

Shape:

- `crates/provider` is the only place that knows a wire format. The core speaks `ChatRequest` / `ChatReply`.
- Endpoint defaults to `http://127.0.0.1:11434`, model defaults to `qwen3.5:4b`.
- `POST /api/chat` with `stream: false`, `think: false`. Streaming is not adopted in the MVP; a long single reply is the accepted cost. The Ollama non-stream runtime holds response headers until the whole body is ready, so the first stage also covers local generation.
- Hard cap `MAX_RESPONSE_BYTES` (16 MiB), split into two budgets: TTFT 120 s for the first response headers, completion 120 s for the whole body transfer; a slow call is a `provider_timeout`, never a silent retry.
- Errors are closed and typed: `provider_unreachable`, `provider_status`, `provider_malformed`, `provider_timeout`. A provider failure records a `rejected` trace with that code.
- `session.create` / `session.send` / `session.read` / `session.list` / `session.grep` / `session.archive` and `context.create` / `context.append` / `context.read` / `context.grep` / `context.archive` / `context.list` are the MVP surface. A session holds one model and an append-only message list; `session.send` appends the user message, calls the provider, then appends the reply. An archived session refuses further sends; message rows stay intact. Nothing is rewritten.

Measured on the target machine (local Ollama, `qwen3.5:4b`): with `think: false`, a `session.send` round trip took about 2.6–5.7 s and 5–26 reply tokens; the same model with the reasoning chain on can take 190–200 s and over 1000 reply tokens on CPU. The MVP disables the reasoning chain to keep the local chat responsive.

MVP limits, stated rather than hidden:

1. Sessions and contexts are persisted to SQLite and reloaded on startup; message and event rows are append-only.
2. No tool calling yet. `qwen3.5:4b` advertises tools, but the model-call surface in `model_actuation.md` is not wired to the provider in the MVP.
3. No streaming, no cancellation of an in-flight call.
4. `context.*` events are a separate append-only continuous body, not mixed into the session message list.

## 13. Decisions and open questions

Decisions taken here (reversible, recorded so they are not re-litigated silently):

1. SQLite (WAL) for metadata; content-addressed blobs on disk. Core docs fix neither, so this is an engineering choice, not law.
2. One process, one writer, explicit expected-state checks rather than engine-level isolation.
3. Snapshot view as the only mount mode in S1.
4. Read registration only for the model in S1; write registration arrives with S3.

Open:

1. Blob compression: none at S1; a zstd threshold is a later measurement, not a guess.
2. Ignore-file semantics: `.gitignore`-compatible matching is deferred until S2 when writes create files worth ignoring.
3. Provider adapters: one wire protocol at S4 (a local OpenAI-compatible endpoint), others by adapter once the first is proven.
