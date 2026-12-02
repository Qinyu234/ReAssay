# `filesystem`: Two-Layer `File` vs. `Filesystem` ISAs, Operator Stratification, and Declarative Compilation

> **Module Boundary**
> - **Owns**:
>   1. **Bottom Layer — Pure Immutable `File` Content Substrate (`file_blobs`, $\Sigma_{\text{file}}$)**: Write-once immutable `zstd` level 3 on-disk CAS blobs indexed in SQLite, deterministic UTF-8 / logical-line model, Anti-CAS-Oracle rule, and the pure content operator basis (`file.read`, `file.splice` with canonical logical-line wrapper `file.line_replace` as Tier-1 necessary; `file.grep`, `file.diff` as Tier-2 composable).
>   2. **Upper Layer — `Filesystem` Namespace ISA ($\Sigma_{\text{fs}}$)**: Versioned content-addressed Merkle directory trees (`file_trees`) binding `CanonicalPath -> File | Dir` (`fs.resolve`, `fs.ls`, `fs.bind`, `fs.rm`, `fs.mv`, `fs.mkdir`, `fs.rmdir` as Tier-1 necessary; `fs.tree_diff_refs`, bounded batch/tree ops as Tier-2 composable) managing every [`workspace`](workspace.md)—with byte-exact reversibility expressed via the 3-primitive CAS compensation basis in [`execution_history.md`](execution_history.md) rather than 1-to-1 inverse operator pairs.
>   3. **Purely Declarative, Zero-Scripting Command Subset & Existing-Parser Compilation**: Reusing a battle-tested existing shell parser library (e.g., `mvdan.cc/sh/v3/syntax` in Go or declarative Tree-sitter grammar—**never hand-writing a custom lexer/parser from scratch**) strictly as an allowlist AST filter, step-by-step CoW virtual snapshot lowering, static effect-footprint derivation, and lean 2-table SQL AST storage (`ast_programs` + `source_invocations` in [`schema_and_contracts.md`](schema_and_contracts.md)).
> - **Excludes (By Design)**:
>   - Model-specific text-edit tool syntaxes (`sed`, Claude `str_replace`/`Edit`, Codex `apply_patch`, DSH `str_replace_editor`, Kimi/Qwen/Gemini/GLM/Hunyuan schemas)—those belong to **`Preset`** ([`context.md`](context.md)) and lower deterministically into `file.line_replace`/`file.splice + fs.bind`.
>   - Temporal history management, snapshots, and branch pointers—those belong to [`execution_history.md`](execution_history.md) (jointly designed with `filesystem`).
>   - Multi-folder UI presentation, `.gitignore` discovery rules, local `Boxfile` toolchain exemptions, and `curl` quarantine—those belong to [`workspace.md`](workspace.md).
> - **Delegates To**: [`workspace.md`](workspace.md), [`execution_history.md`](execution_history.md), [`authority.md`](authority.md), [`concurrency.md`](concurrency.md), [`trace.md`](trace.md), [`schema_and_contracts.md`](schema_and_contracts.md).
> - **Historical Reference**: Exploratory TLA+ model in [`../spec/Spec_Storage.tla`](../spec/Spec_Storage.tla) (retired as a required gate; see [`verification.md`](verification.md)).

---

## 1. Why `File` and `Filesystem` Are Strictly Separate Layers

A **`File`** and a **`Filesystem`** are fundamentally different algebraic objects:

- **Bottom Layer — `File` (Pure Content Value)**: An immutable byte/text object addressed solely by content digest `blob_sha256`. It has **no paths, no directories, no branches, no soft-delete trash, no locks, and zero write contention**.
- **Upper Layer — `Filesystem` (Managing `Workspace`)**: A versioned content-addressed Merkle directory tree (`snap_id -> root_tree_sha256`) over workspace roots ([`workspace.md`](workspace.md)). It never inspects or splices bytes inside a file; it only manages path bindings and directory nodes.

