# `context` (Projection & Page 2 `Session`)

- **Owns**: First-class **Context Engineering projection**—a model-facing view constructed for inference (ordered input/output projection, 6 core ops, immutable `Preset` & vendor edit adapters, plain-doc Skills, multi-provider adapter layer inspired by **Pi / OpenCode**, fully automated local-file `/compact` target) plus Page 2 `Session` (`mental_flow`) and simple wait states.
- **Core Boundary (`context` = Projection; `execution_history` = All Traceability)**: **`context` is fundamentally a projection** for feeding models and displaying sessions. **ALL traceability, historical reconstruction, rollback, fork, and replay capabilities belong strictly to [`execution_history.md`](execution_history.md) (`eh.*`)**, never owned by `context` itself.
- **Links**: [`execution_history.md`](execution_history.md) · [`filesystem.md`](filesystem.md) · [`authority.md`](authority.md) · [`concurrency.md`](concurrency.md) · [`schema_and_contracts.md`](schema_and_contracts.md) · [`agent_comm.md`](agent_comm.md).

---

## 0. Stack: context → session → agent

Owner pin (2026-12-02). Build bottom-up; do not conflate the three layers.

| Layer | Meaning |
|---|---|
| **Context** | Accumulating projection stream (`context_id` + seq). Grows via `append` / `send`. |
| **Reuse** | If you **do not want a separate store**, **sync the pointers** that point at that context—observers share one stream by aligned pointers, not by copy. Reuse ≠ clone. |
| **Session** | **The storage of context.** Creating/using a session is choosing to **persist/hold** a context as a work unit (`mental_flow`, wait states, `active_turn_id`, `sessions.active_context_id`). |
| **Agent** | A **process** (OS-process mental model): session storage plus **权限/授权**, **配置** (`model_spec`, `task_contract_json`, open knobs), and **通讯录**. See [`agent_comm.md`](agent_comm.md). Human plane (admin) sits **outside** this tree. |

**Live append**: at most one live writer (lease / binder) per `context_id`—fail closed; pointer reuse does not imply dual writers.

**Authority**: full PDP algebra is **not** locked here. Delegation is only required to be **monotonically non-increasing** (只下不上 ∈ the named monotonic / lattice-attenuation family). Concrete model pick is a survey-first task in [`authority.md`](authority.md).

---

## 1. Six Core `context` Operations

| Op | Signature | Semantics & Tradeoff |
|---|---|---|
| `create` | `(preset_id, parent_ctx?, prefix_seq?, inherited_taint) -> ctx_id` | Starts immutable-preset stream at `seq = 0`; monotonically inherits `tainted_private`. |
| `append` | `(ctx_id, expected_seq, canonical_blocks, opaque?, snap_refs) -> seq` | Appends user/tool/summary turn under fenced single-writer lease (`lease_epoch` + TTL); rejects writes while any `IN_FLIGHT` `context_send_reservations` row exists on `ctx_id`. |
| `send` | `(ctx_id, expected_seq, model_spec, dedup_key?) -> receipt` | Reserves `(ctx_id, expected_seq)` via `context_send_reservations` (`reservation_id` PK + partial unique index on `IN_FLIGHT`/`COMMITTED` so `FAILED` retries never brick the stream; startup recovery moves orphaned `IN_FLIGHT` rows to `UNKNOWN_INTERRUPTED` + `WaitingHuman`), checks `allowed_endpoints` (`enabled = 1`) + `data_tier`, projects `1..BoundarySeq`, dispatches via OS-keychain Secret broker, appends reply. *Open: **`send` needs automatic deduplication** (exact dedup key/window design deferred for careful design later).* |
| `archive` | `(ctx_id)` | Permanently seals stream (`ErrArchived`) and releases lease. |
| `read` | `(ctx_id, after_seq, limit) -> []Record` | Pure ordered read for UI, `/compact`, and prefix fork. |
| `grep` | `(ctx_id, re2_pattern, limit) -> []Match` | Linear-time RE2 search over canonical payloads. |

- **Why Separate from `execution_history`**: Context Engineering needs rich operations (slicing, compaction, projection, cross-provider switching) independent of low-level filesystem logs. No separate `model_client` top-level concept.
- **Exact Sent Identity**: Records `preset_id`, initialized `tool_defs[]`, discovered project instruction paths/scopes, `model_spec`, and pinned `(input_snap_id, output_snap_id)`.

---

## 2. `Preset` Tool Registration, Edit Adapters & Plain-Doc Skills

$$\text{Preset} = \langle \text{preset\_id},\; \text{system\_prompt},\; \text{tool\_defs}[],\; \text{edit\_lowering\_adapter} \rangle$$

| Design Choice | Rule | Tradeoff / Rationale |
|---|---|---|
| **Vendor Edit Tools Live in `Preset`** | `tool_defs[]` uses MCP-compatible JSON schemas; `edit_lowering_adapter` (`verbatim_replace`, `apply_patch_v1`, `str_replace_editor`, `kimi_stale_guarded`, etc.) rejects ambiguous/stale anchors (`ErrEditAnchorMismatch`, zero fuzzy guessing) and rewrites deterministically to `fs_sed` / `fs_tee`. | 7-vendor research ([`engineering/reference/model_visible_tools.md`](engineering/reference/model_visible_tools.md)) shows no universal edit contract; keeping adapters in `Preset` lets models use native idioms while keeping `filesystem` Bash-native. |
| **Plain-Doc Skills** | Skills & instructions are visible Markdown files (`AGENTS.md`, `CLAUDE.md`, `GEMINI.md`, `SKILL.md`, `skills/*.md`) read via normal `fs_ls`/`fs_cat` or `Preset` refs. | *Tradeoff*: Zero plugin runtime or hook lifecycle complexity (no `dsh`/Cordis/`pi` extensions). |

