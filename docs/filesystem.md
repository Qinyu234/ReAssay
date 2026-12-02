# `filesystem`

- **Owns**: Exposed host filesystem surface (Windows/Linux), usable common Linux Bash commands (`fs_*`), declarative zero-scripting syntax subset, per-operator rewriting + local authority/feasibility.
- **Links**: [`workspace.md`](workspace.md) (mount view) · [`execution_history.md`](execution_history.md) (snapshot blobs & rollback) · [`authority.md`](authority.md) · [`concurrency.md`](concurrency.md) · [`schema_and_contracts.md`](schema_and_contracts.md).

---

## 1. Core Boundaries & Design Choices

| Design Choice | Rule | Tradeoff / Open |
|---|---|---|
| **`Filesystem` vs. `Workspace` vs. Blobs** | `Filesystem` is the real host OS filesystem. `Workspace` is a lightweight mount view (`project_name/fs_1`, `project_2/fs_1`). Internal `file_blobs` / `file_trees` are snapshot storage inside `execution_history`, never a competing "`File`" concept. | Keeps OS reality unambiguous; Anti-CAS-Oracle rule forbids external callers from passing raw `blob_sha256`. |
| **Live Sync by Default (CAS/SQLite-First Commit Order)** | Enabled writes sync directly to the mounted host `Filesystem` (`mount_mode = 'live'`), using **CAS/SQLite-first, atomic host-materialize-second** ordering (write & `fsync` CAS blob $\to$ SQLite Phase-2 commit $\to$ atomic temp+rename to host + advance `last_synced_snap_id`). Isolated copies happen **only** when explicitly forked (`eh.fork` $\to$ `workspace_copy_mounts`). | Prevents partial crashes or aborted Phase-2 OCC conflicts from corrupting the live host disk; tentative until real UX confirms no unwanted hazards. |
| **Read-Only First** | All sessions and commands start pure read-only (`WriteSet = ∅`); all mutations (`fs_sed`, `fs_tee`, `fs_rm`, `fs_mv`, `fs_mkdir`, `fs_rmdir`, `fs_chmod`, `>`/`>>`) are **disabled by default** until opted in. | Maximizes safety and lock-free reads; requires explicit opt-in before editing. |
| **Replace All Bash Commands (`fs_<cmd>`)** | **Every Bash command in ReAssay's registered surface is replaced by ReAssay's own native `fs_*` implementation** (`fs_cat`, `fs_ls`, `fs_grep`, `fs_sed_r`, `fs_sed`, `fs_mv`, `fs_rm`, ...), reusing familiar Bash names (never inventing `file.splice`/`fs.bind`) while **never shelling out to raw OS/GNU binaries**. | Minimizes model/human translation friction while eliminating external GNU binary flag-injection surfaces (`sort -o`/`--compress-program`, raw GNU `sed` `w`/`r`/`e`, `rg --pre`/`-f`, `find -execdir`/`-delete`/`-fprint`) and Windows/Linux binary drift by design. |
| **Per-Operator Local Rewrite, Closed Flag Allowlist & Host Safety** | Each registered `fs_*` operator owns its internal **pattern-matching + template rewrite**, runs **authority + feasibility checks** on canonical OS paths (case-collision checked on Windows/macOS NTFS/APFS), enforces a **closed flag allowlist + `--` terminator**, and confines all OS-tree I/O to a **single `securepath` package** built on stdlib **`os.Root` (Go 1.24+)** — one `*os.Root` per mount opened at registration, component-at-a-time race-free walk, **handles out, never path strings**. `cyphar/filepath-securejoin` is **rejected** (its safe API is Linux-only; its portable API is self-declared unsafe). Our own layer above `os.Root` rejects: NTFS **8.3 aliases**, **ADS** (`:` in any component, unconditionally), **trailing dots/spaces**, **reserved names**, and **case-colliding siblings** (all verified as live hazards on NTFS). | Eliminates monolithic plugin bloat (`dsh`/`pi`) and Windows junction TOCTOU while keeping every command's flag surface explicitly controlled. |

> **Case-folding invariant (single folded form)**: on case-insensitive filesystems (Windows/macOS), exactly **one** case-folded path representation is shared by (a) snapshot/`file_trees` path keys, (b) `.gitignore` matching (`go-git` v6 `gitignore` matcher is case-sensitive; `core.ignorecase=true` behavior is layered by folding pattern and candidate components identically), and (c) `securepath` collision checks. Divergent folded forms would let ignore-matching and snapshot identity disagree.

---

## 2. Tool / Operator Registration (`fs_*`)

### Tier 1 — Atomic Bash-Native Operators
- **Atomic Reads (Enabled by Default)**:
  - `fs_stat` (`stat`) — path/metadata existence check (`ContentRead`).
  - `fs_cat` (`cat`) — file content read (`ContentRead`).
  - `fs_sed_r` (`sed -n`) — read-only logical-line range selection (`ContentRead`; preserves per-line `\r\n`/`\n`/EOF).
  - `fs_ls` (`ls`) — directory listing (`DirListing`: conflicts only on direct child create/delete/rename).
  - **`fs_grep`** (`grep`/`rg`) — atomic read search honoring `.gitignore` (`ContentRead`/`GlobMatch`).
