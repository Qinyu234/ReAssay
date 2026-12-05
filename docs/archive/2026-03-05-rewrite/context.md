# `context`

- **Owns**: Model-facing **Context Engineering projection** (`create`, `append`, `send`, `archive`, `read`, `grep`), the **`context → session → agent` stack**, `Preset` tool/edit lowering, plain-doc Skills, multi-provider wire adaptation (`thinking_effort` + opaque block provenance), **`/compact` coupled with `Session` management (Session Epoch Rotation)**, vertical subagent delegation, and session wait states.
- **Does Not Own**: Traceability, historical reconstruction, rollback, fork, or diff—**all traceability belongs strictly to [`execution_history.md`](execution_history.md) (`eh.*`)**.

---

## 1. Vocabulary & The `context → session → agent` Stack

| Term | Definition & Boundary |
|---|---|
| **`Context` (Projection)** | An immutable-preset, append-only sequence of model-facing events (`context_id` + `seq`). Sealed permanently via `archive`. |
| **Reuse (Pointer Sync)** | Sharing a `context_id` across observers by aligning pointers rather than cloning storage. At most **one live writer lease** may append to a `context_id` at any instant (fail closed). |
| **`Session` (Storage & Lifecycle)** | The durable container holding the active context pointer (`active_context_id`), chaining context epochs across `/compact` rollovers (`parent_context_id`, `parent_prefix_seq`), and governing wait states (`Ready`, `WaitingTool`, `WaitingHuman`, `Stopped`) and `active_turn_id`. |
| **`Agent` (Process)** | An OS-process analogue: a `Session` equipped with an immutable authority grant (`grant_id`) and runtime config (`model_spec`, `task_contract`). Child spawns form a vertical process tree (`parent_session_id`) with monotonically non-increasing authority (non-increasing; never widens) and zero inter-agent IPC mesh. |
| **`Preset`** | Immutable bundle $\langle \text{preset\_id}, \text{system\_prompt}, \text{tool\_defs}[], \text{edit\_lowering\_adapter} \rangle$ lowering model-visible `Read` / `Edit` / `StringReplace` idioms to canonical `fs_*` operators. |

---

## 2. Core Primitives & Interfaces

- **Six `context` Operations**:
  - `context.create(preset_id, parent_ctx?, prefix_seq?, inherited_taint) -> context_id`
  - `context.append(context_id, expected_seq, role, blocks, snap_refs) -> seq`
  - `context.send(context_id, expected_seq, model_spec, idempotency_key) -> reservation_receipt`
  - `context.archive(context_id)`
  - `context.read(context_id, from_seq?, to_seq?, cursor?, limit?) -> Page<ContextEvent>`
  - `context.grep(context_id, re2_pattern) -> []Match`
- **Session Lifecycle & `/compact` (Session Epoch Rotation)**:
  - `session.get(session_id)` / `session.list(wp_id?, wait_state?)`
  - **`/compact` Semantic Protocol**: Coupled directly to `Session` management (never a shell pipe or a file written into the user's git workspace). Permitted **only** at a clean turn boundary (`wait_state == 'Ready'`, zero active tool spans or send reservations). Summarizes `ctx_k`, then atomically: (1) archives `ctx_k`, (2) creates `ctx_{k+1}` linked to `(ctx_k, last_seq)` with monotonic `tainted_private`, (3) inserts `seq = 1` (`role = 'system_summary'`) combining a **Kernel-Asserted Substrate Header** (`wp_id`, `branch_id`, `head_snap_id`, authoritative `eh.diff`, taint bit, active task contract) with a **Fenced Model Summary Body** (`<prior_context_summary>`), and (4) rebinds `sessions.active_context_id = ctx_{k+1}`.

---

## 3. Hard Invariants

1. **Anti-Double-Billing Simultaneity**: Every `context.send` claims `(context_id, expected_seq)` in `context_send_reservations` before network egress. At most one active claim (`IN_FLIGHT`, `COMMITTED`, or `UNKNOWN_INTERRUPTED`) may exist per `(context_id, expected_seq)` at once. Interrupted sends move to `UNKNOWN_INTERRUPTED` + `WaitingHuman` (never auto-retried); identical `idempotency_key` retries replay the stored outcome if the request fingerprint matches.
2. **Opaque Block Provenance Gate**: Provider-specific opaque blocks (encrypted reasoning / signatures) are stored separately from portable canonical blocks and replayed **only** when `opaque_origin_tag` matches `(endpoint_id, wire_protocol, model_id)`.
3. **Zero Fuzzy Edit Guessing**: `Preset` edit adapters reject stale or ambiguous anchors (`ErrEditAnchorMismatch`) deterministically.
4. **Cascading Process Halt**: Transitioning a parent session to `Stopped` cascades immediately down its `parent_session_id` subtree; resuming (`Stopped -> Ready`) requires an explicit human action.

---

## 4. Delegated Engineering Specifications

- Physical DDL (`context_streams`, `context_events`, `context_send_reservations`, `sessions`, `meta_presets`) & Provider Wire Matrix: [`engineering/schema_and_contracts.md`](engineering/schema_and_contracts.md)
- Session & context RPC contracts: [`engineering/api_contract.md`](engineering/api_contract.md)
- Pi / OpenCode adapter fixture pins & per-model `thinking_effort` lowering: [`engineering/backend.md`](engineering/backend.md)
- Surface 2 (`Agent / Session`) transcript UI, streaming `Hold/Compare/Flag` protocol, and `CompactionDivider`: [`engineering/frontend.md`](engineering/frontend.md) · [`engineering/ui_design.md`](engineering/ui_design.md)