Paired with [`execution_history`](execution_history.md) (which owns commits, `forward_ops` + `compensation_ops`, and branches), this separation makes **effect analysis (`authority` + `concurrency`) and snapshot reconstruction mathematically clean**: pure `File` computations are side-effect-free, every permission/concurrency footprint is exact at the `Filesystem` namespace boundary, and every reversible mutation has an $O(1)$ byte-exact CAS compensation.

### Immutable `File` Storage Rules (`file_blobs` + On-Disk CAS)
- **Write-Once On-Disk CAS Blobs**: Every `File` object is written atomically once as a **`zstd` level 3** content-addressed file on disk (`<data_dir>/blobs/<aa>/<bb>/<blob_sha256>.zst`) and indexed in `file_blobs(blob_sha256 PK, raw_size, zstd_size, created_hlc_wall_ms, created_hlc_counter)`. Keeping binary payloads out of SQLite keeps database size tiny, backups fast, and reads completely lock-free.
- **Merkle Directory Trees (`file_trees`)**: Every directory node is stored content-addressed in `file_trees(tree_sha256 PK, entries_json)` where each entry is either `{ "type": "file", "sha256": "<hex>", "exec": bool }` or `{ "type": "dir", "tree_sha256": "<hex>" }`. Structural hierarchy makes file/directory path-prefix collisions impossible by construction, gives $O(1)$ structural sharing across snapshots/branches, and reduces per-edit snapshot storage from ~1.1 MB (flat 10k-file manifest) to ~2 KB ($O(\text{depth})$).
- **Logical Coordinate Contract**: Every text `File` defines deterministic 1-indexed logical lines split on `\n` with exact UTF-8 byte offsets while preserving each line's original terminator (`\r\n`, `\n`, or none at EOF) so mixed-EOL files never drift on round-trip.
- **Anti-CAS-Oracle Rule**: External callers (models, UI) **never** pass raw `blob_sha256` hashes to `File` ISA primitives. All external addressing enters via `(wp_id, snap_id, path)` through `fs.resolve` at the `authority` gate, preventing cross-workspace content-deduplication oracle probes.

---

## 2. Two-Tier Operator Stratification (Jointly Designed With `execution_history`)

Operators are strictly stratified into **Tier 1 (Definitional Necessary Basis)**—without which `File` and `Filesystem` cannot even be defined—and **Tier 2 (Composable Operators)**—selected strictly for genuine compositional leverage (token efficiency, bounded history growth, typed pipelines) and compiled down to Tier 1. *(See [`execution_history.md`](execution_history.md) §3 for the paired temporal Tier-1/Tier-2 operators.)*

### 2.1 Tier 1 — Definitional Necessary Operators (Minimal Orthogonal Basis)

Reversibility is achieved via **minimal compensability** ([`execution_history.md`](execution_history.md) §1–2)—not 1-to-1 inverse operator pairs. For **forward editing granularity**, infrequent human character-level edits are subsumed by logical line-level replacement (`file.line_replace`, a deterministic wrapper over byte-exact `file.splice`), while **backward compensation** is uniformly an $O(1)$ 32-byte CAS pointer rebind (`comp.rebind_path(path, prev_blob_sha256_or_ABSENT, prev_exec_bit)`)—eliminating both character-delta undo operators and `fs.rm_restore` twins with zero EOL/hash drift:

