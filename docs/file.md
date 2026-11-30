# `File`: Immutable Content Substrate, Pure Content ISA, and Effect-Typed Bash Lowering

> **Module Boundary**
> - **Owns**: The bottom-most **`File`** storage substrate (write-once immutable `zstd` CAS blobs, UTF-8 / logical-line model), the pure content-level **`File` ISA ($\Sigma_{\text{file}}$)** (`file.read`, `file.grep`, `file.diff`, `file.splice`), and the **Effect-Typed Bash Lowering Table** that preserves POSIX Bash ergonomics externally while compiling every command internally into cleanly separated `File` (pure) + `Filesystem` (namespace effect) steps for trivial `Authority` and `Concurrency` calculation.
> - **Excludes (By Design)**:
>   - Directory trees, canonical `/` paths, snapshots, branches, `Boxfile` mirrors, and soft-delete trash—those belong to the **`Filesystem` namespace layer inside [`workspace.md`](workspace.md)**.
>   - Model-specific text-edit tool syntaxes (`sed`, Claude `str_replace`, Codex `apply_patch`, or domestic-model harness schemas)—those belong to **`Preset`** ([`tape.md`](tape.md)) and lower deterministically to `file.splice`.
> - **Delegates To**: [`workspace.md`](workspace.md) (`Filesystem` namespace bindings `Path -> File`, `Boxfile`, `curl` quarantine), [`authority.md`](authority.md) (universal gate + anti-CAS-oracle rule forbidding raw `blob_sha256` external calls), [`concurrency.md`](concurrency.md) (effect-set conflict checking at `Filesystem` commit time), [`backtracking.md`](backtracking.md) (immutable blob preservation + `Snapshot + OTel ES`), [`schema_and_contracts.md`](schema_and_contracts.md) (`file.blobs` DDL).

---

## 1. Why `File` and `Filesystem` Are Separate Layers

A **`File`** and a **`Filesystem`** are fundamentally different algebraic objects:
- **Bottom Layer — `File` (Pure Content Value)**: An immutable byte/text object addressed solely by content digest `blob_sha256`. It has **no paths, no directories, no branches, no soft-delete trash, no locks, and zero write contention**.
- **Upper Layer — `Filesystem` (Managing `Workspace`)**: A versioned namespace tree (`snap_id: CanonicalPath -> blob_sha256 | Dir`) owned by [`workspace.md`](workspace.md). It never inspects or splices bytes inside a file; it only manages path bindings, snapshots, branches, and local `Boxfile` staging mirrors.

This separation makes **effect analysis (`Authority` + `Concurrency`) mathematically straightforward**: pure `File` computations are side-effect-free, while every permission check (`wp_scopes`, `path_prefixes`, `tainted_private`) and every concurrency check (`PathReadSet`, `PathWriteSet`) is computed cleanly at the `Filesystem` namespace boundary.

---

## 2. Write-Once Immutable `File` Storage (`file.blobs`)

- Every `File` object is stored once in `file.blobs(blob_sha256 PK, raw_size, payload_zstd, created_hlc)` using fixed **`zstd` level 3** compression.
- **Zero Read Locks, Zero Write Amplification**: Because blobs are strictly write-once immutable, foreground `file.read`, `file.grep`, and `file.diff` require zero row locks and zero `last_accessed` updates. *(Multi-stage hot/cold dictionary tiering is deferred as an optional future storage optimization.)*
- **Logical Coordinate Contract**: Every text `File` defines deterministic 1-indexed logical lines split strictly on `\n` with exact UTF-8 byte offsets and preserved EOL metadata (`LF` vs. `CRLF`).
- **CAS Security Invariant (Anti-Oracle Rule)**: External callers (models, UI, `shim/`) **never** invoke `File` ISA with raw `blob_sha256` hashes. All external access enters via `(workspace_id, snap_id, path)` through the `Workspace` `Filesystem` gate ([`authority.md`](authority.md)), preventing cross-workspace hash-probing side channels.

---

## 3. Pure Content ISA ($\Sigma_{\text{file}}$)

