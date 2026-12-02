# `context` (and Page 2 `Session`): Model History, `Preset` Tool Adaptation, Providers, and Vertical Subagents

> **Module Boundary**
> - **Owns**:
>   1. **Ordered Model Input & Response History (`context`)**: Instructions, user/assistant messages, selected project context, tool definitions, tool calls/results, six minimal operations (`create`, `send`, `append`, `archive`, `read`, `grep`), immutable `Preset` (`system_prompt + tool_defs[] + edit_lowering_adapter`), **model-specific edit tool adaptation**, **minimalist plain-document Skills**, explicit `(provider * endpoint_id * model_id * thinking_effort)` across **three wire APIs**, and `canonical_blocks` vs. `provider_opaque_blocks`.
>   2. **Page 2 Frontend `Session` (`mental_flow`) Surface**: Multi-segment human cognitive thread spanning `/compact` boundaries or `Preset` switches, Linear-style `BlockingGate` triage + vertical subagent tree $\to$ Claude Code-style Nord Dark chat stream, and **strictly vertical zero-merge subagent modes** (Mode A `Isolated Partition` & Mode B `Central-Acceptance Competition`).
> - **Why `context` Is a First-Class Concept (Context Engineering)**: `context` is deliberately separated from [`execution_history.md`](execution_history.md) (the renamed, generalized `Tape` substrate extending beyond model context) because **Context Engineering** is central to agent performance and will undergo rich, sophisticated operations—prefix branching, compaction boundaries, scoped instruction/tool curation, selective slicing/projection, and cross-provider adaptation—that do not belong in low-level workspace effect logs. There is no separate `model_client` top-level concept; model invocation belongs here and inside [`experiment.md`](experiment.md). **Pi** (`pi` SDK / RPC / AI docs) is a reference for selected interaction semantics—not an adopted runtime framework (see [`reference/README.md`](reference/README.md)).
> - **Delegates To**: [`filesystem.md`](filesystem.md) (`file.line_replace` / `file.splice + fs.bind`), [`workspace.md`](workspace.md) (project instruction discovery `AGENTS.md`/`CLAUDE.md`/`GEMINI.md`, `Boxfile`, Nord UI), [`execution_history.md`](execution_history.md) (compiled instruction history, `eh.fork`, `eh.adopt_winner`, snapshot reconstruction), [`authority.md`](authority.md) (universal gate, `principal_token`, vertical subagent grant lattice, Two-Room `tainted_private`, `allowed_endpoints` & `allowed_apps`), [`concurrency.md`](concurrency.md) (per-`(context_id, seq)` single-writer lease, pre-egress `context_send_reservations`, `YieldedTool`), [`trace.md`](trace.md) (OTel `ES` linkage), [`schema_and_contracts.md`](schema_and_contracts.md) (SQLite DDL & 3-API wire matrix).

---

## 1. Six Minimal `context` Operations & Record Identity

Models act as stateless autoregressive next-step enumerators over an ordered `context` prefix. `context` exposes **6 closed operations**:

| # | Operation | Signature | Semantics |
|---|---|---|---|
| 1 | `create` | `create(preset_id, parent_context_id?, prefix_seq?, inherited_taint) -> context_id` | Initializes an active `context` at `seq = 0` bound immutably to `preset_id` (optionally forked from a prior prefix, monotonically inheriting `tainted_private`). |
| 2 | `append` | `append(context_id, expected_seq, canonical_blocks, opaque_blocks?, snap_refs) -> seq` | Appends a user message, tool result, or explicit compaction summary (`seq -> expected_seq + 1`) under the active single-writer lease. |
| 3 | `send` | `send(context_id, expected_seq, model_spec, idempotency_key) -> receipt` | Atomically reserves `(context_id, expected_seq, idempotency_key)` in `context_send_reservations` (preventing concurrent double-billing), verifies `model_spec.endpoint_id` against `allowed_endpoints` + `data_tier` taint policy ([`authority.md`](authority.md) §4), projects `1..BoundarySeq` through the target provider wire adapter, dispatches via the OS-keychain Secret broker, and appends the assistant response turn at `expected_seq + 1`. |
| 4 | `archive` | `archive(context_id)` | Permanently closes the `context` to further writes and releases its lease; subsequent writes return `ErrArchived`. |
| 5 | `read` | `read(context_id, after_seq, limit) -> []ContextRecord` | Pure ordered slice read without mutation (used by UI rendering, `/compact`, and prefix fork/rewind). |
| 6 | `grep` | `grep(context_id, re2_pattern, limit) -> []Match` | Linear-time RE2 search ($O(\|\text{pat}\| \times \|\text{in}\|)$) over canonical text/tool payloads. |