| Layer | Primitive | Kind | Signature | Algebraic & Compensation Law |
|---|---|---|---|---|
| **`File`** | `file.read` | Pure Read | `(blob_ref, byte_or_line_range?) -> bytes/text` | Lock-free, deterministic, zero side effects; minimal content observation. |
| **`File`** | `file.splice` *(canonical line wrapper: `file.line_replace`)* | Pure Transform | `file.splice(pre_blob, byte_start, byte_end, new_bytes) -> post_blob` | Byte-exact content transform (`file.line_replace` maps logical 1-indexed line spans onto `file.splice` preserving per-line terminators, subsuming infrequent human char-level edits, create-from-`EMPTY_BLOB`, overwrite, append, and truncate). Always compensated in $O(1)$ byte-exact form via `comp.rebind_path(path, pre_blob_sha256, pre_exec_bit)`. |
| **`Filesystem`** | `fs.resolve` | Tree Read | `(snap_id, path) -> (blob_ref, exec_bit) \| ABSENT` | Point lookup; records `ContentRead(path)` in `ReadSet`; flips `tainted_private` if workspace is private. |
| **`Filesystem`** | `fs.ls` | Tree Read | `(snap_id, dir_path) -> []Entry` | Minimal namespace enumeration; records `DirListing(dir_path)` in `ReadSet` (conflicts only on direct child create/delete/rename, not file content edits). |
| **`Filesystem`** | `fs.bind` | Tree Write | `(snap_id, path, expected_pre, new_blob, exec_bit?) -> new_snap` | Atomic path binding (create/update/exec-bit); compensated by `comp.rebind_path(path, expected_pre \| ABSENT, pre_exec_bit)`. |
| **`Filesystem`** | `fs.rm` | Tree Write | `(snap_id, path) -> new_snap` | Logical unbind from Merkle tree while preserving underlying immutable `File` blob on disk; compensated by `comp.rebind_path(path, pre_blob_sha256, pre_exec_bit)` *(no bespoke `fs.rm_restore` operator or `hidden_trash` table required)*. |
| **`Filesystem`** | `fs.mv` | Tree Write | `(snap_id, src, dst) -> new_snap` | POSIX-safe lowering: `src == dst` is a no-op; if `dst` is an existing directory, target becomes `dst/<basename(src)>`; if `dst` is an existing file, lowers atomically to `[fs.rm(dst), fs.mv(src, dst)]`; directory moves rebind subtree atomically. Compensated via `[comp.rebind_path(src, pre_src), comp.rebind_path(dst, pre_dst_or_ABSENT)]` (or subtree rebind). |
| **`Filesystem`** | `fs.mkdir` / `fs.rmdir` | Tree Write | `(snap_id, dir_path) -> new_snap` | Empty directory lifecycle (`fs.mkdir` requires parent dir exists and target `ABSENT`; `fs.rmdir` requires empty dir); compensated by `comp.set_dir(dir_path, prev_exists)`. |

> **Universal Lowering Target & Frequency-Weighted Granularity**: Model-specific edit tools (`Edit`/`str_replace`, `apply_patch`, `str_replace_editor`) remain in **`Preset`** ([`context.md`](context.md))—never exposing raw shell `sed` in the model-facing `File` kernel—and lower deterministically with zero fuzzy guessing into `file.line_replace` / `file.splice` + `fs.bind`. Human character-level edits from CodeMirror 6 ([`workspace.md`](workspace.md)) are infrequent and are likewise absorbed into logical-line replacement (`file.line_replace`) to avoid maintaining character-level forward operators, while immutable CAS blobs give every edit free $O(1)$ 32-byte `comp.rebind_path` compensation.

### 2.2 Tier 2 — Composable High-Leverage Operators (Built Strictly on Tier 1)

Added **only** where composition saves massive context tokens, bounds `execution_history` size, or enables clean typed pipelines without widening authority:

| Composable Operator | Layer / Owner | Compositional Justification | Tier-1 Lowering & Effect Footprint |
|---|---|---|---|
| `file.grep` (RE2) | `File` | Searches blobs in linear time ($O(\|\text{pat}\| \times \|\text{in}\|)$, zero backtracking) without dumping files into `context`. | Pure read over `file.read`; `ContentRead(scanned_paths)` + private taint. |
| `file.diff` & `fs.tree_diff_refs` | `File` + `Filesystem` | Powers snapshot diffs, `Boxfile` staging diffs, and review UIs without reading unchanged files; Merkle `tree_sha256` skips identical subtrees in $O(1)$. | Pure read comparing two immutable snapshots/blobs; `Read(compared_refs)`. |
| `fs.find` / bounded glob | `Filesystem` + `Workspace` | Traverses workspace tree under `.gitignore` discovery scope yielding a sorted, typed `PathVector`. | Composes `fs.ls` + deterministic lexicographic filter; `GlobMatch(pattern)` / `DirListing(traversed_dirs)`. |
| Pure typed stream filters (`head`, `tail`, `wc`, `sort`, `uniq`, `cut`, `tr`, `sha256sum`) | Pure Pipeline | Composes over `LineStream` / `PathVector` / `MatchStream` via `\|` with zero state mutation. | Zero `WriteSet`; inherits upstream `ReadSet`. |
| Bounded batch mutations (`cp`, `cp -r`, `rm -r`, `touch`, `truncate`, `Preset` multi-hunk edits) | `Filesystem` $\to$ `execution_history` | Preserves familiar multi-file ergonomics while compiling into **one atomic `eh.commit`** with ordered `compensation_ops` (bottom-up for `rm -r`, top-down with ancestor-cycle check for `cp -r`). | Expands deterministically into Tier-1 `file.splice`/`fs.bind`/`fs.rm`/`fs.mkdir`/`fs.rmdir`. |

