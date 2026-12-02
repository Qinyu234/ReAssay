# Agent Instruction Catalog

This is a reference appendix, not a tenth concept document. It collects common instruction surfaces used by Linux coding agents so ReAssay can compare them before deciding what to adopt. Product details change; verify against the linked official documentation when making a compatibility decision.

## 1. Linux shell and search tools

### Common Bash forms

| Class | Common forms |
|---|---|
| File/directory | `pwd`, `cd`, `ls`, `find`, `stat`, `file`, `cat`, `head`, `tail`, `touch`, `mkdir`, `rmdir`, `cp`, `mv`, `rm`, `ln`, `readlink`, `chmod`, `chown`, `truncate`, `install`, `mktemp` |
| Search/text | `grep`, `rg`/`ripgrep`, `sed`, `awk`, `cut`, `sort`, `uniq`, `wc`, `tr`, `xargs`, `tee`, `diff`, `cmp`, `comm`, `patch` |
| Archive/space | `tar`, `gzip`, `gunzip`, `zip`, `unzip`, `du`, `df`, checksums (`sha256sum`) |
| Quoting/expansion | quotes, escapes, tilde, assignments, globbing, brace expansion, parameter expansion |
| Composition | pipes `\|`, `\|&`; lists `;`, `&&`, `\|\|`; command grouping, subshells, redirection and here-documents |
| Control | `if`, `case`, `for`, `while`, `until`, functions, `return`, `break`, `continue`, `test`, `[[ ]]` |
| Process/environment | `export`, `unset`, `source`, `set`, `shopt`, `$?`, `PIPESTATUS`, jobs, `&`, `wait`, signals, command/process/arithmetic substitution |

This inventory is deliberately broad. Bash syntax and builtins are distinct from external executables resolved through `PATH`; GNU Coreutils, Findutils, Grep, Sed, Gawk, Diffutils, and ripgrep each have their own manuals and version/option surfaces. Official upstream links for those manuals are indexed in this directory's [`README.md`](README.md). `filesystem.md` owns the exposed host `Filesystem` Bash-native `fs_*` surface and bounded declarative lowering. `workspace.md` owns paths and integration with an existing tree; `workflow.md` owns future resumable multi-step control; `authority.md` owns what may run and where. The catalog is not a promise to implement arbitrary Bash or every installed executable.

### ripgrep (`rg`)

Frequently used forms to study: `rg PATTERN [PATH...]`, `-n`, `-i`, `-F`, `-g GLOB`, `-t TYPE`, `-l`, `-L`, `-c`, `-C N`, `-A/-B N`, `--hidden`, `--no-ignore`, `--glob '!PATTERN'`, `--files`, `--files-with-matches`, `--count-matches`, `--json`, `--follow`.

