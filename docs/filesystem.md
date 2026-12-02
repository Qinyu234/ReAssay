# `filesystem`

- **Owns**: Exposed host OS filesystem surface, registered `fs_*` operator semantics replacing all shell binaries, declarative zero-scripting command grammar (no pipelines), and canonical path safety boundaries.
- **Does Not Own**: Multi-project mount topology or toolchains ([`workspace.md`](workspace.md)), snapshot storage or rollback ([`execution_history.md`](execution_history.md)), model-facing edit tool schemas ([`context.md`](context.md)), or permission grants ([`authority.md`](authority.md)).

---

## 1. Vocabulary & Core Boundaries

| Term | Definition & Boundary |
|---|---|
| **`Filesystem`** | The real host OS directory tree. Snapshots and CAS blobs belong strictly to `execution_history`, never forming a competing "`File`" abstraction. |
| **`fs_*` Operators** | ReAssay's registered in-process implementations of familiar file operations (`fs_cat`, `fs_sed_r`, `fs_ls`, `fs_grep`, `fs_sed`, `fs_tee`, `fs_mv`, `fs_rm`, ...). ReAssay **never shells out** to raw OS or GNU binaries. |
| **Habit-Compatible Surface vs. Lowering** | User/agent surfaces (`Preset` tools and UI chrome) expose habitual verbs (**`Read` / `Edit` / `StringReplace`**) which deterministically lower to `fs_sed_r` / `fs_sed` / `fs_tee`. Raw `sed` is never habit-trained as an external edit verb. |
| **Zero-Scripting Grammar** | A closed declarative command subset (`SimpleCmd (';' SimpleCmd)*`). **Pipelines (`\|`), redirections (`<`, `>`, `>>`), variables, subshells, and control flow are rejected at parse time.** |

---

## 2. Operator Classes & Semantics

### Class 0 — Pure Reads (Enabled by Default; `WriteSet = ∅`)
- **Tier-1 Atomic Reads**:
  - `fs_stat(path)` — metadata/existence check (`ContentRead`).
  - `fs_cat(path)` — bounded full-file content read (`ContentRead`).
  - `fs_sed_r(path, start_line, end_line)` — logical-line window read (`ContentRead`).
  - `fs_ls(dir_path)` — direct directory listing (`DirListing`: conflicts only on child create/delete/rename).
  - `fs_grep(pattern, path_prefix?)` — atomic search honoring `.gitignore` (`ContentRead` / `GlobMatch`).
- **Tier-2 Composable Read Utilities** (lowered onto Tier 1): `fs_head`, `fs_tail`, `fs_file`, `fs_pwd`, `fs_cd`, `fs_find` (bounded glob), `fs_diff`, `fs_cmp`, `fs_comm`, `fs_wc`, `fs_sort`, `fs_uniq`, `fs_cut`, `fs_tr`, `fs_sha256sum`, `fs_basename`, `fs_dirname`.

### Class 1 — Compensable Writes (Disabled by Default; Opt-In Only)
- **Tier-1 Atomic Writes** ($O(1)$ CAS rollback in `execution_history`):
  - `fs_sed(path, line_range, substitution)` — bounded line-range replacement (target of `Edit` / `StringReplace`; Turing-complete `sed` scripts and backreferences rejected).
  - `fs_tee(path, mode, content)` — create, overwrite, append, or truncate file.
  - `fs_rm(path)` — remove file (preserving pre-op snapshot ref).
  - `fs_mv(src, dst)` — deterministic move/rename normalized into atomic primitives.
  - `fs_mkdir(path)` / `fs_rmdir(path)` — empty directory create/remove.
  - `fs_chmod(path, exec_bit)` — executable bit toggle.
- **Tier-2 Batch Writes** (committed as one atomic post-exec batch): `fs_cp`, `fs_rm_r`, `fs_touch`, `fs_truncate`.

*(Classes 2–4: `Boxfile` toolchains $\to$ [`workspace.md`](workspace.md); Irreversible external ops $\to$ [`authority.md`](authority.md); Control plane $\to$ [`context.md`](context.md) / [`workflow.md`](workflow.md).)*

---

## 3. Hard Invariants

1. **Read-Only Default**: Every session and workspace starts pure read-only (`WriteSet = ∅`); mutating operators fail closed unless explicitly granted.
2. **CAS-First Live Sync**: On `live` mounts, mutations compute candidate bytes into CAS storage and commit in `execution_history` **before** atomically materializing to the host OS tree. Failed or conflicted commands leave zero trace on the host disk.
3. **Per-Operator Local Gate & Race-Free Path Confinement**: Every operator validates a closed flag allowlist (requiring `--` termination), resolves targets to canonical OS paths, and confines all host I/O to race-free root handles—unconditionally rejecting `..`, symlinks/junctions, NTFS 8.3 aliases, alternate data streams (`:`), trailing dots/spaces, reserved names, and case-colliding siblings.
4. **Single Case-Folded Identity**: Case-insensitive hosts (Windows/macOS) use exactly one canonical case-folded path form across path safety checks, `.gitignore` matching, and snapshot tree keys.

---

## 4. Delegated Engineering Specifications

- Physical AST/invocation tables (`ast_programs`, `source_invocations`) & JCS hashing: [`engineering/schema_and_contracts.md`](engineering/schema_and_contracts.md)
- UI-facing read RPC signatures (`fs_cat`, `fs_sed_r`, `fs.grep`, `tree.list`): [`engineering/api_contract.md`](engineering/api_contract.md)
- Parser dependency pin (`mvdan/sh`), `os.Root` `securepath` package rules, and diff hunk IR: [`engineering/backend.md`](engineering/backend.md)