- **Exact Sent Identity**: Store enough identity to establish exactly what was sent—including active `preset_id`, initialized `tool_defs[]`, discovered project instruction file paths/scopes, `model_spec`, and pinned `(input_snap_id, output_snap_id)`.
- **Provider Continuation Is an Adapter Detail**: Provider-specific continuation IDs or encrypted reasoning tokens live inside `provider_opaque_blocks[]`, not as a new top-level concept.
- **Compaction Never Rewrites History**: `/compact` appends a visible boundary and summary (starting a new `context` segment while archiving the old segment); earlier messages are never mutated in place.

---

## 2. Immutable `Preset`, Model-Adapted Edit Tools & Plain-Document Skills

### 2.1 Immutable `Preset`
$$\text{Preset} = \langle \text{preset\_id},\; \text{system\_prompt},\; \text{tool\_defs}[],\; \text{edit\_lowering\_adapter} \rangle$$
- Stored immutably in `meta_presets`; never parsed from or mutated by prior turns.
- **Decoupled from Model Selection**: `Preset` owns prompt + tool contracts, while `(provider * endpoint_id * model_id * thinking_effort)` is independently selectable per turn inside a `Session`.
- Every entry in `tool_defs[]` uses the canonical **MCP-compatible JSON tool-definition shape** (`name`, `title`, `description`, `inputSchema`, optional `outputSchema`/`annotations`).

### 2.2 Why File Editing Belongs in `Preset`, Not `filesystem`
Empirical comparison of seven vendor harnesses ([`reference/model_visible_tools.md`](reference/model_visible_tools.md), [`reference/agent_tool_inventory.md`](reference/agent_tool_inventory.md)) confirms there is **no universal edit contract** across model families:
- **Anthropic Claude**: exact unique `old_string -> new_string` literal replacement (`Edit` / `str_replace`) with read-before-edit checks.
- **OpenAI Responses / Codex**: structured diff-based `apply_patch` protocol applied client-side.
- **DeepSeek DSH**: profile-selected `str_replace_editor` (`view`/`create`/`str_replace`/`insert`) or `edit`/`apply_patch`.
- **Google Gemini, Kimi, Qwen, GLM, Hunyuan**: vendor-specific literal replacement contracts with differing stale-read checks (e.g., Kimi rejects stale reads), uniqueness defaults, and parameter shapes.

Therefore:
1. **`File` stays pure**: Bottom `File` exposes zero `sed`/patch syntax and accepts only exact **`file.splice`** (with canonical logical-line wrapper `file.line_replace`, bound via `fs.bind`).
2. **`Preset` owns the adapter**: Each `Preset` exposes the model-appropriate edit schema in `tool_defs[]` and selects a deterministic `edit_lowering_adapter` (`verbatim_replace`, `apply_patch_v1`, `str_replace_editor`, `kimi_stale_guarded`, `line_guarded_edit`, etc.).
3. **Strict Lowering Law**: Every adapter rejects ambiguous, stale, or non-matching anchors immediately (`ErrEditAnchorMismatch`, **zero fuzzy guessing**) and compiles accepted edits deterministically into non-overlapping `file.line_replace`/`file.splice + fs.bind` operations against `base_snap_id`.

### 2.3 Minimalist Skills (Plain Visible Documents, Zero Plugin Runtime)
ReAssay rejects dynamic skill registries, hook lifecycles, and runtime plugin loaders:
- **Skills and project instructions are plain Markdown documents** in visible workspace locations (`AGENTS.md`, `AGENTS.override.md`, `CLAUDE.md`, `GEMINI.md`, `SKILL.md`, or `skills/*.md`), discovered with scope metadata by [`workspace`](workspace.md) and read via ordinary `ls`/`cat` or `Preset` references.

