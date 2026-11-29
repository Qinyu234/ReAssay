# Backend Rewrite Specification

Status: active implementation contract for the destructive rewrite. The legacy
`internal/api`, `internal/workspace`, `internal/session`, `internal/project`,
`internal/configuration`, `internal/provider`, `internal/store`, `internal/access`,
`internal/clock` and `internal/id` trees are obsolete and will be removed.

Two independent implementations are built from this single specification:

- Version A: `internal/kernel/...`, `internal/user/...`, `cmd/reassay`
- Version B: `internal/alt/kernel/...`, `internal/alt/user/...`, `cmd/reassay-b`

They share this document only. They do not import each other. Hybrid tests drive
both through their HTTP handlers and merge decisions are based on those results.

## 1. Hard constraints

- Go 1.25, standard library only except `golang.org/x/sys` for Windows file permissions.
- No comments of any kind in `.go` files. No Chinese characters outside
  `README_zh.md` and `aesthetic/`.
- Append-only JSONL journal under `<root>/.reassay/events.jsonl`; fail closed on
  short write, fsync error, truncation or checksum mismatch.
- No kernel -> user imports.
- No permission parameters threaded through API calls. Caller identity comes
  from the authenticated request context only.
- No external network calls except explicit provider clients and opt-in OTLP.
- Errors never leak host paths, journal paths, tokens, provider credentials or
  raw provider response bodies.
- The web client under `web/` is not modified. Every route and JSON shape in
  section 3 must stay compatible with it.

## 2. Package layout

Version A:

```
internal/kernel/journal      append-only events, HLC, replay, fail-closed
internal/kernel/access       decisions, pledge break-glass, caller
internal/kernel/secret       vault, glob matching, host pinning
internal/kernel/filesystem   atoms, grammar, execute, undo, analyze, grep
internal/kernel/tape         events, turns, send, archive, boundary
internal/kernel/configuration revisions, traits, workflow DAG, validation
internal/kernel/provider     mock and loopback/https client
internal/user/workspace      register, execute, undo, reader projection
internal/user/project        project view, membership, workflow replacement
internal/user/experiment     arms, run, reverse undo, promote
internal/user/api            transport, middleware, static assets
internal/user/telemetry      W3C trace context, JSONL spans, OTLP opt-in
cmd/reassay                  listener, token load, graceful shutdown
```

Version B mirrors the same structure under `internal/alt/...` with its own
entrypoint `cmd/reassay-b`.

## 3. HTTP contract

`New(Options)` and `Handler() http.Handler` are exported from each `api`
package. Options:

```go
type Options struct {
    Root            string
    Token           string
    Version         string
    TurnRunDeadline time.Duration
}
```

`Handler` rejects `Host` unless it is `127.0.0.1[:port]`, `localhost[:port]` or
`[::1][:port]`. `/api/*` requires `Authorization: Bearer <token>` or
`X-ReAssay-Token: <token>` using constant-time comparison. JSON bodies are
capped at 1 MiB, reject unknown fields and reject trailing values.

Error envelope: `{"error":{"code":"...","message":"..."}}`. Codes and statuses:
invalid_input/invalid_command/path_unsafe 400, too_large 413, unauthorized 401,
forbidden 403, not_found 404, conflict/stale/archived/send_active 409,
internal 500.

Routes (identical to the legacy wire contract):

