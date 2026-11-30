# `Tape`: Pure Autoregressive Stream, `Preset` Tool Adaptation, Plain-Doc Skills, and Three-API Adapters

> **Module Boundary**
> - **Owns**: Pure linear autoregressive `Message[]` storage (`Tape`), immutable `Preset` (`system_prompt + tool_defs + edit_lowering_adapter`), **model-specific edit tool adaptation** (covering Claude, Codex, Gemini, and Chinese domestic harness-native models: DeepSeek, Qwen, Kimi, GLM, Hunyuan/HY), **minimalist plain-document Skills**, explicit `(provider * model * thinking_effort)` model specification across **three mainstream wire APIs**, `canonical_blocks` vs. `provider_opaque_blocks`, and the 6 minimal `Tape` primitives.
> - **Delegates To**: [`filesystem.md`](filesystem.md) (model-agnostic `splice` storage kernel), [`authority.md`](authority.md) (universal instruction gate, `principal_token`, and Two-Room `tainted_private` tracking—strictly decoupled from `Tape` internals), [`concurrency.md`](concurrency.md) (per-`(tape_id, seq)` single-writer lease & HLC stamping), [`backtracking.md`](backtracking.md) (lightweight prefix transcription & OTel `ES` projection), [`session.md`](session.md) (`mental_flow`, `/compact`, `Preset`/model switching, vertical subagents), [`schema_and_contracts.md`](schema_and_contracts.md) (exact SQL schema and wire mapping matrix).

---

## 1. Autoregressive Stream Separation & `Preset`

Models are stateless autoregressive next-step enumerators over a linear `Message[]` prefix. `Tape` owns **only** that append-only linear sequence—never UI session trees, subagent hierarchies, or permission rules.

### 1.1 Immutable `Preset` (System Prompt + Model-Adapted Tool Contracts)
$$\text{Preset} = \langle \text{preset\_id},\; \text{system\_prompt},\; \text{tool\_defs}[],\; \text{edit\_lowering\_adapter} \rangle$$
- Stored immutably in `meta.presets`. Never parsed from or mutated by prior `Tape` turns.
- **Explicit Decoupling from Model Selection**: `Preset` owns the prompt + tool-contract surface, while `(provider * model * thinking_effort)` is independently selectable per turn inside a `Session`.
- Every entry in `tool_defs[]` uses the canonical **MCP tool-definition JSON wire shape** (`name`, `title`, `description`, `inputSchema`, optional `outputSchema`/`annotations`).

### 1.2 Why File Editing (`sed` / `Edit` / `apply_patch`) Belongs in `Preset`, Not `Filesystem`
File editing is the highest-leverage model-specific harness surface—there is **no universal edit contract** optimal for every model family:
- **Anthropic Claude** models are heavily tuned for verbatim unique-match replacement (`str_replace` / `Edit` with `old_string -> new_string`).
- **OpenAI Codex / GPT** models are natively tuned for context-anchored multi-hunk `apply_patch` diffs.
- **Google Gemini** and **Chinese domestic models (`DeepSeek`, `Qwen`, `Kimi`, `GLM`, `Hunyuan / HY`)** are each post-trained against their own vendor harnesses and may perform dramatically better with their native edit schemas or specialized parameter shapes.

Therefore:
1. **`Filesystem` stays pure**: It exposes **zero** `sed`/patch syntax and accepts only the closed, exact byte-level kernel primitive **`splice(path, byte_off, drop_len, ins_bytes, pre_sha256, post_sha256)`**.
2. **`Preset` owns the adapter**: Each `Preset` declares the model-appropriate edit tool in `tool_defs[]` and selects a deterministic `edit_lowering_adapter` (e.g., `verbatim_replace`, `apply_patch_v1`, `line_guarded_edit`, `hashline_edit`, or a vendor-specific schema adapter for DeepSeek/Qwen/Kimi/GLM/Hunyuan).
3. **Strict Lowering Law**: Every `Preset` edit adapter must reject ambiguous or non-matching anchors immediately (`ErrEditAnchorMismatch`, **zero fuzzy guessing**) and compile accepted edits deterministically into non-overlapping kernel `splice[]` operations against `base_snap_id`.

### 1.3 Minimalist Skills (Plain Visible Documents, Zero Plugin Runtime)
ReAssay explicitly rejects complex skill registries, dynamic hook lifecycles, or runtime skill plugin loaders:
- **Skills are strictly plain Markdown documents placed in visible workspace locations**—directly following standard minimal conventions across existing coding harnesses (`AGENTS.md`, `SKILL.md`, or a visible `skills/*.md` folder inside the `Workspace`).
- Models inspect them via ordinary `ls` / `cat` instructions (or explicit `Preset` prompt references), keeping skills 100% versioned inside `Filesystem` snapshots, inspectable in Page 1 Reader, and zero-magic.

