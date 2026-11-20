# ADR-0034 Dangerous operation authorization

> **Terminology note (2026-11-16)**: historical wording in the body (e.g. world / 「世界」/「指令」/「记录→视图→操作」) is kept unchanged. Current narration follows the banned-word list and standard-word main column in [../reference-es.md](../detail/reference-es.md) §0; for mechanism truth see [../contract.md](../contract.md).

Status: accepted

## Context

G2 Permission / sufficient reversibility; [`0025`](0025-append-only-log-epov.md), [`0030`](0030-kernel-meta-registry.md). Destroying a Workspace, a history range, or a data object goes past ordinary Caps: unrecoverable, and may implicate related worlds. The user ruled that it must go through **Kernel five-step authorization**, and the audit **must not** carry the destroyed content.

## Decision

Applies to: destroying a specified **Workspace**, a **history range** (seq/time window), or a **data object** (path/table row etc.). Always through Kernel; bypass forbidden.

1. **Raise the request**  
   The caller submits a destruction intent: target type + identifier (workspace id / seq window / object key) + requester `permission_id`.
2. **Risk disclosure**  
   Kernel produces a risk list (describes scope only, does not feed back the body to be destroyed): affected scope, unrecoverable items, related Workspaces, dependencies. No commitment may be entered before risks are shown.
3. **Active commitment**  
   The user gives explicit authorization via **voice / handwriting / typing** (modality recorded in the commitment record). Silence, default checkboxes, proxy clicks do not constitute commitment.
4. **Verify authorization**  
   Kernel checks: authorization source, target scope matches the request, validity period, binding to this operation (no reuse of another authorization). Failure = refusal and a denial record.
5. **Execute and leave a trace**  
   Execute the destruction; append **authorization + execution audit** (target identifier, risk summary hash, commitment modality, verification result, HLC/seq). **The audit body must not contain the destroyed content.**

## Pinned

- Ordinary `AuthTemplate::admit` (Caps) is **insufficient** to allow dangerous destruction; the five steps must be completed.  
- Audit lives on the Kernel Log / `log_record` side; it is an event/denial or a dedicated `danger_audit` kind — **not** writing the wreckage back to FS to pose as evidence.  
- Commitment channels (voice/handwriting/typing) are captured by the host; Kernel only verifies the declared commitment record shape and does not embed an ASR/handwriting engine.

## Current state (aligned with code)

`src/kernel/danger.rs` + `Kernel::danger_execute`: request · risk · commitment verification · **execute destruction** · audit event (no wreckage).  
Workspace = clear the directory; DataObject(fs) = delete the path; HistoryRange = truncate `events.jsonl` (keep `seq < from`, drop lines in the range and after). The host must still capture the commitment modality.

## Consequences

- Benefit: irreversible destruction has an active commitment and a verifiable binding; the audit does not leak the wreckage a second time.  
- The host must still wire the commitment UI; the risk list precedes execution. Landing: `danger.rs` / `Kernel::danger_execute`.