---

## 3. Explicit `(provider * endpoint_id * model_id * thinking_effort)` & Three Wire APIs

### 3.1 Three Wire Protocols + Custom `host:port`
1. **OpenAI API Family** (`Chat Completions` & `Responses API`, supporting arbitrary custom `base_url` + port such as local **Ollama** `http://127.0.0.1:11454/v1`)
2. **Anthropic Messages API** (`/v1/messages` with explicit `cache_control` breakpoints)
3. **Google Gemini API** (`generateContent` / `streamGenerateContent`)

### 3.2 Phased Provider Support & Endpoint Data Tiers
- **Phase-1 MVP Baseline**: **DeepSeek Official API** only (minimal single-vendor baseline to prove the complete reversible kernel before expanding presets; explicitly configured in `meta_endpoints` with user-chosen `data_tier`, e.g., `private_approved`).
- **Extended Provider Presets** *(Phase 2, configuration-driven over the 3 wire adapters + custom `base_url:port`)*:
  - **Routers & Coding Gateways**: **OpenRouter**, **OpenCode** API;
  - **Official & Domestic Clouds**: OpenAI, Anthropic, Google Gemini, **Volcengine (Ark)**, Kimi, GLM, Hunyuan;
  - **Local Custom-Port Servers**: **Ollama** (`data_tier = 'local_only'`) and any local OpenAI-compatible server on user-configured ports (e.g., `11454`).
- **Explicitly Excluded**: **Alibaba Cloud / DashScope** is excluded from default presets due to unreliable free-tier server handling.

### 3.3 `model_spec` Tuple & Lossless Cross-Provider Switching
$$\text{model\_spec} = \langle \text{provider} \in \{\text{openai}, \text{anthropic}, \text{gemini}\},\; \text{endpoint\_id},\; \text{model\_id},\; \text{thinking\_effort} \in \{\text{none}, \text{low}, \text{medium}, \text{high}, \text{max}\} \rangle$$

Every committed `context_events` record separates portable content from vendor-specific signed/encrypted reasoning state:
- **`canonical_blocks[]`** *(Portable across all 3 APIs)*: `text`, `tool_call(call_id, name, arguments_json)`, `tool_result(call_id, is_error, content_text)`, `reasoning_summary_text` (display-only).
- **`provider_opaque_blocks[]`** *(Scoped to `origin_provider`)*: OpenAI `reasoning` (`encrypted_content` + `id` / vendor `reasoning_content`), Anthropic `thinking`/`redacted_thinking` (`signature`), Gemini `thought` (`thoughtSignature`).
- **Egress Projection Rule**: Always project `canonical_blocks` for `1..BoundarySeq`; include `provider_opaque_blocks` **iff** `r.origin_provider == model_spec.provider` (and compatible model family); strip otherwise on egress without mutating stored records.

---

## 4. Page 2 (`Session` / `mental_flow`): Chat Controls, Zero-Merge Vertical Subagents & `BlockingGate`

Backend `context` segments are flat, immutable, single-writer streams. Frontend **`Session` (`mental_flow`)** owns human cognitive flow—spanning multiple sequential `context` segments (across `/compact` boundaries or `Preset` switches) while tracking active `branch_id`, `head_snap_id`, `gate_state`, `tainted_private`, `preset_id`, and `model_spec`.

### 4.1 Mandatory Per-Session Chat Controls
1. **`/compact` (KV Prefix-Cache Preserving)**:
   - `append(ctx_old, "instruct compact")` $\to$ `send(ctx_old, model_spec)` $\to$ `archive(ctx_old)` $\to$ `create(preset_id, parent_context_id=ctx_old, inherited_taint=ctx_old.tainted_private) -> ctx_new` $\to$ `append(ctx_new, summary_blocks)`.
2. **`Preset` Switch — With Two-Room & External-App Taint Guard**:
   - Seals prior segment (`archive`), creates `ctx_next` with `new_preset_id` and monotonic `inherited_taint`.
   - **Hard Guard**: If `ctx_old.tainted_private == TRUE`, `authority` rejects any switch that enables raw `net_domains != ∅`, a `public_only` model endpoint, or a `public_only` external app connector (`ErrTaintedNetworkSwitch` / `ErrTaintedEgress`).