---

## 3. Multi-Model Wire Adaptation (Borrow from Pi / OpenCode)

- **Not Only Autoregressive Models — Reuse Proven Adapters**: Beyond standard autoregressive text LLMs, many model families and reasoning/multimodal interfaces exist. Rather than reinventing provider wire adapters from scratch, **study and directly adapt the model/provider adapter layer from Pi (`packages/ai`) and OpenCode**.
- **Per-Model `thinking_effort` Adaptation**: Reasoning/thinking controls differ sharply across models and providers (effort levels, token budgets, toggle flags, or unsupported). **`thinking_effort` must be adapted per model** (`model_spec = { provider, endpoint_id, model_id, reasoning_config }`), never forced into one rigid global enum.
- **Provider Rollout**:
  - **Phase-1 MVP**: **DeepSeek Official API** only (proves the full reversible loop cheaply first).
  - **Phase 2 Presets**: OpenAI (`Chat`/`Responses`), Anthropic (`Messages`), Google Gemini (`generateContent`), OpenRouter, OpenCode, Volcengine (Ark), Kimi, GLM, Hunyuan, and custom-port local **Ollama** (e.g., `http://127.0.0.1:11454/v1`, `data_tier = 'local_only'`).
  - **Excluded**: **Alibaba Cloud / DashScope** (self-hosting covers Alibaba models when needed; on hosted API, exhausting free quota triggers cascading model lockouts).
- **Lossless Mid-Session Switching**: Every event splits portable `canonical_blocks[]` from provider-bound `provider_opaque_blocks[]` (encrypted reasoning / `thinking` signatures / `thoughtSignature`), projecting opaque blocks **only when `opaque_origin_tag` matches `(endpoint_id, wire_protocol, model_id)`** (avoiding corruption when switching between OpenAI-compatible providers like DeepSeek, OpenAI Responses, and Ollama) without mutating stored records.

---

## 4. Page 2 `Session`, `/compact`, Delegation & Simple Wait States

| Feature | Rule | Tradeoff / Open |
|---|---|---|
| **`/compact` (Fully Automated Local-File Flow — Open Security Hardening)** | Not a single primitive: `1. append` compact prompt $\to$ `2. send` $\to$ `3. read` summary $\to$ `4.` atomically overwrite per-`(wp_id, session_id)` visible editable local memory file inside the matching privacy tier (carrying `tainted_private` provenance) $\to$ `5.` single SQLite transaction: `archive` old `context` + `create` new `context` (inheriting `tainted_private`) + `append` summary + rebind `sessions.active_context_id` $\to$ `6.` **target UX is full automation** (auto-`append` + auto-`send` continuation without manual click friction, because `/compact` is critical in daily autonomous runs). | *Open Design Challenge*: How to preserve **full end-to-end automation** while preventing persisted prompt-injection or corrupted-memory execution across compaction boundaries (under active design: structured memory framing, provenance/taint checks, or scoped guardrails rather than forcing manual clicks). |
| **`Preset` Switch** | Archives prior segment, opens next with monotonic `inherited_taint`; blocks switches enabling raw `net_domains` or `public_only` endpoints/apps when tainted. | Prevents taint laundering across preset changes. |
| **Multi-Agent Delegation (No Fixed Mode A / Mode B)** | Rigid `Mode A / Mode B` taxonomy is **removed**. An **agent** is a process (§0): spawn creates a child process tree edge (`parent_session_id`) with its own session-stored context (or pointer-reuse of parent context when not storing a fork), config, and address book. Coordination uses **clean instruction semantics** (task goal, scope, RO / live / `eh.fork` copy in `workspace_copy_mounts`—promote via `fs_rm_r`/`fs_rmdir` + `fs_mv`). **Handoff** follows [`agent_comm.md`](agent_comm.md): **each agent’s own 通讯录 before any send**; vertical recorded return via context append / CAS—no mesh, no silent IPC. Grant math stays **TBD** ([`authority.md`](authority.md) survey); only 只下不上 is required until then. | Avoids forcing every workflow into two artificial buckets; zero automatic branch code-merging still holds. |
| **Simple Session Wait States** | Four plain states describing why a session is paused or active, paired with `sessions.active_turn_id` (single active turn per session): `Ready` (idle/running), `WaitingTool` (waiting on a slow background command; startup reconciles dead OS children to `Stopped`), `WaitingHuman` (waiting on user input/approval), `Stopped` (halted on conflict/timeout; cascades down `parent_session_id` **agent process tree** and resumes via explicit human `Stopped -> Ready`). | Replaces opaque gate jargon with crash-safe, cascade-safe status tracking; rewind prompts explicitly between *conversation only* (injecting `eh.diff` summary) vs. *conversation + workspace (`eh.fork`/`eh.rollback_to`)*. |