| Kernel Instruction | Kind | Signature | Algebraic & Concurrency Properties |
|---|---|---|---|
| `file.read` | Pure Read | `(blob_ref, start_line?, end_line?) -> text` | Lock-free, deterministic, zero side effects. |
| `file.grep` | Pure Read | `(blob_ref, re2_pattern (<=256B)) -> []Match` | Linear-time RE2 (zero catastrophic backtracking), lock-free. |
| `file.diff` | Pure Read | `(blob_a, blob_b) -> Patch` | Pure content diff between two immutable blobs. |
| `file.splice` | Pure Transform | `(pre_blob, byte_off, drop_len, ins_bytes) -> post_blob` | **Pure algebraic bijection**: zero locks, zero path contention; creating a new file splices against `EMPTY_BLOB`. Swapping `(drop_len, ins_bytes)` with `(len(ins_bytes), deleted_bytes)` restores `pre_blob` bit-for-bit. |

> **Universal Lowering Target**: Both human CodeMirror 6 `ChangeSet`s ([`workspace.md`](workspace.md)) and every model-adapted `Preset` edit tool—Claude `str_replace`, Codex `apply_patch`, Gemini, or DeepSeek/Qwen/Kimi/GLM/Hunyuan harness tools ([`tape.md`](tape.md))—compile with **zero fuzzy guessing** into pure `file.splice` calls, followed by an atomic `fs.bind` on the `Workspace` namespace.

---

## 4. Bash-Ergonomic Surface $\to$ Effect-Typed Internal Lowering

Externally, models retain familiar **POSIX Bash ergonomics** (`cat`, `ls`, `grep`, `diff`, `rm`, `mv`, `mkdir`, `rmdir`, bounded pipes `|`, short-circuit `&&`, plus `Preset`-adapted edit tools). Internally, the Gateway lowers every command into a typed sequence of **`File` (Pure)** and **`Filesystem` (Effectful)** primitives so `Authority` and `Concurrency` read exact footprints without ad-hoc parsing:

| External Surface Command | Internal Lowering (`Filesystem` + `File`) | Computed Effect Footprint (`Authority` & `Concurrency`) |
|---|---|---|
| `cat path [s..e]` | `b = fs.resolve(snap, path)` $\to$ `file.read(b, s, e)` | `Read(path)` + flips `tainted_private` if workspace is private |
| `ls dir` | `fs.ls(snap, dir)` | `Read(dir_manifest)` + flips `tainted_private` if private |
| `grep dir pat` | `paths = fs.ls(snap, dir)` $\to$ `∀p: file.grep(fs.resolve(p), pat)` | `Read(scanned_paths)` + flips `tainted_private` if private |
| `diff snap_a snap_b [path]` | `pairs = fs.tree_diff_refs(snap_a, snap_b, path)` $\to$ `∀(a,b): file.diff(a, b)` | `Read(compared_refs)` + flips `tainted_private` if private |
| *`Preset` Edit Tool* / Human Save | `pre = fs.resolve(snap, path)` $\to$ `post = file.splice(pre, ...)` $\to$ `fs.bind(snap, path, pre, post)` | `Read(path)` + `Write(path)` (checked against `wp_scopes.path_prefixes` and `(ReadSet ∪ WriteSet) ∩ WritesSince = ∅`) |
| `rm path` | `fs.rm(snap, path)` *(unbinds path; `File` blob kept intact)* | `Write(path)` |
| `rm_restore path pre_sha` | `fs.rm_restore(snap, path, pre_sha)` *(precondition: `path` absent)* | `Read(path=ABSENT)` + `Write(path)` |
| `mv src dst` | `fs.mv(snap, src, dst)` *(precondition: `dst` absent)* | `Read(src, dst=ABSENT)` + `Write(src, dst)` |
| `mkdir dir` / `rmdir dir` | `fs.mkdir(snap, dir)` / `fs.rmdir(snap, dir)` | `Read(dir)` + `Write(dir)` |
| `cmd_1 \| cmd_2` / `cmd_1 && cmd_2` | Stream projection / atomic batched effect union | Union of constituent `Read` / `Write` sets committed atomically |

- **Forbidden Shell Constructs**: Background `&`, process substitution `<(...)`, arbitrary host execution, and network upload flags fail at parse time with a single-root-cause hint.
- **Optional Loopback RPC `shim/`**: Phase 1 drops multi-language AST rewriting as a security sandbox; [`../shim/`](../shim/README.md) provides optional zero-dependency JSON-RPC helper clients calling the Gateway under a turn-scoped `principal_token`.