3. **`(provider * endpoint_id * model_id * thinking_effort)` Selector**: Independently selectable per turn in the chat control bar (filtered to endpoints authorized for the session's taint state).

### 4.2 Strictly Vertical Subagents (Zero-Merge, Two Modes Only)
Horizontal peer-to-peer multi-agent meshes and multi-branch code merging are **explicitly excluded**. Subagent reliability comes from **extreme clarity of task specification + verifiable acceptance criteria**:

Every subagent spawn requires:
1. **Explicit Task & Acceptance Contract** (`task_contract_json`: task spec + verifiable acceptance criteria);
2. **Parent-Minted Attenuated Grant**: $\mathcal{C}_{\text{child}} = \mathcal{C}_{\text{parent}} \sqcap \mathcal{C}_{\text{req}}$ (`max_depth - 1`) via [`authority.md`](authority.md) (or a clean untainted Room-1 subagent with `wp_scopes[private] = NONE` for `public_only` browser/web search);
3. **Exactly One of Two Zero-Merge Vertical Modes**:
   - **Mode A — Completely Isolated Parallel Execution (`Isolated Partition`)**: Children share the parent `branch_id` with zero forking and zero merging—either all strictly **read-only (`RO`)** on `base_snap_id`, OR writing to **statically disjoint `path_prefixes`** enforced at the `authority` PDP (`Child 1: ["repo/docs/"]`, `Child 2: ["repo/tests/"]`), committing directly under typed `(ReadSet ∪ WriteSet) ∩ WritesSince = ∅`.
   - **Mode B — Central-Acceptance Competition (`Competitive Selection`)**: Parent forks $N$ isolated `eh.fork(base_snap_id)` branches for the same task + acceptance criteria. Children cannot observe each other; parent centrally evaluates `(candidate_snap_id, acceptance_receipt)` and atomically adopts **ONE winner** via `eh.adopt_winner` (fail-closed `ErrParentBranchMoved` $\to$ `BlockedHuman` if parent moved). Losing branches remain append-only in `execution_history`. **Zero merging.**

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

### 4.3 Page 2 Layout, `BlockingGate` Triage & Decoupled Rewind
- **Outer Triage & Vertical Subagent Tree (Linear Reference)**: Keyboard-driven queue (`@tanstack/react-virtual`) prioritized as `BlockedHuman` $\to$ `Halted` $\to$ `YieldedTool` $\to$ `Running / Ready`.
- **Inner Chat Stream (Claude Code Skeleton in Nord Dark)**: Single-stream transcript with collapsible tool cards, inline compact diffs, principal badges, `stale_verification` notices, and competition winner cards.
- **Four `BlockingGate` States**: `Ready`, `YieldedTool` (async detached `Boxfile` run freeing local worker slots), `BlockedHuman` (approval / winner selection / `ErrParentBranchMoved` / irreversible wait expiry / rewind), `Halted` (scoped branch halt on conflict or `Watchdog` timeout over clean pre-step snapshot).
- **Decoupled Session Time-Travel**: Rewinding from `@ seq_m` creates a forked `context` from prefix `1..m` and prompts an explicit choice:
  1. *Rewind conversation flow only* (preserve current `Workspace` files);
  2. *Rewind conversation & `eh.fork(snap_k)`* (align `Workspace` via [`execution_history`](execution_history.md)).

### Compensation Boundary & Open `context` Questions
All `context` mutations (`append`, `/compact`, `Preset` switch, prefix fork, Context Engineering slicing/projection) are compensated uniformly via an append-only prefix pointer (`comp.select_context_prefix(prev_context_id, prev_seq)` in `domain_compensations`) without mutating historical messages; rare heavy transforms (e.g., compaction summaries or custom projections) store their full output artifact directly ([`execution_history.md`](execution_history.md) §2). Full retention policy, fork/rename UX lifecycle, retry semantics on unknown provider outcomes, and compaction summary fidelity metrics remain open for empirical refinement.
