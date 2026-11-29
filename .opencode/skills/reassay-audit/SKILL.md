---
name: ReAssay Architecture Audit
description: Audit ReAssay changes for abstraction drift, security boundaries, append-only history, causal ordering, and maintainability. Use before completing any non-trivial backend or frontend change.
---

# ReAssay Architecture Audit

Use this skill when reviewing or finishing a ReAssay change. The goal is to keep
the implementation aligned with `docs/CORE_ABSTRACTIONS.md` and
`docs/architecture/FOUNDATION.md`, not merely to make tests pass.

## Workflow

1. Read the changed-file list and the two architecture documents above.
2. Trace each changed public operation across API, service, store, and adapter
   boundaries. Identify where authority, validation, and persistence happen.
3. Check the invariants below. Report violations with file paths and a concrete
   failure scenario; do not propose abstractions without a current caller.
4. Run the relevant tests, race tests, and static checks. Distinguish "verified"
   from "not exercised".
5. Finish with a short risk-ranked summary. A clean test suite is not evidence
   that an invariant holds if the invariant has no test.

## Non-negotiable invariants

- Workspace registration and every Workspace operation pass through the trusted
  Workspace service. No API handler, model provider, or UI accesses host paths.
- Unsupported filesystem syntax is rejected before execution. Input is never
  passed to a general-purpose shell.
- Every mutation has a prepared inverse and preconditions. If an inverse cannot
  be prepared, the mutation does not run.
- Composite commands record source stages, atomic operations, ordering, results,
  and rollback outcomes. Independent work is not falsely described as causal.
- Project membership only references Workspaces. It never copies, moves, or
  deletes Workspace contents, and membership never grants access by itself.
- Session history is append-only. No public operation updates, truncates,
  reorders, or deletes events.
- `send` uses a fixed committed sequence boundary. Late input intended for that
  send is rejected as stale, not silently moved to another turn.
- A send records the user message, request handoff, delivery evidence, response,
  tool calls, and tool results as distinct events when known.
- Provider timeout after handoff is "delivery unknown", not "not sent". Retries
  use an idempotency key and never hide an ambiguous prior outcome.
- Provider failures are failure events, never successful assistant responses.
- Session services never mutate Workspaces directly; tool execution goes through
  the Workspace service.
- Secrets are never written to Session events, Workspace operation records,
  traces, API responses, logs, or model-visible context.
- `kill` is terminal. Later append/send operations fail; read/grep remain usable.
- HLC timestamps correlate events but do not replace permissions, sequence
  boundaries, dependency records, or resource conflict checks.
- Permission and data security outrank causal correctness, which outranks
  throughput.

## Abstraction-drift checks

Flag any of the following unless a concrete present requirement justifies it:

- An interface with one implementation and no test, alternate adapter, or trust
  boundary.
- A generic repository, event bus, workflow engine, plugin system, or permission
  framework introduced before there are two real variants.
- Domain types imported from HTTP or storage packages.
- Business rules duplicated in handlers, CLI, UI, and services.
- A "checkpoint", "undo", "reversible", or "sent" claim broader than the recorded
  evidence supports.
- Provider-specific fields leaking into Session domain events.
- Frontend state derived independently from server-authoritative records.
- Broad context values or global mutable service locators.
- Error strings used as programmatic control flow.

## Test expectations

For a non-trivial change, look for tests at the lowest useful boundary:

- parser/validation: hostile input and unsupported syntax;
- path security: absolute paths, `..`, symlinks/junctions, Windows names;
- mutation: inverse prepared before effect, conflict rejection, rollback order;
- Session: concurrent append/send, stale boundary, idempotent retry, kill;
- API: authentication, authorization, malformed input, secret redaction;
- persistence: restart/replay, append-only behavior, interrupted writes;
- provider: timeout ambiguity, explicit failure, fixed context boundary.

## Output format

```text
## Findings
- [severity] path — invariant or drift — concrete failure scenario

## Verification
- passed: ...
- not exercised: ...

## Risk
- low/medium/high — why
```
