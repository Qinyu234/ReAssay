# Backend Module: `Tape` Autoregressive Stream and `Preset`

> **Module Boundary**
> - **Owns**: Stateless autoregressive `Message[]` substrate (`Tape`), static `Preset` (`system + tool_defs`), canonical MCP-shaped JSON tool definitions, per-provider wire adapters, and the 6 minimal `Tape` primitives.
> - **Delegates To**: [`../systems/authority.md`](../systems/authority.md) (universal instruction permission gate & principal token verification—kept strictly separate from `Tape`), [`../systems/concurrency.md`](../systems/concurrency.md) (per-sequence single-writer lease & commit-wait), [`../systems/backtracking.md`](../systems/backtracking.md) (lightweight `forward/backward` stream slicing), [`../frontend/interaction_and_session.md`](../frontend/interaction_and_session.md) (`Session` `mental_flow`, `compact`, `Preset` / `provider * model * thinking_effort` switching, and vertical subagent tree).

---

## 1. Autoregressive Prefix Substrate and `Preset`

Models are memoryless autoregressive next-step enumerators over a linear `Message[]` prefix. `Tape` models **only** that linear message sequence, decoupled from UI session trees, subagent hierarchy, and permission logic:

### 1.1 `Preset` (Immutable `system + tool_defs` Record)
$$\text{Preset} = \langle \text{preset\_id},\; \text{system\_prompt},\; \text{tool\_defs}[] \rangle$$
- Stored immutably in `meta.presets`. Never parsed or inherited from a previous `Tape`.
- Note that model selection `(provider, model, thinking_effort)` is decoupled from `Preset` so a user can switch either `Preset` or `(provider * model * thinking_effort)` independently inside a `Session`.

### 1.2 Canonical Tool Definitions & Provider Edge Adapters
- Every entry in `tool_defs` uses the canonical **MCP tool-definition JSON shape** (`name`, `title`, `description`, `inputSchema`, optional `outputSchema`/`annotations`), using Bash-aligned instruction names (`cat`, `ls`, `grep`, `diff`, `sed`, `rm`, `mv`, `mkdir`, `rmdir`, `bash`, plus `Boxfile` exempted commands).
- Mechanical edge adapters per provider translate between canonical `Tape` records and vendor-specific tool-call / `thinking_effort` wire formats, so switching `(provider * model * thinking_effort)` mid-session never rewrites prior `Tape` messages.

---

## 2. Six Minimal `Tape` Primitives

`Tape` is a flat instruction stream exposing **6 closed primitives**:

| # | Primitive | Signature | Stream Semantics |
|---|---|---|---|
| 1 | `create` | `create(preset_id) -> tape_id` | Initializes a new active `Tape` `@ seq = 0` with `Preset`'s `system_prompt` and `tool_defs`. |
| 2 | `append` | `append(tape_id, expected_seq, msg) -> seq` | **Forward step** (`seq -> expected_seq + 1`) under the active single-writer lease. |
| 3 | `send` | `send(tape_id, expected_seq, model_spec, idempotency_key) -> receipt` | Seals `BoundarySeq`, clears `T_commit_wait`, dispatches `<= BoundarySeq` using `model_spec = (provider, model, thinking_effort)`, and appends the response turn. |
| 4 | `archive` | `archive(tape_id)` | Permanently seals the `Tape`; subsequent `append`/`send` return `ErrArchived`. |
| 5 | `read` | `read(tape_id, after_seq, limit) -> []TapeRecord` | Ordered slice read without mutation (used directly by backward prefix transcription). |
| 6 | `grep` | `grep(tape_id, re2_pattern, limit) -> []Match` | Linear-time RE2 search (`O(|pat| × |in|)`). |

### Record Layout & Lightweight `forward / backward` Property
Every committed record stores:
`{ tape_id, seq, writer_principal, model_spec?, hlc_stamp, input_snap_id, output_snap_id, call_id }`
Because `Tape` cells are immutable once appended, `forward` is `append`/`send` (`seq + 1`), while `backward` requires zero inverse patches—simply `create(preset_id)` + `read(tape_id, 0, m)` prefix transcription (see [`../systems/backtracking.md`](../systems/backtracking.md)).
