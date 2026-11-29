# Operational Guide and Agent Verification Playbook

Status: active operational and verification contract. Read `FOUNDATION.md`,
`ACCEPTANCE.md`, and `WEB.md` first.

This document equips working agents (implementation, testing, and audit
subagents) with a step-by-step operational mental model and self-check heuristics
for building, exercising, and verifying ReAssay modules.

---

## 1. The Agent's Mental Model of ReAssay

When writing or reviewing code in ReAssay, every working agent must verify five
non-negotiable invariants before declaring any task finished:

1. **No Ambient Authority (Complete Mediation)**
   - Can a handler, provider, or script touch a host path without passing
     through `workspace.Service` and `os.OpenRoot`? If yes, it is a blocker.
   - Are caller grants checked at the service boundary—and rechecked before each
     provider round in `Session.Send`?

2. **Constructive Reversibility (`InverseWitness` Before Mutation)**
   - Does any filesystem mutation occur before `workspace.atom_prepared` and its
     durable backup/quarantine file are synced to disk?
   - If a operation cannot produce a valid `InverseWitness` or crosses an
     external egress horizon, is it treated as `irreversible` and gated on
     `irreversible_wait_limit` (`5s` default, fail-closed)?

3. **Fixed Causal Boundary vs. Physical Execution Order (SSI Read-Set + Saga Pivot)**
   - Does `Session.Append` or `Session.Send` ever silently accept an event when
     `ExpectedSeq != session.NextSeq-1`? It must reject with `ErrStale` (`409`).
   - Does the provider context snapshot ever include an event with
     `Seq > BoundarySeq`? Never.
   - **Read-After-Write / Write-After-Read Causal Divergence**: Physical
     arrival order is not causal order. When an agent reads file state $S_0$ and
     then proposes a write or an irreversible action, verify that the **Read-Set
     Witness** (`BoundarySeq` + read `PathState.SHA256`) is still valid. If a
     concurrent write mutated $S_0 \rightarrow S_1$, any reversible Saga prefix
     must unwind via its `InverseWitness` (inverse element) and any irreversible
     **Saga Pivot** action must be **called off (halted)** before execution.

4. **Honest Failure and Delivery Semantics**
   - Is a timeout after request handoff ever reported as `not_sent`? It must be
     recorded as `delivery_unknown`.
   - If an undo fails partway through, is the operation ever marked
     `rolled_back`? It must be marked `unresolved` and preserve its backup
     evidence.

5. **Context Engineering Purity & Zero Secret Leakage**
   - Are `persona`, `skills`, `system_prompt`, and `tools` treated as immutable
     `Configuration` revision traits without leaking raw API keys, tokens, or
     host filesystem paths into journals, telemetry spans, or error messages?

### 1.1 Destructive Maintenance Rule

- A semantic change to a function, component, type, or test means deleting and
  rewriting that whole unit. Do not accumulate local patches, compatibility
  branches, or dual old/new state paths.
- Rewrite affected callers, tests, and contract documentation in the same pass.
  Remove obsolete behavior instead of preserving it behind a flag.
- Mechanical formatting and pure renames may remain mechanical. Any change to
  control flow, state ownership, API shape, or user-visible behavior requires a
  whole-unit rewrite.
- The final diff must show one coherent implementation with no orphaned branches
  or dead compatibility code.

---

## 2. Usage Details & Operational Scenarios to Verify

Working agents must trace their implementation against these four concrete usage
workflows:

### 2.1 Scenario A: Workspace & File(system) Operations + Per-File Traceback

1. **Register**: Admin registers a canonical directory root (`ws_...`).
2. **Execute Composite**: Caller submits a multi-line restricted command script.
   - Parser validates all lines upfront. Any syntax error fails with zero
     journal records and zero host changes.
   - For each mutation stage, verify the exact journal sequence:
     `operation_started` $\rightarrow$ `atom_started` $\rightarrow$
     `atom_prepared` (with `Before` SHA-256 and backup) $\rightarrow$ host apply
     $\rightarrow$ `atom_finished` (with `After` SHA-256) $\rightarrow$
     `operation_finished`.
3. **Per-File Traceback Reconstruction**:
   - Given a relative file path (e.g., `src/main.go`), the system must be able
     to list every committed atom touching that path in sequence order, expose
     its `Before` and `After` `PathState`, and cross-link to any `session.id` /
     `turn.id` that emitted a `workspace.operation` reference to that
     `operation.id`.
4. **Preflight Undo**:
   - Before undoing `op_...`, group committed atoms by affected path and verify
     the current on-disk fingerprint matches the last committed atom's `After`
     state. If an external editor modified the file in the meantime, fail fast
     with `ErrConflict` before running any inverse.
5. **Code Mode Script Verification**:
   - Check that registered scripts belong to the 5-language cap.
   - Verify Stage 1 static pre-scan rejects or intercepts raw shell/process
     spawning (`os/exec`, `subprocess`, `child_process`, `eval`), paving the way
     for Stage 2 function substitution into ReAssay primitives.

### 2.2 Scenario B: Session Lifecycle, Fixed-Boundary Send, and `archive`

1. **Create & Append**: Create `ses_...` (`seq=1` is `session.created`). Append
   `context` or `note` with `ExpectedSeq=1` (`seq=2`).