---

## 3. Purely Declarative, Zero-Scripting Subset, Existing-Parser Compilation & Pattern-Template Extensibility

Models retain familiar **Linux Bash file/directory ergonomics** (avoiding PowerShell degradation on Windows), **without hand-writing a custom shell parser, without supporting shell scripting/code constructs, and without building a runtime plugin system**:

- **No Hand-Written Parser Code**: ReAssay does **not** build a bespoke lexer/parser from scratch. The Gateway reuses a battle-tested existing parser library (e.g., `mvdan.cc/sh/v3/syntax` in Go or a declarative Tree-sitter grammar) strictly as an **allowlist AST filter** that rejects every construct outside the declarative subset below.
- **Zero-Scripting / No Code Constructs**: All code-like shell constructs—including conditional control flow (`if`, `case`, `for`, `while`, `until`, functions, `test`/`[[ ]]`), **runtime status-branching lists (`&&`, `||`)**, subshells/grouping `(...)`, all dynamic expansions (`$VAR`, `${...}`, `$(...)`, `$((...))`, `<(...)`, tilde/brace expansion), environment mutations (`export`/`unset`/`source`/`set`/`shopt`), `eval`/`sh -c`, `find -exec`, arbitrary `xargs`, background `&`/PTY/job control, and scripting engines (`sed -i`, `awk`)—are **rejected at parse/filter time**. Multi-step conditional branching belongs to separate model turns or future [`workflow`](workflow.md), never inside a single shell invocation.

### 3.1 Declarative Accepted Subset (BNF), Read-Only-First Default & Pipeline (`|`) Law
```ebnf
Program   := List
List      := Pipeline ( ';' Pipeline )*
Pipeline  := SimpleCmd ( '|' PureFilter )* Redir*   (* Read-only pipelines prioritized; mutating sinks disabled by default *)
SimpleCmd := Word ( Word | Redir )*
Word      := BareLiteral | SingleQuoted | DoubleQuotedLiteral | BoundedPathGlob
Redir     := '<' Path | '>' Path | '>>' Path         (* Output redirs '>' / '>>' disabled by default until mutation is explicitly enabled *)
```
- **Read-Only First; Mutations Disabled by Default**: Every session, workspace scope, external app connector, and command surface starts in **pure read-only posture (`WriteSet = ∅`)**. All mutating operators (`fs.bind`, `fs.rm`, `fs.mv`, `fs.mkdir`, `fs.rmdir`, output redirections `>`/`>>`, `boxfile.run_transform`, mutating `allowed_apps`) are **disabled by default** and must be explicitly opted into by the user's grant/mode ([`authority.md`](authority.md)).
- **Included Combinators**: Simple commands, literal quoting/escaping (single-quoted regex anchors like `'$'` inside `rg 'foo$'` are valid literals while unquoted/double-quoted `$VAR` expansions are rejected by the parser AST filter), bounded workspace-relative globs (`*`, `**`, `?`), unconditional sequential `;`, and explicit input redirection (`<`), with output redirections (`>`, `>>`) gated behind explicit mutation opt-in.
- **Pipelines (`|`) as Value-Only Ephemeral Intermediate Data (No `def -> use` Effect Locks)**:
  - **Why Pipelines Matter**: Pipelines (`cmd1 | cmd2`, e.g., `rg pattern | head -n 50` or `find ... | sort | wc -l`) pass **ephemeral intermediate values** between stages without creating temporary workspace files or dumping oversized payloads into LLM `context` tokens.
  - **Why Unrestricted Pipes Act Like Locks**: If an upstream stage's runtime value determines a downstream stage's **effect target or permission scope** (e.g., `find ... | xargs rm`), static effect/authority checking breaks and turns into a blocking `def -> use` barrier.
  - **Value-Only & Read-Only-First Pipeline Law**: Pipelines remain under active evaluation with two hard guardrails:
    1. **Value-Only**: Intermediate pipe values may only flow through pure content filtering/projection/aggregation—**never** into target-determining path, permission, or control arguments.
    2. **Read-Only First**: Pure read pipelines (`WriteSet = ∅`, lock-free function composition over immutable `base_snap_id`) are prioritized; mutating pipeline sinks (`>`/`>>`) are **disabled by default**. Open tradeoffs (stream typing, intermediate trace visibility, output caps, stage exit status, and template-matched pipeline forms) remain under evaluation.

