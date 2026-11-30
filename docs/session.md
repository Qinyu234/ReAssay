# `Session` (Page 2): Mental Flow, Chat Controls, Vertical Subagent Tree, and Triage Gates

> **Module Boundary**
> - **Owns**: Frontend `Session` (`mental_flow`) lifecycle, Page 2 two-level layout (Linear-style Triage + Vertical Subagent Tree $\to$ Claude Code-style Nord Dark chat stream), mandatory per-session controls (`/compact`, `Preset` switch, `(provider * model * thinking_effort)` switch), **strictly vertical subagents governed by explicit task + acceptance criteria under two zero-merge modes**, and `BlockingGate` human ergonomics.
> - **Delegates To**: [`tape.md`](tape.md) (pure 6-primitive `Tape` stream, `Preset` edit-tool adaptation, 3-API edge adapters), [`authority.md`](authority.md) (parent-configured subagent grant lattice, disjoint `path_prefixes`, Two-Room `tainted_private` check), [`concurrency.md`](concurrency.md) (`adopt_winner_snap`, non-blocking probe verification, `YieldedTool` async detach), [`backtracking.md`](backtracking.md) (decoupled Session vs. Workspace rewind & OTel `ES` trace export), [`workspace.md`](workspace.md) (Nord theme & MIT list primitives).

---

## 1. `Session` (`mental_flow`) vs. `Tape`

Backend `Tape`s are flat, immutable, single-writer `Message[]` streams. Frontend `Session` owns human cognitive flow:
- A single `Session` may span multiple sequential `Tape` segments (across `/compact` boundaries or `Preset` switches) while presenting one continuous mental thread.
- A `Session` tracks its active `branch_id` / `head_snap_id`, `gate_state`, `tainted_private` bit, active `preset_id`, and active `model_spec = (provider, model, thinking_effort)`.

---

## 2. Mandatory Per-Session Chat Controls

Every `Session` chat stream exposes three first-class controls directly in the control strip:

### 2.1 `/compact` (Prefix-Cache-Preserving Compaction)
1. `append(Tape_old, "instruct compact")` $\to$ `send(Tape_old, model_spec)` (maximizes provider KV prompt-cache hit across `1..K`).
2. `archive(Tape_old)`.
3. `create(preset_id, parent_tape_id=Tape_old, inherited_taint=Tape_old.tainted_private) -> Tape_new`.
4. `read(Tape_old, seq_summary) -> append(Tape_new, summary_blocks)`.

### 2.2 `Preset` (`system_prompt + tool_defs + edit_lowering_adapter`) Switch — With Two-Room Taint Guard
- Switching `Preset` mid-session seals the prior segment (`archive(Tape_old)` or branch cut at `seq_k`), invokes `create(new_preset_id, inherited_taint=Tape_old.tainted_private) -> Tape_next`, and carries selected context forward without mutating historical `Tape` headers.
- This also allows switching between model-adapted edit harnesses (e.g., Claude `str_replace` vs. Codex `apply_patch` vs. domestic-model tool `Preset`s).
- **Two-Room Security Guard**: If `Tape_old.tainted_private == true`, the Authority Gate **rejects** any switch to a networked `Preset` (`net_domains != ∅`, returning `ErrTaintedNetworkSwitch`).

### 2.3 `(provider * model * thinking_effort)` Selector
- Independently selectable per turn in the chat bar across the 3 standard wire protocols (**DeepSeek Official API** in Phase-1 MVP; extended presets in Phase 2 covering **OpenRouter**, **OpenCode**, **Volcengine / Ark**, OpenAI, Anthropic, Google Gemini, Kimi, GLM, Hunyuan, and custom-port **Ollama**; Alibaba Cloud / DashScope excluded).
- Provider edge adapters project `canonical_blocks` universally while scoping `provider_opaque_blocks` strictly to matching providers ([`tape.md`](tape.md)).

---

## 3. Multi-Agent Topology: Strictly Vertical Subagents (Zero-Merge, Two Modes Only)

Phase 1 excludes horizontal peer-to-peer multi-agent meshes (deferred in [`workflow.md`](workflow.md)) **and explicitly rejects multi-branch code merging**. In practice, subagent effectiveness comes from **extreme clarity of task specification + verifiable acceptance criteria**, whereas cross-agent merging and peer chatter degrade sharply (especially on weaker models).