---

## 2. Explicit `(provider * model * thinking_effort)` Split & Three Mainstream APIs

ReAssay commits to first-class wire compatibility with **three mainstream API families**, which also cleanly cover Chinese domestic providers via their OpenAI-compatible or Anthropic-compatible endpoints:
1. **OpenAI API Family** (`Responses API` primary; `Chat Completions` compatible mode covering **DeepSeek**, **Qwen**, **Kimi**, **GLM**, **Hunyuan/HY**, OpenRouter, and local vLLM)
2. **Anthropic Messages API** (`/v1/messages` with explicit `cache_control` breakpoints—also usable by Anthropic-compatible domestic endpoints)
3. **Google Gemini API** (`generateContent` / `streamGenerateContent`)

### 2.1 Explicit `model_spec` Tuple
Every `Tape.send` accepts an explicit 3-tuple:
$$\text{model\_spec} = \langle \text{provider} \in \{\text{openai}, \text{anthropic}, \text{gemini}\},\; \text{model\_id},\; \text{thinking\_effort} \in \{\text{none}, \text{low}, \text{medium}, \text{high}, \text{max}\} \rangle$$
*(Provider endpoint configuration such as `base_url` and vendor quirks for DeepSeek/Qwen/Kimi/GLM/HY are bound at the provider registry level while keeping the wire protocol within the 3 standard APIs.)*

### 2.2 Cross-Provider Switching: `canonical_blocks` vs. `provider_opaque_blocks`
Every committed `Tape` record separates portable content from vendor-specific signed/encrypted reasoning state:
- **`canonical_blocks[]`** *(Portable across all 3 APIs)*:
  - `text`, `tool_call(call_id, name, arguments_json)`, `tool_result(call_id, is_error, content_text)`, `reasoning_summary_text` (display-only).
- **`provider_opaque_blocks[]`** *(Scoped to `origin_provider`)*:
  - **OpenAI / Compat**: `reasoning` item with `encrypted_content` + item `id` (or vendor `reasoning_content` when required on same-turn tool loops).
  - **Anthropic**: `thinking` / `redacted_thinking` blocks with `signature`.
  - **Gemini**: `thought` parts with `thoughtSignature`.

**Edge Adapter Projection Rule on `Tape.send(model_spec)`**:
- Always project `canonical_blocks` for `1..BoundarySeq` into the target API wire format.
- Include `provider_opaque_blocks` **if and only if** `r.origin_provider == model_spec.provider` (and compatible model family); otherwise strip opaque blocks cleanly on egress without mutating stored `Tape` rows.

---

## 3. Six Minimal `Tape` Primitives

`Tape` exposes exactly **6 closed primitives**:

| # | Primitive | Signature | Semantics |
|---|---|---|---|
| 1 | `create` | `create(preset_id, parent_tape_id?, inherited_taint) -> tape_id` | Initializes an active `Tape` at `seq = 0` bound immutably to `preset_id` (carrying monotonic `tainted_private` flag if derived from a tainted tape). |
| 2 | `append` | `append(tape_id, expected_seq, canonical_blocks, opaque_blocks?, snap_refs) -> seq` | **Forward step** (`seq -> expected_seq + 1`) under the active single-writer lease. |
| 3 | `send` | `send(tape_id, expected_seq, model_spec, idempotency_key) -> receipt` | Seals `BoundarySeq`, projects `1..BoundarySeq` through the target provider adapter, dispatches via the TLS Secret broker, and appends the assistant response turn at `expected_seq + 1`. |
| 4 | `archive` | `archive(tape_id)` | Permanently seals the `Tape` and releases its lease; subsequent `append`/`send` return `ErrArchived`. |
| 5 | `read` | `read(tape_id, after_seq, limit) -> []TapeRecord` | Pure ordered slice read without mutation (used by UI rendering, `/compact`, and backward prefix transcription). |
| 6 | `grep` | `grep(tape_id, re2_pattern, limit) -> []Match` | Linear-time RE2 search (`O(|pat| × |in|)`) over canonical text/tool payloads. |

### Committed Record Layout & Lightweight `forward / backward`
Each immutable record in `tape.events` stores:
```text
{
  tape_id, seq, writer_principal, role,
  model_spec?, origin_provider?,
  hlc_wall_ms, hlc_counter,
  input_snap_id?, output_snap_id?,
  canonical_blocks, provider_opaque_blocks,
  call_id?, idempotency_key?
}
```
Because cells are strictly append-only, `forward` is `append`/`send` (`seq + 1`), while `backward` to `@ seq_m` requires zero inverse byte patches—only `create(preset_id)` + `read(tape_id, 0, m)` prefix transcription (see [`backtracking.md`](backtracking.md)).