2. **Concurrent Send vs. Stale Append Race**:
   - `Send` with `ExpectedSeq=2` appends `message.user` (`seq=3`) and
     `turn.started` (`seq=4`, `BoundarySeq=4`) atomically under the Session
     lock, then releases the lock for the provider network call.
   - While the provider call is in flight, a late `Append` arriving with
     `ExpectedSeq=2` must immediately fail with `ErrStale`.
3. **Idempotent Retry**:
   - Repeating `Send` with the same `IdempotencyKey` and identical payload returns
     the existing `Turn` without invoking the provider twice.
   - Repeating `Send` with the same `IdempotencyKey` but a different payload
     returns `ErrConflict`.
4. **Archive Sealing**:
   - Calling `Archive` (`POST /api/sessions/{id}/archive` or
     `reassay session archive <id>`) while a send is running returns
     `ErrSendActive` (`409 send_active`).
   - Calling `Archive` when idle appends `session.archived`, transitions state
     to `archived`, and permanently rejects all future `Append` and `Send` calls
     with `ErrArchived` (`409 archived`) while keeping `Read` and `Grep` active.

### 2.3 Scenario C: Parse-Time Lineage Stitching & First-Person Model POV

1. **Keep the Kernel Simple**:
   - Do not add complex branching tables to `internal/store`.
   - When a user forks at `@ seq K`, creates a direct continuation (`inherit`,
     where `compact` is rendered as a specialized subagent pattern), or spawns a
     subagent (`sub`), record the parent reference (`parent_session_id`,
     `parent_seq`, `lineage_kind`) in initial metadata/context events.
2. **Verify Parse-Time Stitching**:
   - Check that the Lineage Graph view toggle in Page 2 accurately reconstructs
     `create`, `inherit` (`compact`), `fork`, `sub`, and `archive` nodes purely
     by reading Session headers and initial reference events.
3. **Verify First-Person Model POV (`@ seq K`)**:
   - When the user scrubs the Tape cursor to `@ seq K`, verify that the
     reconstructed view displays the exact `Configuration` revision active at
     that turn, the system/persona/skills prompt, tool definitions, and only
     the conversation/tool events `<= K` that were visible to the model.

### 2.4 Scenario D: Three Full-Screen Pages & UI Guardrail Audit

When implementing or reviewing `web/`, inspect each of the three full-screen
pages against the `reassay-frontend` checklist:

- **Page 1 (`Edit`, Workspace & File(system))**: Full-screen IDE file tree, code
  viewer with the Per-File Traceback timeline bar, and bottom restricted Terminal.
- **Page 2 (`Brief`, Project & Session)**: Full-screen daily hub with in-place
  view switching between Modern Dialogue, First-Person Model POV Tape, and
  Parse-Time Lineage Graph.
- **Page 3 (`Assay`, Configuration & Experiment)**: Full-screen Langfuse-style view
  managing immutable Configuration revisions (unifying persona, skills, system
  prompts, and tools as outbound/inbound context engineering) and experiment
  trace comparisons.

---

## 3. Step-by-Step Self-Check Loop for Working Agents

Before any subagent returns a completion report, it must run through this exact
verification sequence:

### Step 1: Contract Diff Check
- Compare every exported Go struct, function signature, JSON tag, error sentinel,
  HTTP route, status code, and CLI flag against `docs/architecture/*.md`.
- Verify that `archive` (`StateArchived`, `session.archived`, `ErrArchived`,
  `/api/sessions/{id}/archive`, `reassay session archive`) is used consistently
  with zero leftover `kill` identifiers.

### Step 2: Failure-Injection & Boundary Thought Experiments
Ask and test these six questions against your code:
1. *"What happens if disk write returns a short count or `fsync` fails?"*
   $\rightarrow$ Store must enter `ErrFailed` and reject all subsequent appends.
2. *"What happens if a symlink or Windows junction is placed inside a Workspace?"*
   $\rightarrow$ `fingerprint` and `os.OpenRoot` must reject it with `ErrPathUnsafe`.
3. *"What happens if the provider TCP connection drops 40 seconds after `turn.sent`?"*
   $\rightarrow$ Turn finishes with `status: "delivery_unknown"`, never `not_sent`.
4. *"What happens if the process crashes and restarts right after every state transition?"*
   $\rightarrow$ `New(...)` replay must reconstruct identical in-memory state or fail closed on corruption.
5. *"What happens if an API response or error is logged or returned to the client?"*
   $\rightarrow$ Grep test outputs to ensure no absolute host path, backup path, token, or `APIKeyEnv` value appears.
6. *"What happens if an attacker puts `<img src=x onerror=alert(1)>` in a Session title, file content, or error message?"*
   $\rightarrow$ Web client renders strictly via `textContent` / DOM creation; `innerHTML` is forbidden.

### Step 3: Automated Gate Execution
Run the canonical validation suite from `ACCEPTANCE.md`:

```powershell
tsc -p web/tsconfig.json
go run ./test/lint
go vet ./internal/... ./test/lint
powershell -NoProfile -ExecutionPolicy Bypass -File test/run.ps1
```

If `tsc` is unavailable, record `frontend_typecheck` as BLOCKED. Do not edit
generated JavaScript or claim frontend verification passed.

### Step 4: Structured Audit Report
Conclude every module handoff with the mandatory evidence block from
`ACCEPTANCE.md` §4 (`Implemented files`, `Tests added`, `Audit findings`,
`Known limitations`, `Security/restart/concurrency evidence`).