- **Atomic Writes (Disabled by Default; $O(1)$ CAS Snapshot Rollback via `comp.rebind_path` / `comp.set_dir`)**:
  - `fs_sed` (`sed` bounded line edit) — canonical line-level edit (subsumes infrequent human char edits & `Preset` edit lowering). *Tradeoff: whole-line granularity uses slightly more bytes on rare char edits to eliminate char-delta operators; unconstrained Turing-complete `sed` scripts stay rejected.*
  - `fs_tee` (`tee` / `>` / `>>`) — create, overwrite, append, or truncate a file.
  - `fs_rm` (`rm`) — remove file while preserving pre-op CAS snapshot blob.
  - `fs_mv` (`mv`) — internally rewrites POSIX edge cases (`dst` dir $\to$ `dst/<base>`, `dst` file $\to$ `[fs_rm(dst), fs_mv(src, dst)]`, atomic dir subtree move).
  - `fs_mkdir` / `fs_rmdir` (`mkdir` / `rmdir`) — empty directory lifecycle.
  - `fs_chmod` (`chmod +x`/`-x`) — executable bit update.

### Tier 2 — Composable Common Bash Utilities (Rewritten onto Tier 1)
- **Read / Inspect / Filter**: `fs_head`, `fs_tail`, `fs_file`, `fs_pwd`, `fs_cd`, `fs_find` (+ bounded glob), `fs_diff`, `fs_cmp`, `fs_comm`, `fs_wc`, `fs_sort`, `fs_uniq`, `fs_cut`, `fs_tr`, `fs_sha256sum`, `fs_basename`, `fs_dirname`.
- **Opt-In Batch Mutations** (compiled into one atomic post-exec `eh.commit_batch`): `fs_cp` (`cp`/`cp -r`, cycle-checked top-down), `fs_rm_r` (`rm -r`, bottom-up), `fs_touch`, `fs_truncate`, plus `Preset` vendor edit adapters (`Edit`/`str_replace`, `apply_patch`, `str_replace_editor` $\to$ `fs_sed`/`fs_tee`).

---

## 3. Declarative Syntax Support (No Hand-Written Parser)

Reuse a battle-tested parser library (e.g., Go `mvdan.cc/sh/v3/syntax` or Tree-sitter) strictly as an **allowlist AST filter**, persisting canonical ASTs in `ast_programs` + raw records in `source_invocations`:

```ebnf
Program   := List
List      := Pipeline ( ';' Pipeline )*
Pipeline  := SimpleCmd ( '|' PureFilter )* Redir*   (* Value-only read-only pipes; Redir only on terminal stage; mutating sinks off by default *)
SimpleCmd := Word+
Word      := BareLiteral | SingleQuoted | DoubleQuotedLiteral | BoundedPathGlob
Redir     := '<' Path | '>' Path | '>>' Path         (* '>' / '>>' disabled by default until mutation opt-in *)
```

| Syntax Category | Status | Design & Tradeoff |
|---|---|---|
| **Simple commands, quotes, bounded globs (`*`, `**`, `?`), `;`, `<`** | **Supported** | Familiar Linux ergonomics on Windows without shell scripting ambiguity; single-quoted `$` stays literal; globs enforce cardinality/depth caps and `--` argument termination. |
| **Pipelines (`\|`)** | **Open Candidate (Value-Only, Read-Only First)** | *Tradeoff*: Valuable as **ephemeral intermediate values** (avoids temp files & context bloat), but pipes whose values pick downstream mutation targets (e.g., `find \| xargs rm`) act like `def -> use` locks. Rule: **value-only pure filters (`WriteSet = ∅`) only**; stream typing & stage trace granularity remain open. |
| **Output redirections (`>`, `>>`)** | **Opt-In Only** | Disabled by default with all mutations; lowers to `fs_tee`; non-terminal pipeline redirections, `<>`, and non-stdio FDs (`2>`, `&>`) rejected. |
| **Scripting / Code Constructs** (`if`, `for`, `while`, `case`, functions, `&&`, `\|\|`, `$VAR`, `$'...'`, `$(...)`, backticks `` `...` ``, `<(...)`/`>(...)`, `(...)`, `export`, `eval`, `find -exec`/`-execdir`/`-delete`/`-fprint`, `xargs`, `&`/jobs, `awk`, arbitrary `sed` scripts) | **Rejected at Parse Time** | *Tradeoff*: Drops arbitrary one-liner scripting to guarantee local effect/authority visibility; multi-step branching belongs to separate model turns or future [`workflow.md`](workflow.md). |

---

## 4. Five-Class Instruction Boundary

| Class | Scope | Handling |
|---|---|---|
| **0 — Pure Read & Filters** | Tier-1 reads (`fs_stat`, `fs_cat`, `fs_sed_r`, `fs_ls`, `fs_grep`) + Tier-2 read/diff/filters | Enabled by default; lock-free; records typed `ReadSet` + taint. |
| **1 — Compensable FS Writes** | Tier-1/2 mutating `fs_*` + `Preset` edits | Opt-in; live-synced unless copy; $O(1)$ CAS rollback in `execution_history`. |
| **2 — `Boxfile` Toolchains** | `cargo`, `go`, `tsc`, `pytest`, `javac`, `rustfmt`, read-only `git`, staging archives | Snapshot-boundary reversible via per-slot `lstat` mirror diff ([`workspace.md`](workspace.md)). |
| **3 — Irreversible & External** | `context.send` (`allowed_endpoints`), browser/apps (`allowed_apps`), `git push`, `pkg_registry`, `curl`, purge | No fabricated undo; separate `authority` classes + bounded timeout waits. |
| **4 — Non-FS Control** | `/compact`, subagents, jobs, approvals | Dedicated concept APIs (`context`, `workflow`, `concurrency`, `authority`). |