### 3.2 Per-Operator Local Authority/Feasibility, Internal Rewriting & Step-by-Step CoW Lowering
Rather than relying on one monolithic global compiler pass, execution follows a clean **per-operator local architecture**:

1. **Phase 1 — Existing-Parser AST Parse & Allowlist Filter**:
   - Parses raw source text using the pinned parser library (`grammar_version`, e.g., `reassay-sh-v1`).
   - Walks the AST against the strict declarative allowlist; any forbidden scripting construct fails immediately (`SYNTAX_ERR` / `FORBIDDEN_CONSTRUCT`).
   - Persists deduplicated canonical AST (`ast_programs`) and raw invocation metadata (`source_invocations`) in SQLite.
2. **Phase 2 — Per-Operator Internal Rewriting, Local Authority & Feasibility Check (Over CoW `(v_snap, v_cwd)`)**:
   - Evaluates each operator sequentially against an in-memory Copy-on-Write virtual state `(v_snap, v_cwd)` initialized to `(base_snap_id, initial_cwd)`.
   - **Per-Operator Internal Rewriting (Pattern Matching + Templates)**: Each operator owns its own internal normalization/rewrite rules—matching its AST/argument pattern and rewriting via declarative templates down to canonical Tier-1 operations (e.g., `fs.mv` internally rewrites POSIX directory/overwrite cases; `file.line_replace` and `Preset` edit operators internally rewrite to `file.splice + fs.bind`; `cp -r`/`rm -r` expand boundedly).
   - **Per-Operator Authority & Feasibility Check**: Inside each operator's own boundary, before applying its virtual effect to `(v_snap, v_cwd)`, the operator locally evaluates both:
     - **Authority** (querying the universal [`authority`](authority.md) `Authorizer` for its exact resolved target, mode, `path_prefixes`, taint, and whether mutation is explicitly enabled); and
     - **Feasibility** (verifying concrete preconditions against `v_snap`, e.g., path existence/absence, non-empty dir check, cycle check, size/fan-out bounds).
   - Accumulates typed **`(ReadSet, WriteSet)`**, ordered Tier-1 `forward_ops`, and 3-primitive CAS `compensation_ops`.
3. **Phase 3 — Concurrency Validation & Atomic `eh.commit`**:
   - If the command is pure read-only (`WriteSet = ∅`), returns the result lock-free and records typed `ReadSet` predicates (`staged_reads`).
   - If mutations are explicitly enabled and `WriteSet != ∅`, validates `(ReadSet ∪ WriteSet) ∩ WritesSince = ∅` ([`concurrency.md`](concurrency.md)) and atomically persists the resulting Merkle `file_trees` nodes and `tx_log` row ([`schema_and_contracts.md`](schema_and_contracts.md) §1.2).