For an agent harness, separate pure workspace search from host search. Recursive traversal, ignore rules, hidden files, symlink following, binary handling, encoding, output truncation, and stable ordering all affect results and authority. Reference: [ripgrep user guide](https://github.com/BurntSushi/ripgrep/blob/master/GUIDE.md).

## 2. Model-initialized tool definitions

Here, a **tool** means the name, description, input schema, and call/result contract initialized into a model request by a vendor harness. Product UI features, slash commands, plugin catalogs, and generic API tool-call transport are not evidence that a particular model-visible tool exists. Keep those layers separate when comparing vendors.

The comparison in [`model_visible_tools.md`](model_visible_tools.md) summarizes these tools; captured source descriptions and upstream links are in [`README.md`](README.md). In particular, Claude Code's `Edit` is an exact `old_string` → `new_string` replacement tool, not a reference to Bash `sed`.

| Vendor / harness | Documented model-visible examples | Boundary |
|---|---|---|
| Anthropic / Claude Code | `Read`, `Write`, `Edit`, `Bash`, `Glob`, `Grep`, `Agent` | `Edit` is exact unique literal replacement by default. |
| OpenAI / Responses API | `shell`, `apply_patch` | Native API tools; Codex CLI's full runtime tool set is a separate, configuration-dependent catalog. |
| Google / Gemini CLI | `read_file`, `list_directory`, `glob`, `grep_search`, `replace`, `write_file`, `run_shell_command` | Registry/configuration controls availability; `replace` is exact literal replacement by default. |
| DeepSeek / DSH | Profile-selected `bash`, filesystem tools, `str_replace_editor`, search and other packages | Consult the full catalog; a catalog entry is not necessarily mounted in a profile. |
| GLM / ZCode | Tool search can load definitions on demand | Public references here do not expose the complete initialized schema set. |
| Kimi / Kimi Code | `Read`, `Write`, `Edit`, `Grep`, `Glob`, `ReadMediaFile`, `Bash`, task and web tools | Built-ins are documented separately from optional host-provided tools. |
| Qwen / Qwen Code | `read_file`, `write_file`, `edit`, `notebook_edit`, `list_directory`, `glob`, `grep_search`, `run_shell_command` | Some tools are opt-in; notebook edits use prior-read cell IDs. |

### Provider-specific references

- Anthropic: [Claude Code tools reference](https://code.claude.com/docs/en/tools-reference).
- OpenAI: [Responses API tools](https://developers.openai.com/api/docs/guides/tools), [shell](https://developers.openai.com/api/docs/guides/tools-shell), [apply patch](https://developers.openai.com/api/docs/guides/tools-apply-patch), [Codex CLI](https://learn.chatgpt.com/docs/codex/cli).
- Google: [Gemini CLI file-system tools](https://github.com/google-gemini/gemini-cli/blob/main/docs/tools/file-system.md), [shell tool](https://github.com/google-gemini/gemini-cli/blob/main/docs/tools/shell.md), [tools reference](https://github.com/google-gemini/gemini-cli/blob/main/docs/reference/tools.md).
- DeepSeek: [Harness tool catalog](https://github.com/deepseek-ai/deepseek-harness/blob/master/docs/tool-catalog.md); API function tools are caller-defined ([tool calls](https://api-docs.deepseek.com/guides/tool_calls/)).
- GLM: [ZCode Agent](https://zcode.z.ai/en/docs/agents), [ADE tools](https://zcode.z.ai/en/docs/ADE-tools), [tool search FAQ](https://zcode.z.ai/en/docs/qa).
- Kimi: [Kimi Code built-in tools](https://github.com/MoonshotAI/kimi-code/blob/main/docs/en/reference/tools.md).
- Qwen: [Qwen Code tool introduction](https://github.com/QwenLM/qwen-code/blob/main/docs/developers/tools/introduction.md), [file-system tools](https://github.com/QwenLM/qwen-code/blob/main/docs/developers/tools/file-system.md).

## 3. SQL and time-travel / audit patterns

Common approaches worth comparing:

1. **Append-only event history / event sourcing:** store ordered commands or state-transition events; rebuild a view by replay. ReAssay's instruction-sequence-to-snapshot idea is closest to this.
2. **Temporal tables / system-versioned rows:** keep prior row versions with valid-time boundaries. Useful for relational metadata, but not automatically a filesystem snapshot format.
3. **Write-ahead log / transaction log:** database recovery and replication mechanisms. These are engine-level logs, not necessarily a stable application API for arbitrary workspace reconstruction.
4. **Snapshot plus delta/checkpoint:** periodically store a base snapshot and replay subsequent instructions. This bounds reconstruction cost while preserving selected historical boundaries.
5. **Audit/change tables and triggers:** record who changed what and when. Audit logs are useful evidence, but often do not contain enough reversible payload to reconstruct state.

### SQLite consideration (Adopted for Phase 1–3)

SQLite is transactional and serializable, and serializes database writes: multiple readers may coexist, only one writer is active at a time. WAL improves reader/writer coexistence without creating multi-writer concurrency. For ReAssay's Phase 1–3 singleplayer + multiagent local runtime, brief single-writer SQLite serialization is acceptable (agent turns spend seconds in LLM inference while SQLite commits take sub-millisecond time) and avoids heavyweight server daemon overhead; PostgreSQL remains an optional Phase-4 multiuser backend ([`../concurrency.md`](../../concurrency.md)). SQLite's transaction and isolation behavior is documented in [transactions](https://www.sqlite.org/lang_transaction.html), [isolation](https://www.sqlite.org/isolation.html), and [transactional guarantees](https://www.sqlite.org/transactional.html).

SQL standard temporal features, engine transaction logs, and application-level event history solve different problems. The design explicitly states what SQL stores (sequence relationships and Merkle tree metadata), where immutable file content versions live (on-disk CAS blobs; optional `zstd` compression deferred as a future optimization), how the central 2-tuple HLC establishes order, and which historical boundaries remain reconstructible. Do not confuse SQLite's WAL with application-level `execution_history`.

## 4. Agent functions: model-facing and user-facing

This is a functional inventory, not a claim that every product or model supports every feature. Keep model-callable tools distinct from controls operated by the user. Feature names and UI commands vary by vendor.

| Actor / function | Common capabilities to compare | Core-doc owner |
|---|---|---|
| Model: inspect and change project | Read/list/search; exact edit/replace or patch; shell/terminal; inspect diffs and command results | `filesystem.md`, `workspace.md`, `context.md` |
| Model: use external capabilities | Web search/fetch, browser/computer, image/media input, tool discovery/loading, MCP-backed calls | `context.md`, `authority.md`, `experiment.md` |
| Model: structure work | Activate a skill; plan/todo; ask user; delegate to subagent; run/wait/stop background jobs | `context.md`, `workflow.md`, `concurrency.md` |
| User: operate a context | Start/clear, continue/resume, fork/branch, rename, select workspace/model, attach context, inspect status/context, compact, interrupt/steer/cancel | `context.md`, `execution_history.md`, `workflow.md` |
| User: control access and review | Approve/deny actions, choose permission mode, inspect proposed diffs, restore/checkpoint, grant workspace paths or tools | `authority.md`, `workspace.md`, `trace.md` |
| User: manage reusable procedures | Find, enable/disable, install, invoke, and reload skills; inspect their descriptions and resources | `context.md`, `experiment.md` |
| User: manage integrations | Connect/disconnect MCP or other tool providers; inspect active tools and grants | `authority.md`, `experiment.md`, `context.md` |
| Harness: preserve and recover | Append calls/results, retain sequence/IDs, link commands to filesystem effects, cancel safely, reconstruct selected snapshots | `execution_history.md`, `trace.md`, `concurrency.md`, `filesystem.md` |

### Project-native instruction files

The three development conventions to interoperate with are OpenAI Codex `AGENTS.md`, Anthropic Claude Code `CLAUDE.md`, and Google Gemini CLI `GEMINI.md`. Read them as project instructions, preserve which file and directory supplied each instruction, and support root-to-subdirectory scope. Codex also recognizes `AGENTS.override.md`; Claude Code can use `AGENTS.md` in place of `CLAUDE.md`; Gemini can load `GEMINI.md` hierarchically and just in time. Do not translate one format into another or import private/user-level context by default. Exact precedence and duplicate-file behavior remain an implementation decision. See [`workspace.md`](../../workspace.md) and the official references linked below.

Project-instruction sources: [Codex AGENTS.md](https://learn.chatgpt.com/docs/agent-configuration/agents-md), [Claude Code project instructions](https://code.claude.com/docs/en/overview), and [Gemini CLI GEMINI.md](https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/gemini-md.md).

User controls and reusable-function sources: [Claude Code commands](https://code.claude.com/docs/en/commands), [Codex CLI](https://learn.chatgpt.com/docs/codex/cli), [Codex skills](https://learn.chatgpt.com/docs/build-skills), [Gemini CLI commands](https://github.com/google-gemini/gemini-cli/blob/main/docs/reference/commands.md), [Gemini skills](https://github.com/google-gemini/gemini-cli/blob/main/docs/cli/skills.md), [Kimi Code tools](https://github.com/MoonshotAI/kimi-code/blob/main/docs/en/reference/tools.md), and [Qwen Code tools](https://github.com/QwenLM/qwen-code/blob/main/docs/developers/tools/introduction.md).

The nine concept docs own these concerns: `filesystem.md` owns declarative shell syntax and file-operation lowering; `workspace.md` owns folder sets, Git scope, ignore rules, and native project instruction files; `context.md` owns model-visible messages and tool calls/results; `execution_history.md` owns instruction-level forward/compensation reconstruction; `workflow.md` owns resumable multi-step control; `experiment.md` owns agent evaluation; `concurrency.md` owns HLC ordering, lock-free validation, and single-writer SQLite posture; `trace.md` records context/tool/sequence relationships; `authority.md` owns tool availability, grants, and external endpoint/app exemptions. The [capability inventory](capability_inventory.md) keeps the broader de-duplicated feature list and product-specific differences.

## 5. Remaining open design questions

- Which exact flag subsets per utility (`rg`, `find`, `cp -r`, `rm -r`) should be admitted by the declarative AST allowlist filter?
- How should **pipelines (`|`) as ephemeral intermediate values** be scoped—bounded pure-filter shell pipes, pattern-matched pipeline templates, or explicit typed intermediate handles?
- How should **interpreter pattern-matching + declarative template rules** be authored and versioned for extending compound commands, benchmark workflows, and external app connectors without imperative plugins?
- What compact compaction summary format preserves enough information to continue autoregressive work and reconstruct a selected workspace snapshot?
- What schemas should future external app connectors (`meta_app_connectors`) standardize across browser search, MCP, and desktop/SaaS integrations?

*(Resolved earlier questions: vendor-native edit tools are owned by `Preset` lowering deterministically to `fs_sed` / `fs_tee`; Phase 1–3 uses embedded single-writer SQLite WAL with optional Phase-4 PostgreSQL scaling; the accepted shell subset is strictly declarative and zero-scripting via an existing parser library.)*

## 6. Classification of Pulled Instructions: Two-Tier Operator Basis, Declarative Compilation & Irreversible Boundary

To derive the smallest useful grammar and operator basis jointly across [`filesystem`](../../filesystem.md) and [`execution_history`](../../execution_history.md), operators are stratified first into **Tier 1 (Definitional Necessary Basis)** and then **Tier 2 (Composable High-Leverage Operators)**, parsed via an existing battle-tested shell parser library (no hand-written parser code) acting strictly as an allowlist filter over a purely declarative, zero-scripting subset, lowered via step-by-step CoW virtual snapshots, and persisted in lean 2-table SQLite AST storage (`ast_programs` + `source_invocations`).

### 6.1 Tier-1 Definitional Necessary vs. Tier-2 Composable Summary (Compensability Model)
- **Reversibility = Minimal Compensability + Frequency-Weighted Memory**: Rather than 1-to-1 inverse operator pairs, all reversible file/namespace mutations compile to a **3-primitive CAS compensation basis** (`comp.rebind_path` supporting both file blobs and directory `{kind:"dir", tree_sha256}` subtrees, `comp.set_dir`, `comp.set_branch_head`). Infrequent human character-level forward edits are subsumed by logical line-level replacement (`fs_sed`), while immutable on-disk CAS blobs make every content/namespace undo a 32-byte $O(1)$ byte-exact `comp.rebind_path`; the remaining four operational concepts (`workspace`, `context`, `workflow`, `experiment`) participate via their own minimal compensation primitives in `domain_compensations` ([`../execution_history.md`](../../execution_history.md) §2).
- **Tier 1 — Atomic Bash-Native Operators (`fs_<cmd>` / `fs_<cmd>_<variant>`, e.g., `fs_sed_r`)**:
  - `Filesystem` (11): `fs_stat`, `fs_cat`, `fs_sed_r`, `fs_ls`, **`fs_grep`** *(atomic read search)*, plus opt-in writes `fs_sed`, `fs_tee` *(lowers `>`/`>>`/`touch`/`truncate`)*, `fs_rm`, `fs_mv`, `fs_mkdir`/`fs_rmdir`, `fs_chmod`. *(No custom invented names like `file.splice`/`fs.bind`; internal CAS `file_blobs` and Merkle `file_trees` are snapshot storage mechanics under `execution_history`, live-synced unless explicitly marked `mount_mode = 'copy'`.)*
  - `execution_history` (8): `eh.commit_batch` (`eh.commit`), `eh.record_irreversible`, `eh.reconstruct`, `eh.rollback_to` *(direct object time-point rollback for files/`context`/`Session`)*, `eh.fork` *(independent copy in `workspace_copy_mounts` by default)*, `eh.diff` *(time-based diff service)*, `eh.query` *(read/search optimization)*, `eh.replay` *(`state_scrub` vs. isolated `reexec`; winner promotion reuses `fs_rm_r`/`fs_rmdir` + `fs_mv`, no `adopt_winner`)*.
- **Tier 2 — Composable Common Bash Filesystem Utilities**:
  - Read/inspect/diff/filter utilities: `fs_head`, `fs_tail`, `fs_file`, `fs_pwd`, `fs_cd`, `fs_find` *(+ bounded glob)*, `fs_diff`, `fs_cmp`, `fs_comm`, pure filters (`fs_wc`, `fs_sort`, `fs_uniq`, `fs_cut`, `fs_tr`, `fs_sha256sum`, `fs_basename`, `fs_dirname`).
  - Bounded opt-in mutations lowering into one atomic `eh.commit_batch`: `fs_cp` (`cp`/`cp -r`), `fs_rm_r` (`rm -r`), `fs_touch`, `fs_truncate`, `Preset` edit adapters.

### 6.2 Declarative Zero-Scripting Subset, Per-Operator Rewriting & Read-Only-First Pipeline Law
- **Read-Only First (Mutations Disabled by Default)**: All sessions, workspace scopes, external app connectors, and command surfaces start strictly read-only (`WriteSet = ∅`); mutating operators (`fs_sed`, `fs_tee`, `fs_rm`, `fs_mv`, `fs_mkdir`, `fs_rmdir`, `fs_chmod`, `>`/`>>`, `boxfile.*`, mutating `allowed_apps`) are **disabled by default** until explicitly opted in.
- **Retain**: Simple commands, literal single/double quotes and escapes, bounded workspace globs (`*`, `**`, `?` with cardinality/depth caps and `--` terminator), unconditional sequential `;`, and explicit input redirection (`<`; `>`/`>>` require mutation opt-in and terminal-stage placement only). **Open candidate — Value-Only Pipelines (`|`)**: bounded read-only pipelines exclusively into pure filters (`WriteSet = ∅`) as ephemeral intermediate values that avoid temporary workspace files and excessive context tokens; intermediate pipe values must **never** determine downstream mutation/permission targets (avoiding `def -> use` lock barriers).
- **Per-Operator Rewriting, Closed Flag Allowlist, Local Authority & Feasibility (No Hand-Written Parser)**: Existing parser library AST parse (`mvdan.cc/sh/v3/syntax` or Tree-sitter) $\to$ strict declarative allowlist filter $\to$ **per-operator internal pattern-matching/template rewriting + closed flag allowlist + local authority & feasibility checks** on canonical physical paths over CoW `(v_snap, v_cwd)` $\to$ canonical AST/invocation persistence (`ast_programs` + `source_invocations`) and atomic CAS/SQLite-first `eh.commit_batch` when mutations are enabled.
- **Reject at Parse/Filter Time (Zero Scripting / No Code Constructs)**: Shell control flow (`if`, `case`, `for`, `while`, `until`, functions, `test`/`[[ ]]`), runtime status branching (`&&`, `||`), subshells/grouping `(...)`, all dynamic expansions (`$VAR`, `${...}`, `$'...'`, `$(...)`, backticks `` `...` ``, `$((...))`, `<(...)`/`>(...)`, tilde/brace expansion), `<>`/non-stdio FDs (`2>`, `&>`), `export`/`unset`/`source`/`set`/`shopt`, `eval`/`sh -c`, `find -exec`/`-execdir`/`-delete`/`-fprint`, `sort -o`/`--compress-program`, `rg --pre`/`-f`/`--follow`, arbitrary `xargs`, background `&`/`jobs`/`wait`/signals/PTY, and arbitrary `sed`/`awk` scripts.

### 6.3 Command-by-Command Algebraic Classification

| Pulled Instructions / Tools | Class | Minimal Lowering / Owner | Reversibility & Guardrail |
|---|---|---|---|
| `cat`, `sed -n`, `head`, `tail`, `read` | **Class 0 (Pure Read)** | Tier-1 `fs_cat`, `fs_sed_r` (+ Tier-2 `fs_head`, `fs_tail`) | Zero mutation; records `ContentRead` + private taint |
| `ls`, `find`, `glob`, `stat`, `file`, `pwd`, `cd` | **Class 0 (Pure Read)** | Tier-1 `fs_ls`, `fs_stat` + Tier-2 `fs_find`, `fs_file`, `fs_pwd`, `fs_cd` | Zero mutation; records `DirListing`/`GlobMatch`; respects `.gitignore` discovery scope |
| `grep`, `rg` | **Class 0 (Tier-1 Atomic Read)** | Tier-1 `fs_grep` | Zero mutation; atomic read search; structured output, never piped into target-determining mutations like `xargs rm` |
| `diff`, `cmp`, `comm`, `sha256sum`, `wc`, `sort`, `uniq`, `cut`, `tr`, `basename`, `dirname` | **Class 0 (Pure Transform/Filter)** | Tier-2 `fs_diff`, `fs_cmp`, `fs_comm` or pure typed pipe filters (`fs_wc`, `fs_sort`, ...) | Zero mutation; pure deterministic data transform |
| `>` / `>>` / `tee`, `touch`, `truncate`, bounded `sed`, human char-level edits | **Class 1 (Compensable, opt-in)** | Tier-1 `fs_sed`, `fs_tee` (+ Tier-2 `fs_touch`, `fs_truncate`) | Disabled by default; $O(1)$ 32B byte-exact `comp.rebind_path` (infrequent char forward edits subsumed by line-scoped `fs_sed`) |
| Vendor edit tools (`Edit`, `str_replace`, `replace`, `apply_patch`, `str_replace_editor`, `notebook_edit`) | **Class 1 (Compensable via `Preset`, opt-in)** | `Preset.edit_lowering_adapter` $\to$ `fs_sed` / `fs_tee` | Zero fuzzy guessing; $O(1)$ `comp.rebind_path`; unconstrained Turing-complete `sed` scripts excluded |
| `cp` (bounded `cp -r`) | **Class 1 (Compensable, opt-in)** | Tier-2 `fs_cp` $\to$ `fs_cat` + `fs_tee` + `fs_mkdir` (top-down with ancestor-cycle check) | Compensated via `comp.rebind_path(dst, prev_or_ABSENT)` + `comp.set_dir` |
| `mv` | **Class 1 (Compensable, opt-in)** | Tier-1 `fs_mv(src, dst)` (internally rewrites POSIX overwrite & dir moves) | Compensated via `[comp.rebind_path(src, pre_src), comp.rebind_path(dst, pre_dst_or_ABSENT)]` |
| `rm` (bounded `rm -r`) | **Class 1 (Compensable, opt-in)** | Tier-1 `fs_rm` / Tier-2 `fs_rm_r` (bottom-up unbind; on-disk CAS snapshot blob intact) | Compensated via `comp.rebind_path(path, pre_blob_sha256, pre_exec_bit)` + `comp.set_dir` |
| `mkdir`, `rmdir` | **Class 1 (Compensable, opt-in)** | Tier-1 `fs_mkdir` / `fs_rmdir` | Compensated via `comp.set_dir(dir_path, prev_exists)` |
| `chmod +x` (executable bit only) | **Class 1 (Compensable, opt-in)** | Tier-1 `fs_chmod` | Compensated via `comp.rebind_path(path, pre_blob_sha256, pre_exec_bit)` |
| `ln` (symlinks), `readlink`, `realpath` | **Excluded / Deferred** | Rejected at canonical path boundary & `Boxfile` `lstat` diff (`workspace.md`) | Prevents root-escape & ambiguous path footprints |
| Compilers, tests, linters, formatters (`cargo`, `go`, `tsc`, `pytest`, `javac`, `rustfmt`, optional `clice`), local `git` & everyday dev tools, staging `tar`/`gzip`/`zip` | **Class 2 (Quasi-Reversible `Boxfile`)** | `boxfile.run_probe` (RO) or `boxfile.run_transform` (per-slot `lstat` diff $\to$ snapshot commit in `execution_history`) | Snapshot-boundary reversible only; shared `scratch_caches` excluded; monotonic `mtime` bump; Windows Job Object / Linux `bwrap` *(Dockerized env open/uncertain)* |
| Remote `git push`/`fetch`, `pkg_registry` installs, mutating `curl`/webhooks, physical blob purge, `chown`, host writes outside root | **Class 3 (Irreversible)** | Separate `authority` class (never inside `filesystem` grammar) | **No fabricated inverse**; bounded timeout wait + mandatory `WaitingHuman` confirmation (audited gate) |
| Model inference `context.send` | **Class 3 (Typed Egress Exemption)** | `context.send` via `allowed_endpoints` (`data_tier`) + OS-keychain Secret broker | Cannot un-send billed tokens; pre-egress `context_send_reservations` (+ future auto-dedup); recorded append-only in `context_events` + `trace` |
| Future external apps (MCP, desktop/SaaS; browser integration uncertain/open) | **Class 3 (Typed App Exemption)** | `allowed_apps` (`meta_app_connectors` with `data_tier` + `access_mode`) | Separate from raw `net_domains`; `public_only` apps blocked when tainted |
| `/compact`, context fork/switch, skill activation, tool discovery | **Class 4 (Non-Filesystem Control)** | [`context`](../../context.md) API | Context Engineering surface, not shell grammar |
| Subagent spawn/wait/join, `&`/`jobs`/`wait`/`kill`, plan/todo | **Class 4 (Non-Filesystem Control)** | [`concurrency`](../../concurrency.md) / future [`workflow`](../../workflow.md) API | Permission boundaries + optional TTL leases; explicit semantic delegation instructions (no fixed Mode A/B) |
| Approvals, permission modes, grant scoping | **Class 4 (Non-Filesystem Control)** | [`authority`](../../authority.md) API | Compiled-effect gate; rechecked on resumption |
