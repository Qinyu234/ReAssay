# `experiment` (Page 4)

> **Status**: **Designed 2026-12-02 (rev 2), unscheduled.** Phase 4 builds it; Phase 1–3 passively record only. Owner pin: single-player first; state purpose; support only common configuration-change patterns; do not hide essential complexity; who edits config is a principal question, not a product split.

- **Anti-references**: Langfuse-as-product (human observability SaaS), “one green run = truth,” trajectory macro replay as reproduction.
- **Links**: [`execution_history.md`](execution_history.md) · [`trace.md`](trace.md) · [`concurrency.md`](concurrency.md) · [`workflow.md`](workflow.md) · [`computer_use.md`](computer_use.md).

---

## 1. Purpose (single-player)

**Experiment leaves a defensible before/after when changing how work is done—then optionally promotes the winner back into configuration.**

It answers “is this way of working better?” not “how do we finish the job?” (that is [`workflow.md`](workflow.md)).

Single-player scope: one operator context, local record, no multi-tenant eval farm. **Any principal with sufficient grant may run or promote** (human or agent)—the product does not fork into “agent-only” vs “human-only” experiment apps. The *primary story* is still improving how the agent works; access control is capability, not species.

| Asks | Does not ask |
|---|---|
| Did this config change help, across k runs? | How do we finish a multi-step job? → workflow |
| Can we keep the winner without vibe? | How do we look like Langfuse? |

**Practice-complete claim:** §3 patterns cover ordinary single-player self-tuning. Richer designs (paired statistics platforms, online bandits, cross-org leaderboards) add **essential** complexity. Name it; do not smuggle it in under a thin UI—especially when an AI will confidently misuse a vague surface.

---

## 2. How agents (and operators) already change behavior

Same inventory as workflow; experiment’s job is to make **changing these** comparable:

| Surface | Typical knobs | Experiment role |
|---|---|---|
| Model / routing | model id, `thinking_effort`, provider | Variable cluster A |
| Persona / preset | prompts, skills, tool menu | Variable cluster B |
| Project teaching | `AGENTS.md`, skills files, fixtures, `index_snap` | Variable cluster C (pinned to `base_snap`) |
| Budget & authority | allowlists, budgets, lease/TTL, egress | Variable cluster D |
| Pace & memory | compact/trim policy | Variable cluster E |
| Playbook choice | which `WorkflowSpec` hash | Ablation across runbooks |

**Out of experiment’s variable registry:** build-time substrate constants (DDL invariants, OCC math, auth semantics). Those are engineering gates (tests, TLA+, mut+fuzz)—putting them in `ExperimentSpec` pretends a runtime promote can change them. That lie is expensive.

---

## 3. Supported patterns (whitelist)

### 3.1 A/B (or small matrix) config compare

Immutable `ExperimentSpec`: fixed task(s) + **one cluster** of variables moved at a time + `k` repetitions. Cells = lane forks. Metrics = **projections over spans** (pass rate, tokens, wall time)—not a second results database.

*Covers:* “new model feels better,” “new preset,” “new AGENTS.md.”

### 3.2 Golden regression sentinel

Fixed `base_snap` + task set; re-run after a config upgrade; failed cells remain first-class lanes.

*Covers:* silent quality drops after model/tooling upgrades.

### 3.3 Explicit promote

Winner write-back (preset / project files / budgets) is itself a recorded change. Single-player default: **approval-gated promote** (same family as destructive ops)—not because humans are a second product, but because self-endorsement without a gate is an integrity hole.

*Covers:* “keep the winner”; not “chat said it was fine.”

---

## 4. Explicitly incompatible

| Refused | Why (complexity named) |
|---|---|
| Replay recorded actions as “reproduction” | Replays the tape, not the task—fraud against the reason to record |
| Judge without identity | LLM-judge is an ordinary billed `context.send` under reservations; anonymous scores are un-auditable |
| One success as law | Non-determinism is first-class; `k` exists for a reason |
| Full Langfuse clone | Different product (human SaaS observe); we share span *shape*, not the product boundary |
| Early McNemar / heavy stats plane | Real complexity; defer until run volume forces it—do not fake rigor |
| Macro / puppet automation as experiment | Same as trajectory replay |

---

## 5. Thin core (implementation sketch)

- **`ExperimentSpec`** — CAS-pinned, immutable; mid-run prompt edit = new spec hash (anti-Goodhart).
- **Cell** — one branch per (assignment × repetition); budgets bound parallelism; no hidden scheduler state.
- **Oracle** — `(lane) → verdict` recorded as `experiment.oracle` with `oracle_id`, version, input CAS refs. Boxfile tests, golden diff, later `cu_assert`; judge calls bill like any send.
- **Metrics** — projections on read; caches/derived views are allowed as *derivatives*, never as truth (tension with read-heavy aggregates is real—admit derived_views when scale hurts; do not pretend JSON span scans stay free forever).
- **UI** — agent/RPC first (`run` / `compare` / `promote`); Page 4 can stay a thin filter over Time Tree lanes. Single-player does not need an eval IDE.

Preserved from earlier: passive Phase 1 recording; benchmark import/export adapters as **side doors** (task oracles), not the plane’s reason to exist; native language templates.

Honesty rules (still binding):

1. Replay the task, never the trajectory.  
2. Nondeterminism declared in the spec (`env_tier`, network, time policy).  
3. Oracles are suspects—identity travels with the verdict.  
4. Negative cells are first-class.  
5. Graders are read-only on the graded lane.

---

## 6. Phasing

- **Phase 1–3:** record everything; no experiment authoring UI required.
- **Phase 4 single-player:** A/B + sentinel + promote; RPC-shaped; thin read UI.
- **Later multiplayer / multiagent:** same patterns; principals and grants widen—**not** a new experiment metaphysics.

## Changelog

- 2026-12-02: Initial design (matrix + oracles + five use-case profiles).
- 2026-12-02 (rev 2): Owner direction—single-player first; purpose before machinery; whitelist A/B, golden sentinel, promote; multi-principal access (capability, not species); refuse hidden complexity; agent-modification inventory; build-time substrate excluded from variable registry; practice-complete claim for common patterns only.