### 3.3 Extensibility via Per-Operator Pattern Matching & Declarative Templates
To extend ReAssay's instruction and integration surface (new compound file operations, bounded pipeline idioms, benchmark utilities, or external app-connector wrappers) **without** writing bespoke parser code or introducing an unconstrained plugin runtime (`dsh`/Cordis/`pi`):
- **Local Pattern-Matching + Template Rewrite**: Each operator extension registers a declarative **pattern-matching + parameterized template rewrite** inside its own operator definition, lowering directly into Tier-1 `File` / `Filesystem` / `execution_history` primitives.
- **Safety Preserved Automatically**: Because each operator rewrites declaratively and enforces its own local authority + feasibility checks under the **read-only-first (mutations disabled by default)** posture, extensions automatically inherit static `(ReadSet, WriteSet)` tracking, `authority` enforcement, and 3-primitive CAS compensation.

---

## 4. Five-Class Instruction Taxonomy (Reversible vs. Irreversible Boundary)

| Class | Algebraic Nature | Minimal Basis / Owner | Pulled Surface Examples & Handling |
|---|---|---|---|
| **Class 0 — Pure Read & Stream Filters** | Zero mutation; lock-free; trivially idempotent (records typed `ReadSet` + private taint) | Tier-1 `file.read`, `fs.resolve`, `fs.ls` + Tier-2 `file.grep`, `file.diff`, `fs.tree_diff_refs`, `fs.find`, pure filters | `cat`, `head`, `tail`, `ls`, `find`/`glob`, `stat`, `file`, `pwd`/`cd` (virtual cwd), `grep`/`rg` (finite profile), `diff`/`cmp`/`comm`, `wc`/`sort`/`uniq`/`cut`/`tr`/`sha256sum` |
| **Class 1 — Compensable State Operators** | Byte-exact $O(1)$ compensation via the **3-primitive CAS compensation basis** (`comp.rebind_path`, `comp.set_dir`, `comp.set_branch_head`) in `execution_history` | Tier-1 `file.splice` (`file.line_replace`) + `fs.bind`/`fs.rm`/`fs.mv`/`fs.mkdir`/`fs.rmdir` (+ `eh.commit`) | `>`/`>>`/`tee`, `touch`, `truncate`, `cp`/bounded `cp -r`, `mv`, `rm`/bounded `rm -r`, `mkdir`/`rmdir`, `chmod +x` (`exec` bit), human char-level edits (subsumed by `file.line_replace`), and all **`Preset` edit tools** |
| **Class 2 — Boundary-Isolated Quasi-Reversible (`Boxfile`)** | Process internals opaque; reversible strictly at **workspace snapshot boundary** via per-slot staging mirror diff (`lstat`, no symlink follow) | `boxfile.run_probe` (RO) & `boxfile.run_transform` (diff staging $\to$ `file.splice + fs.bind + fs.rm`) | Compilers/tests/linters/formatters (`cargo`, `go`, `tsc`, `pytest`, `javac`, `rustfmt`, optional `clice`), read-only `git`, staging-scoped `tar`/`gzip`/`zip` |
| **Class 3 — Irreversible & External Egress Operators** | **No fabricated inverse**; separate `authority` classes (`allowed_endpoints`, `allowed_apps`, or audited destructive gate) + **bounded timeout wait** | Registered endpoints/apps or irreversible descriptors (never inside `filesystem` grammar) | Billed LLM `context.send` (`allowed_endpoints`), browser/web search & future external apps (`allowed_apps`), remote `git push`/mutating `git fetch`, `pkg_registry` installs, mutating `curl`/webhooks, physical blob/history purge, `chown`, host writes outside root |
| **Class 4 — Non-Filesystem Control Operators** | Not shell syntax; routed to dedicated concept APIs | `context`, `workflow`, `concurrency`, `authority` | `/compact`/context fork/preset switch/tool discovery (`context`); subagent spawn/wait/join, `&`/`jobs`/`wait`/`kill`, plan/todo (`workflow` + `concurrency`); approvals/grants (`authority`) |

See [`reference/instruction_catalog.md`](reference/instruction_catalog.md) §6 for the full command-by-command mapping.

### Unresolved Grammar Edges
Exact allowed flag subsets per utility (`rg`, `find`, `cp -r`, `rm -r`), max step/glob fan-out caps per single `;` invocation, and exact error-code schemas for `compile_error_json` remain under active refinement.
