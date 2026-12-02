# Computer Use Plane (deferred capability — design pin)

Status: **design-pinned, not scheduled**. No v1 code. This document exists so
that when computer use lands, it lands as a first-class recorded capability
rather than a bolted-on MCP server. Owner directive 2026-12-02: evaluate
whether ReAssay should host computer use, how to record it, how it enters
experiments.

## 1. Verdict

**Yes — and the reason is the substrate, not the feature.** Computer use is
the least natively-auditable action class a coding agent can perform: file
ops leave bytes, shell leaves exit codes, but a mouse click leaves nothing
unless the substrate records it. The worse an action class's native
auditability, the more ReAssay's recording model (eh.* + Merkle CAS + HLC)
earns its keep.

Second reason: **screen content is the #1 prompt-injection vector for
computer-use agents.** A screenshot is untrusted input that happens to be
pixels. ReAssay is (to our knowledge) the only substrate with a two-room
taint model in which that observation is a first-class citizen rather than an
afterthought.

**Hard constraint: no generic OS-wide input injection.** Capability is
tiered by *environment reversibility* (§2), because rewind semantics are only
meaningful if the environment the agent acted on can be restored. Rewinding
the workspace trees does not un-click a purchase button.

## 2. Capability tiers (by environment reversibility)

| Tier | Environment | Reversibility | Status |
|---|---|---|---|
| `browser` | CDP-driven browser, dedicated profile | Profile dir is a directory → checkpointable in the Merkle/CAS model like any tree | **First target** |
| `vm` | Full OS in VM (Hyper-V on Windows hosts) | VM checkpoint/restore gives true rewind of world-effects | Later |
| `host` | Raw input injection into the user's desktop | None. World-effects only | **Rejected** (no plan) |

The tier is a property of the capability token: `computer` class, scope =
`{tier, display_id, window_allowlist}`. `cu_act` is **destructive tier** for
approvals purposes (typed confirmation when crossing a taint boundary,
reusing §7.3 of `frontend.md`); `cu_observe` is read-tier but **taints**.

## 3. Recording model

New operator family `cu_*` (contract addition, Phase-later):

- `cu_session_open {tier, scope} -> {display_id, checkpoint_snap_id}` —
  opening a session checkpoints the environment (browser profile dir or VM
  state) so the run starts from a recorded, restorable state.
- `cu_observe {display_id, mode: screenshot|a11y|both} -> {shot_cas, a11y_cas, hlc}`
- `cu_act {display_id, action} -> {pre_shot_cas, post_shot_cas, hlc}` —
  action is structured JSON (`click {x,y,button}`, `type {text}`,
  `key {chord}`, `scroll`, `drag`, all in display-relative coordinates).

Recording rules:

1. **Pixels are CAS blobs, never inline.** Spans and events carry
   `*_cas` content hashes, consistent with the ids+HLC notification rule;
   the frontend fetches blob bytes on demand. Screenshot-heavy traces must
   not bloat `tx_log`.
2. **Dedup is a storage concern, not a contract concern.** Consecutive
   frames share most content; CAS chunk-level dedup handles this. An
   optional keyframe+delta encoding is permitted behind the same CAS
   identity (the hash addresses the *decoded* frame).
3. **Every action is a span pair**: `computer.act` span carries the
   structured action + pre/post shot hashes + wall time; it nests under the
   issuing tool-call span like any other operator.
4. **Observations taint.** `cu_observe` output enters context with a taint
   tag equivalent to untrusted net content (`context.md` two-room rules).
   Screen-derived text can never silently satisfy an approval or widen
   egress.
5. **World-effects are marked non-rewindable** until the environment tier
   supports checkpoint/restore. Rewind across a `computer.act` span shows
   the span and its effects as an explicit boundary ("the world moved here;
   workspace state rewound, screen state did not") — the same honesty
   rule as egress, not a silent gap.
6. **Billing/reservations unchanged.** `cu_*` tool calls are ordinary
   egress-affecting tool calls for `context_send_reservations` purposes;
   no new reservation class.

## 4. Interaction with existing invariants

- **Two-tree boundary unchanged.** `cu_*` never touches `host_path` trees
  directly; its effects live in the environment (browser/VM), which is a
  *third* state domain with its own checkpoint identity
  (`checkpoint_snap_id`).
- **Approvals**: destructive-tier `cu_act` crossing a taint boundary uses
  the existing typed-egress card shape (frontend.md §7.3); the header
  invariant reads e.g. `Tainted session may not act on untrusted screen
  content`.
- **Global Time Tree**: `computer.act` spans hang off `tx_log` like any
  span; lanes, A/B selection, and ancestor traces inherit with zero new
  tree machinery. The frontend `panelKind: 'external'` dockview seam
  (frontend.md §9) is the reserved display surface for a live view of
  `display_id`.

## 5. Experiments

Computer use is where the experiment plane stops being optional — cu runs
are nondeterministic by nature, so single runs prove nothing.

1. **Lane = environment fork.** Each experiment lane running `cu_*` gets its
   own environment session (separate browser profile checkpoint / VM
   checkpoint). Two lanes never share a mouse. Without this, cu experiments
   cannot run in parallel — this is a hard prerequisite, not a nicety.
2. **Action-trace comparison as a first-class metric.** Because every action
   is a structured span, N runs of the same task yield N comparable action
   traces: path divergence points, action count, wall time, token cost.
   Experiment scoring consumes spans, not screen recordings.
3. **Oracles are computer use too.** Success assertion is `cu_assert`:
   golden screenshot CAS hash with tolerance, or an a11y-tree predicate
   (e.g. `role=button[name=Save] exists`). Oracles are recorded as spans in
   the run, so a flaky oracle is itself auditable.
4. **Replay honesty.** Re-running a lane replays the *task*, not the
   recorded actions; recorded traces are evidence, not a macro. (Macro
   replay is a separate, explicitly nondeterministic-hostile feature, out of
   scope here.)

## 6. What we reserve now (cheap, non-negotiable)

- Span namespace `computer.*` reserved in `schema_and_contracts.md`.
- Capability class `computer` reserved in the token grammar (tiers
  `browser|vm`; `host` permanently unallocated).
- `panelKind: 'external'` seam already reserved (frontend.md §9) — confirmed
  sufficient; no additional frontend reservation needed.
- Nothing else. No tables, no operators, no code until a scheduled phase.

## 7. Open questions

- Browser profile checkpointing granularity: whole-profile CAS snapshot per
  `cu_session_open` may be heavy; incremental (copy-on-write overlay) likely
  needed. Decide with measurements, not now.
- a11y tree serialization format (CDP Accessibility tree dump is
  Chrome-shaped; cross-browser generality is a `vm`-tier problem).
- Whether `cu_act` on a `browser` tier inside a Boxfile sandbox is
  meaningful (sandboxed agent driving host browser) or whether `cu_*` always
  implies the sandbox provides its own display. Leaning: the latter.

## Changelog

- 2026-12-02: Initial pin. Verdict: yes, tiered by environment
  reversibility (`browser` first, `vm` later, `host` rejected); recording =
  `cu_*` operators + CAS-hash screenshots + tainted observations +
  non-rewindable world-effect marking; experiments = per-lane environment
  forks + action-trace metrics + `cu_assert` oracles. Motivation: computer
  use is the least natively-auditable action class and screen content is
  the primary prompt-injection vector — both are exactly what the substrate
  exists to record and taint.
