# `workflow` (Page 3)

> **Status**: **Designed 2026-12-02 (rev 2), unscheduled.** Phase 4 builds it; Phase 1–3 ship the read-only trace/run view only. Owner pin: single-player first; state purpose; support only common agent-work patterns; do not hide essential complexity.

- **Anti-references**: n8n (graph product), generic BPM/compensation engines.
- **Links**: [`trace.md`](trace.md) · [`execution_history.md`](execution_history.md) · [`authority.md`](authority.md) · [`experiment.md`](experiment.md) · [`computer_use.md`](computer_use.md).

---

## 1. Purpose (single-player)

**Workflow turns a goal that does not fit in one session into a recorded multi-step action that can pause, resume, and stop honestly at irreversible boundaries.**

In single-player, a human is the operator; the agent is labor inside steps—not a second account. The plane exists so “do the thing” survives crash, approval, and rewind without inventing a second runtime beside `eh.*`.

| Asks | Does not ask |
|---|---|
| How does this job finish across steps? | Is configuration A better than B? → [`experiment.md`](experiment.md) |
| Where did we stop, and is the world still consistent? | How do we market a visual automator? |

**Practice-complete claim:** the patterns in §3 cover ordinary single-player agent work. Other combinations (arbitrary DAGs, hidden retry machines, cross-system sagas) are *essentially* more complex. That complexity is real; with AI in the loop, obscuring it is worse than refusing it.

---

## 2. How agents already reshape work (inventory)

These are the common ways people already change “how the agent works”—not a feature wishlist:

| Surface | What changes | Workflow relevance |
|---|---|---|
| Model / routing | model, `thinking_effort`, provider | Usually an **experiment** variable; workflow only pins a template per step |
| Persona / preset | system narrative, skills on/off, tool menu | Step session template |
| Project teaching | `AGENTS.md`, repo skills, fixtures, index snaps | Inputs as CAS / `base_snap` |
| Budget & authority | allowlists, capability budget, lease, egress | Step budgets; gates reuse approvals |
| Pace & memory | `/compact`, trim policy | Step or loop policy—not a new engine |
| Collaboration shape | subagent delegate, fan-out width | **Advanced** pattern only (§3.3) |
| Fixed playbooks | “fix → test → PR” scripts | **Chain** (§3.1) |

---

## 3. Supported patterns (whitelist)

Only these. Compatibility means: substrate already has the pieces; workflow is a thin supervisor over them.

### 3.1 Chain (default)

Step output → next input **by CAS ref only** (no inline bytes, no side channel). One failure stops the run. Human gates = existing approvals / `WaitingHuman`.

*Covers:* multi-step coding, RAG ingest→index→retrieve→answer, linear ops playbooks.

### 3.2 Bounded oracle loop

Act → assert → if fail, retry up to `max_iterations`. Assert = test exit, `eh.diff` golden, or later `cu_assert`. Verdicts are `workflow.signal` / oracle spans—not log grepping.

*Covers:* “edit until tests pass”; not `while true`.

### 3.3 Fan-out / fan-in (advanced, optional in single-player v1)

Decompose → N workers on sibling branches → merge. Merge = **existing OCC + scoped halt + test/oracle gate**—no third conflict class. Single-player v1 may omit shipping this; when shipped, it stays this shape.

*Covers:* coding/science swarm **when the operator already delegates**. Not a reason to build a graph editor.

### 3.4 Human gate (already shipped)

Not a new pattern—workflow embeds the existing approval family at step boundaries.

---

## 4. Explicitly incompatible

| Refused | Why (complexity is named, not softened) |
|---|---|
| Free-form DAG / n8n canvas | No canonical history coordinate; two operators see two graphs; deep-link lies |
| Hidden-state retry scheduler | Breaks crash-equivalence with the span log; Temporal-class problem we decline |
| Distributed compensation / sagas | External effects are **non-rewindable** (honesty rule); fake undo is worse than a marked boundary |
| Chat transcript as control plane | Session narrative ≠ durable orchestration |
| OOXML-native steps | Format fights CAS/diff/merge; produce office files as opaque blobs via sandboxed code ([prior pin](workflow.md) retained in spirit—see changelog) |
| Engineering CI of ReAssay itself | OCC/DDL/gates are product engineering, not workflow runs |

---

## 5. Thin core (implementation sketch)

- **`WorkflowSpec`** — immutable CAS JSON: step templates, CAS edges, budgets (`wall`, `tokens`, `max_iterations`, optional `max_fan_out`). Edit = new hash.
- **Run** — rooted lane subtree (`workflow.run`); fork/diff/rewind = existing Time Tree machinery.
- **Orchestrator** — no private state. Decisions are pure functions of recorded spans, or an intent span is written before acting. Kill −9 → rebuild frontier from `workflow.*` spans. On every delegate/resume, **re-check authority** (spawn-time grant ≠ resume-time grant).
- **Compensation** — internal: `eh.rollback_to`. External: never; mark non-rewindable.

Properties worth testing when built (conditional wording): if the orchestrator keeps private state, crash recovery diverges; if edges carry inline bytes, CAS identity and replay rot.

---

## 6. Phasing

- **Phase 1–3:** read-only trace / run table over `trace_span_*` (placeholder UI stays).
- **Phase 4 single-player:** chain + oracle loop + human gate; fan-out when delegation is real.
- **Later:** multiplayer is the same patterns under multi-principal grants—not a second workflow product.

## Changelog

- 2026-12-02: Initial topology-first design from five use cases.
- 2026-12-02 (rev 2): Owner direction—single-player first; purpose before topology; whitelist chain / oracle loop / optional fan-out; name refused complexity instead of absorbing it; agent self-modification inventory; practice-complete claim for common patterns only.