- `GET /api/health` -> `{status:"ok",version,time}`
- `GET /api/system` -> `{version,token_required:true}`
- `GET /api/workspaces` -> `{"items":[Workspace]}`
- `POST /api/workspaces` `{name,root}` -> 201 Workspace
- `GET /api/workspaces/{id}` -> Workspace
- `POST /api/workspaces/{id}/operations` `{source}` -> Operation
- `GET /api/workspaces/{id}/operations?after=&limit=` -> `{"items":[Operation],"next_after":n}`
- `GET /api/operations/{id}` -> Operation
- `GET /api/operations/{id}/eligibility` -> `{eligible:bool,reason:string}`
- `POST /api/operations/{id}/undo` -> undo Operation
- `GET /api/workspaces/{id}/files/{path}` -> `{state:PathState,text?:string}`
- `GET /api/projects` -> `{"items":[Project]}`
- `POST /api/projects` `{name,description}` -> 201 Project
- `GET /api/projects/{id}` -> ProjectView with ordered members, availability and sessions
- `PATCH /api/projects/{id}` `{name,description}` -> Project
- `POST /api/projects/{id}/members` `{workspace_id,position}` -> ProjectView
- `DELETE /api/projects/{id}/members/{workspace_id}` -> ProjectView
- `POST /api/projects/{id}/workflow` `{configuration_id,revision}` -> ProjectView
- `GET /api/configurations` -> `{"items":[Configuration]}`
- `POST /api/configurations` `{name,revision}` -> 201 Configuration
- `GET /api/configurations/{id}` -> Configuration
- `POST /api/configurations/{id}/revisions` -> Configuration
- `GET /api/sessions?project_id=` -> `{"items":[Session]}`
- `POST /api/sessions` `{title,project_id,workspace_id,parent_id,lineage_kind,lineage_seq}` -> 201 Session
- `GET /api/sessions/{id}` -> Session
- `GET /api/sessions/{id}/events?after=&limit=` -> SessionView
- `GET /api/sessions/{id}/grep?q=&limit=` -> `{"items":[Match]}`
- `POST /api/sessions/{id}/append` `{expected_seq,kind,content}` -> Event
- `POST /api/sessions/{id}/send` `{expected_seq,idempotency_key,configuration_id,configuration_revision,workspace_id,content}` -> Turn
- `POST /api/sessions/{id}/archive` -> Session

Legacy JSON field names and types are preserved. Additive fields are allowed.

## 4. Behavioral matrix

B-01 short write, fsync failure or truncated JSONL makes the journal sticky
failed and startup fails closed.
B-02 unregistered verbs, raw shell syntax and `.reassay/*` or `.git/hooks/*`
targets are denied at preflight with zero host mutation.
B-03 typed pledge break-glass rejects typos, model channel and paste under 3s;
accepts a hand-typed pledge held at least 3s.
B-04 pathological `a/**/**/**/**/**/b` glob completes in under 5ms; a secret
pinned to `api.openai.com` cannot resolve for `evil.com`.
B-05 registered grammar lowers `write`, `sed -i`, `echo >>`, `tee`, `truncate`,
`rm` to four reversible atoms; `rm` stays in an escape window; undo restores
the exact SHA256.
B-06 a stage-3 failure rolls stages 2 and 1 back in reverse order.
B-07 external modification after commit makes undo abort with conflict.
B-08 RE2 pattern matching on a 2 MiB pathological string finishes under 60ms.
B-09 symlink, junction, `../`, `eval` and subshell attempts are rejected;
analysis returns hard links, symbols, callers, callees and cross references.
B-10 stale `expected_seq` returns 409 `stale`; an in-flight turn sees only
events at or below its boundary sequence.
B-11 provider timeout after handoff records `delivery_unknown`, never `not_sent`.
B-12 duplicate send with the same idempotency key and payload returns the
cached turn; a different payload returns 409 `conflict`.
B-13 archive seals the session; purge needs a verified break-glass receipt.
B-14 workflow DAG nodes and secret references are validated; unmediated host
calls are rejected at revision registration.
B-15 a concurrent branch invalidating a read set before an irreversible pivot
halts and unwinds the reversible prefix.
B-16 a project with zero workspaces attaches sessions, adds a workspace,
migrates it and replaces the active workflow without interrupting sessions.
B-17 a two-arm experiment unwinds arm 2 operations in strict reverse order.
B-18 the three pages keep working against the unchanged web client.
B-19 a foreign Host or bad token is rejected at middleware before routing.
B-20 untrusted script text stays inert in the client and pathological filters
complete in under 2ms.
B-21 a 10 workspace, 10 session, 10000 event workload stays under 400 MiB.

## 5. Testing

- `test/unit/...`: package unit tests mirrored into `test/src/internal/...`.
- `test/hybrid/...`: one behavioral suite executed against both A and B HTTP
  handlers, with differential comparison of results.
- `test/mut/...`: mutation harness that applies operator mutations to a copied
  source tree and verifies the suite kills each mutant.
- `test/fuzz/...`: Go fuzz targets for parsers, validators, JSON decoding and
  path normalization in both versions.