Every subagent spawn therefore requires:
1. **Explicit Task & Acceptance Contract**: Written task specification + concrete acceptance criteria (e.g., failing test to pass, read-only audit questions, target output artifact).
2. **Parent-Minted Attenuated Grant**: $\mathcal{C}_{\text{child}} = \mathcal{C}_{\text{parent}} \sqcap \mathcal{C}_{\text{req}}$ (`max_depth - 1`) configured directly by the parent via [`authority.md`](authority.md).
3. **Exactly One of Two Zero-Merge Vertical Management Modes**:

### Mode A — Completely Isolated Parallel Execution (`Isolated Partition`)
- Parallel children operate on **completely non-overlapping scopes** enforced at the Authority Gate—sharing the parent `branch_id` directly with **zero branch forking and zero merging**:
  - Either all children are **strictly read-only (`mode = RO`)** on `base_snap_id` (parallel code exploration, audit, verification), OR
  - Each writing child holds **statically disjoint `path_prefixes`** (`Child 1: ["docs/"]`, `Child 2: ["tests/"]`) and reads only frozen shared interfaces outside its prefix; each child commits its disjoint writes straight onto the shared `branch_id` under standard `(ReadSet ∪ WriteSet) ∩ WritesSince = ∅` validation (followed by a parent-level verification pass for cross-file semantic integrity).
- Zero lateral communication, zero overlap, zero branch merging.

### Mode B — Central-Acceptance Competition (`Competitive Selection`)
- Parent forks $N$ isolated branches (`checkout_copy(base_snap_id)`) solving the **same** task + acceptance criteria (e.g., different `Preset`s, models, or prompt strategies).
- Each child runs independently in full isolation and returns `(candidate_snap_id, acceptance_receipt)` to the parent.
- The parent centrally evaluates candidates against the acceptance criteria and **adopts ONE winning `candidate_snap_id`** (`adopt_winner_snap`), leaving losing candidate branches untouched in append-only history for trace comparison. **Zero merging.**

```mermaid
flowchart TD
  Root["Root Session (Central Acceptor)\n[Explicit Task + Acceptance Criteria]"]

  subgraph ModeA["Mode A: Completely Isolated Parallel Execution"]
    Iso1["Subagent A1\n[RO Probe OR Disjoint Prefix P1]"]
    Iso2["Subagent A2\n[RO Probe OR Disjoint Prefix P2]"]
  end

  subgraph ModeB["Mode B: Central-Acceptance Competition"]
    Comp1["Candidate 1\n[Branch B1 from base_snap]"]
    Comp2["Candidate 2\n[Branch B2 from base_snap]"]
  end

  Root --> Iso1 & Iso2
  Iso1 & Iso2 -->|"Bounded Receipt (Zero Merge)"| Root

  Root --> Comp1 & Comp2
  Comp1 -->|"candidate_snap_1 + Receipt"| Root
  Comp2 -->|"candidate_snap_2 + Receipt"| Root
```

---

## 4. Page 2 Layout, `BlockingGate` Triage, and Decoupled Backtracking

- **Outer Triage & Vertical Subagent Tree (Linear Reference)**: Keyboard-driven queue (`@tanstack/react-virtual`) grouping sessions and collapsible vertical subagent trees in priority order: `BlockedHuman` $\to$ `Halted` $\to$ `YieldedTool` $\to$ `Running / Ready`.
- **Inner Chat Stream (Claude Code Skeleton in Nord Dark)**: Single-stream transcript with collapsible tool cards, inline compact diffs, principal badges, `stale_verification` notices, and child receipt / competition selection cards.
- **Four `BlockingGate` States**:
  - `Ready`: Active and eligible for turn execution.
  - `YieldedTool`: Long local `Boxfile` command detached asynchronously; local worker slots remain free for other ready sessions/branches.
  - `BlockedHuman`: Requires human decision (`Approve`, `Pick Winner`, `Edit & Resume`, or `Rewind`)—used for manifest updates, boundary `git` ops, or human-selected competition winners.
  - `Halted`: Scoped branch halt on conflict or `Watchdog` timeout, displaying the exact colliding `path:logical_line` atop the cleanly restored pre-step snapshot.
- **Decoupled Session Time-Travel**: Rewinding from `@ seq_m` copies `Tape` prefix `1..m` into a fresh branch and prompts an explicit choice:
  1. *Rewind conversation flow only* (preserve current `Workspace` files);
  2. *Rewind conversation & `checkout_copy(snap_k)`* (align `Workspace` to the snapshot recorded at `@ seq_m`).
