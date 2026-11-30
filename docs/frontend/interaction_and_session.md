# Frontend Module: Human Reader-First Interaction and `Session` Tree Flow

> **Module Boundary**
> - **Owns**: Human interaction primitives on `Workplace` (Reader-First navigation, Logical vs. Visual line bridge, cursor, selection, delete, copy-paste), frontend `Session` (`mental_flow`), per-session chat controls (`compact`, `Preset` switch, `provider * model * thinking_effort` switch), **strictly vertical tree-structured subagents**, and `BlockingGate` ergonomics.
> - **Delegates To**: [`../backend/filesystem.md`](../backend/filesystem.md) (`sed`/`rm` contracts), [`../backend/tape.md`](../backend/tape.md) (`Tape` 6 primitives), [`../systems/authority.md`](../systems/authority.md) (universal permission gate & subagent grant attenuation), [`three_pages.md`](three_pages.md) (Nord theme & Page 1–3 layouts).

---

## 1. Human Interaction on `Workplace`: Reader-First + Minimal Edit Primitives

Models interact with files via Bash instructions; **humans interact via reading, cursor placement, deletion, and copy-paste**, leaning decisively toward a **smooth Reader**:

### 1.1 Reader-First Coordinate Bridge (Logical vs. Visual Lines)
- **Logical Line (`1..N` split on `\n` + UTF-8 byte offset, bound to `blob_sha256`)**: The sole coordinate system transmitted over backend contracts (`cat`, `sed`, diagnostics, comments, symbol references).
- **Visual Line (soft-wrapped rows & rendered Markdown/HTML block heights)**: Maintained purely in the client layout engine via `LogicalLineSpan <-> VisualDOMBlock`. Clicking **`Source <-> Rendered`** transitions smoothly in place anchored to the active logical line.

### 1.2 Human Edit Primitives Lowered Through the Authority Gate
Human edits route through the exact same `Authority Gate` (`Human` principal token) and reversible `Filesystem` primitives as model edits:

| Human Gesture | Frontend Coordinate | Mediated Backend Lowering | Concurrency & Backtracking Behavior |
|---|---|---|---|
| **Cursor / Range Selection & Copy** | `(path, start_line:col .. end_line:col)` | Client read over `cat`-loaded `blob_sha256` | Records `(path, blob_sha256)` in edit buffer `ReadSet`. |
| **Type / Paste / Replace** | Selected logical span + UTF-8 text | Coalesced into `sed(path, start_line, end_line, new_text, base_snap_id)` | Checked against concurrent commits via `ReadSet`; generates exact reverse `sed`. |
| **Delete / Backspace** | Selected logical span $\to$ `""` | `sed(path, start_line, end_line, "", base_snap_id)` | 100% reversible via snapshot scrubber or backward `sed`. |
| **Tree Delete / Rename / New** | Path item | `rm(path)` / `mv(src, dst)` / `sed` (new file) | Soft-delete retains CAS blob (`rm_restore`); non-overwriting `mv`. |

---

## 2. Frontend `Session` (`mental_flow`), Chat Controls, and Vertical Subagent Tree

Backend `Tape`s are flat 6-instruction `Message[]` streams. Frontend `Session` owns human cognitive flow, session-level switches, and hierarchical subagent trees:

### 2.1 Mandatory Per-Session Chat Controls
Every `Session` chat view exposes three first-class operational controls:
1. **`/compact` (Prefix-Cache-Preserving Compaction)**:
   - `append(Tape_old, "instruct compact") -> send(Tape_old)` (hits provider KV cache on `1..K`) $\to$ `archive(Tape_old)` $\to$ `create(preset_id) -> Tape_new` $\to$ `read(Tape_old, seq_sum) -> append(Tape_new, summary)`.
2. **`Preset` (`system + tool_defs` / Persona) Switch**:
   - Switching `Preset` mid-session seals the current segment (`archive(Tape_old)` or branch cut `@ seq_k`), invokes `create(new_preset_id) -> Tape_next` with the new `system_prompt` and `tool_defs`, and appends the carried context—never mutating historical `Tape` headers.
3. **Model Tuple Switch (`provider * model * thinking_effort`)**:
   - Directly selectable per turn in the chat bar as an explicit product tuple `(provider, model, thinking_effort)` (e.g., switching vendor, model tier, or reasoning budget on the fly). Passed as `model_spec` to `Tape.send` while `Tape` storage stays provider-agnostic.

### 2.2 Multi-Agent Topology: Strict Vertical Subagents Only (Tree Structure)
Multi-agent orchestration must choose cleanly between vertical hierarchy and horizontal peer graphs rather than mixing both:
- **ReAssay Adopts Strictly Vertical Subagents (`Parent -> Child` Tree)**:
  - Every `Session` topology forms a strict **rooted tree**. A parent node spawns a child subagent with a narrower task prompt and a monotonically attenuated grant $\mathcal{C}_{\text{child}} = \mathcal{C}_{\text{parent}} \sqcap \mathcal{C}_{\text{req}}$ (`depth - 1`).
  - Child subagents run on isolated child `Tape`s and return only a bounded result/snapshot summary up to their parent node—never communicating laterally with siblings.
- **Horizontal Multi-Agent Excluded**: Peer-to-peer horizontal agent meshes/debates behave as stateful complex composite nodes requiring separate dedicated design and are **not supported** in Phase 1 (recorded under [`../open/workflow_and_experiment.md`](../open/workflow_and_experiment.md)).

```mermaid
flowchart TD
  Root["Root Session\n[Preset A | provider * model * effort]"] --> Sub1["Vertical Subagent 1\n[Preset B | Attenuated Grant C_1]"]
  Root --> Sub2["Vertical Subagent 2\n[Preset C | Attenuated Grant C_2]"]
  Sub1 --> Sub1a["Leaf Subagent 1.1\n[Read-Only Probe Grant]"]
  Sub1a -->|"Bounded Receipt"| Sub1
  Sub1 -->|"Bounded Receipt + Snap ID"| Root
  Sub2 -->|"Bounded Receipt + Snap ID"| Root
```

### 2.3 `BlockingGate` States Across the Session Tree
- **`YieldedTool` (`PendingToolGate`)**: Long local compiler/verifier runs detach immediately so other ready branches in the session tree can execute (within local concurrency bounds) instead of stalling idle.
- **`BlockedHuman` (`HumanGate`)**: Surfaces to the top of Page 2 Triage (`Approve`, `Edit & Resume`, `Rewind`).
- **`HaltedConflict` / `HaltedOmission`**: Flags the colliding `path:logical_line` or tardy `ticket_id` atop the restored snapshot.
