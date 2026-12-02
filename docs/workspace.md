# `workspace`

- **Owns**: Two-tree multi-project mount model (`mount_path` $\leftrightarrow$ `host_path`), `.gitignore` and project-instruction discovery, local developer toolchain execution boundary (`Boxfile`), quarantined web fetch (`curl`), and Surface 1 (`IDE / Read`) reader-first semantics.
- **Does Not Own**: Low-level `fs_*` operators ([`filesystem.md`](filesystem.md)), snapshot storage/diff math ([`execution_history.md`](execution_history.md)), or permission grants ([`authority.md`](authority.md)).

---

## 1. Vocabulary & Core Boundaries

| Term | Definition & Boundary |
|---|---|
| **Two-Tree Model** | Only two directory trees exist: the **OS directory tree** (`host_path`) and the **Workspace directory tree** (`mount_path`, e.g., `project_name/fs_1`). Multiple mounts may point to the same, different, or nested OS directories. |
| **`live` vs. `copy` Mount** | `live` mounts (default) materialize committed changes back to `host_path`. `copy` mounts (`eh.fork`) isolate branches in Run-Plane copy tables without touching Admin mount definitions. |
| **Exclusive Workbench Assumption** | ReAssay assumes the user operates inside ReAssay during active runs rather than editing concurrently in an external IDE. Offline host edits are reconciled once on startup/restart via a lightweight snapshot comparison. |
| **`Boxfile`** | The workspace's controlled local toolchain execution environment (compilers, test runners, linters, hardened `git`), governed strictly by Admin policy (never auto-trusting in-repo config files). |
| **`QuarantineInbox`** | Dedicated non-private workspace (`workspace_kind = 'quarantine'`) receiving size-capped, script-stripped, SSRF-guarded `curl` outputs isolated from private repositories. |

---

## 2. Core Primitives & Interfaces

- **Mount & Discovery**:
  - `workspace.list_roots(wp_id) -> []Root` — lists active Admin mounts and Run-Plane forked copy mounts.
  - **Discovery Rules**: Honors `.gitignore` for default search/snapshot scope (recording consulted `.gitignore` files in `ReadSet`; **`.gitignore` is discovery convenience, never a permission boundary**). Discovers hierarchical `AGENTS.md`, `AGENTS.override.md`, `CLAUDE.md`, and `GEMINI.md` with source scope provenance.
  - **Git Interop**: Explicit `import_from_git(repo, commit_ish) -> snap_0` and `export_to_git(snap_k, branch_name)` with zero custom repo lock-in.
- **`Boxfile` Exemption Classes**:
  1. `exec_offline`: local compilers/tests/linters (`boxfile.run_probe`); requires explicit `exempt_exec` grant (never covered by default `RO` file grants); long runs detach to `WaitingTool`.
  2. `pkg_registry`: read-only dependency proxy (`--ignore-scripts`), gated when tainted.
  3. `git`: hardened read-only local invocations (hooks/ext-protocols/fsmonitor disabled); remote `fetch`/`push`/`export` require human approval.

---

## 3. Hard Invariants

1. **Privacy-Tier Non-Overlap**: No `host_path` mounted in a non-private workspace (`is_private = 0`) may equal, contain, or be contained by any `host_path` in a private workspace (`is_private = 1`).
2. **Per-Slot Sandbox & Cache Partitioning**: Each `Boxfile` execution leases an exclusive staging slot with build caches strictly partitioned by `(taint_tier, wp_id)`. A slot is **never re-leased** until the prior OS process group is confirmed completely dead. Restored files bump `mtime` monotonically to prevent stale-binary false passes.
3. **Platform Containment Honesty**: Linux enforces network/filesystem namespace isolation plus atomic cgroup termination; Windows uses native Job Objects for zero-zombie process termination and memory caps (honestly disclosing the absence of an OS network sandbox by requiring human approval or explicit trust when tainted).
4. **Logical-Line Reader Bridge (Surface 1)**: Source and rendered views synchronize via logical line spans (`LogicalLineSpan <-> VisualDOMBlock`), never raw scroll pixels.

---

## 4. Delegated Engineering Specifications

- Admin & copy mount DDL (`meta_workspaces`, `meta_workspace_roots`, `workspace_copy_mounts`): [`engineering/schema_and_contracts.md`](engineering/schema_and_contracts.md)
- Workspace & tree RPC contracts (`workspace.list_roots`, `tree.list`): [`engineering/api_contract.md`](engineering/api_contract.md)
- Linux (`bwrap + cgroup v2` / `landlock`) & Windows Job Object supervision, SSRF dialer, and `go-git` codec pins: [`engineering/backend.md`](engineering/backend.md)
- Surface 1 (`IDE / Read`) component hierarchy & logical-line anchoring: [`engineering/frontend.md`](engineering/frontend.md) · [`engineering/ui_design.md`](engineering/ui_design.md)
