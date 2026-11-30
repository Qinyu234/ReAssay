# Backend Module: `Filesystem` Region, Lifecycle, and Model Bash Surface

> **Module Boundary**
> - **Owns**: Partitioned `Filesystem` storage region, hot-to-archival data lifecycle, curated model Bash base instructions, Bash combinator grammar, and 5-language `reassay_shim` local script mediation.
> - **Delegates To**: [`environment_and_exemptions.md`](environment_and_exemptions.md) (`Boxfile` local toolchain exemptions & quarantined `curl`), [`../systems/authority.md`](../systems/authority.md) (universal instruction permission gate), [`../systems/concurrency.md`](../systems/concurrency.md) (`ReadSet`/`WriteSet` validation & blob lock rules), [`../systems/backtracking.md`](../systems/backtracking.md) (`forward/backward` inverse ledger & snapshot branching), [`../frontend/interaction_and_session.md`](../frontend/interaction_and_session.md) (human cursor, delete, copy-paste, and Reader-First surface).

---

## 1. Dedicated `Filesystem` Region & Data Lifecycle

`Filesystem` is not an ambient view over the host OS disk. It is a **strictly partitioned, content-addressed storage region** managed by PostgreSQL (`file.snap_trees`, `file.tx_log`, `file.blobs`) with an explicit five-stage lifecycle:

### 1.1 Bijective Partition Boundary
- Every path inside a `Filesystem` region is a canonical forward-slash relative string (`src/lib.rs`), mounted virtually for models at `/<workplace_name>`.
- Absolute host paths, `.` / `..`, dot-prefixed metadata (`.git/`, `.env`, `.reassay/`), symlinks/junctions, NTFS alternate data streams (`:`), trailing dots/spaces, and Windows reserved device names (`CON`, `NUL`, `AUX`, `PRN`, `COM1..9`, `LPT1..9`) are rejected at parse time. Every valid path maps 1:1 to a single logical entry across both Linux and Windows local hosts.
- `git` never runs inside the region; it operates strictly at lifecycle boundaries via `import_from_git(repo, commit_ish) -> snap_0` and `export_to_git(snap_k, branch_name)`.

### 1.2 Five-Stage Region Lifecycle (`zstd` Hot/Cold Tiering)
Each content-addressed blob `file.blobs(blob_sha256 PK, raw_size, tier, dict_base_hash, payload_zstd, last_accessed_hlc)` transitions automatically by HLC age (`now_hlc - last_accessed_hlc`):

| Lifecycle Stage | Age Window | Physical Representation | Transition Rule |
|---|---|---|---|
| **1. `hot` (Active)** | `< 24h` | `zstd` level 1 standalone frame | Default birth state for new writes; sub-millisecond read latency. |
| **2. `day` (Warm)** | `1–7d` | `zstd` level 3 standalone frame | Swept asynchronously by background tier worker (`SKIP LOCKED`). |
| **3. `week` (Cool)** | `1–4w` | `zstd` level 9 single-hop dictionary patch | `ZSTD_compress_usingDict` anchored to nearest keyframe blob of the same file. |
| **4. `month` (Cold)** | `1–12m` | `zstd` level 15 single-hop dictionary patch | High-ratio archival delta without multi-hop chain amplification. |
| **5. `year` (Deep Archive)** | `> 1y` | `zstd` level 19 single-hop dictionary patch | Long-term frozen lineage storage; **re-heats to `hot`** automatically on any `cat` or `checkout_copy`. |

External callers never touch `blobs` or `tx_log` directly; the module exports only three snapshot primitives: `checkout_copy(snap_id)`, `diff(snap_a, snap_b)`, and `commit(base_snap_id, read_set, ops[])`.

---

## 2. How Models Communicate: Curated Bash Base Instructions + Combinator Grammar

Models interact with `Filesystem` through **POSIX Bash semantics** (avoiding model accuracy collapse on Windows `pwsh` and process-spawn jitter on MSYS2 `winbash`), structured in three explicit steps:

### 2.1 Step 1 — Select Minimal Base Instructions & Tag Policies
Only instructions with closed reversibility and exact `ReadSet`/`WriteSet` footprints enter the base instruction set $\Sigma_{\text{file}}$:

| Base Instruction | Category | Arguments | Concurrency Policy | Reversibility Policy |
|---|---|---|---|---|
| `cat` | Read Probe | `path, start_line?, end_line?, base_snap_id` | Records `(path, blob_sha256)` in `ReadSet` | Pure read (no mutation) |
| `ls` | Read Probe | `dir_path, base_snap_id` | Records dir manifest digest in `ReadSet` | Pure read (no mutation) |
| `grep` | Read Probe | `dir_path, pattern, limit?, base_snap_id` | Linear-time RE2 (`<= 256B`); records scanned digests in `ReadSet` | Pure read (no mutation) |
| `diff` | Read Probe | `snap_a, snap_b, path?` | Records compared snapshot digests in `ReadSet` | Pure read (no mutation) |
| `sed` | Mutation | `path, start_line, end_line, new_text, base_snap_id` | Checks `ReadSet`; records `path` in `WriteSet` | Byte/line-window splice; inverse is reverse `sed` (or `unlink` if newly created) |
| `rm` | Mutation | `path, base_snap_id` | Records `path` in `WriteSet` | Soft-removes entry while keeping `pre_sha256` blob; inverse is `rm_restore` |
| `rm_restore` | Mutation | `path, pre_sha256, base_snap_id` | Precondition: `path` absent; records `path` in `WriteSet` | Inverse is `rm(path)` |
| `mv` | Mutation | `src, dst, base_snap_id` | Precondition: `dst` absent; records `{src, dst}` in `WriteSet` | Inverse is `mv(dst, src)` |
| `mkdir` | Mutation | `dir_path, base_snap_id` | Records `dir_path` in `WriteSet` | Inverse is `rmdir(dir_path)` |
| `rmdir` | Mutation | `dir_path, base_snap_id` | Precondition: dir empty; records `dir_path` in `WriteSet` | Inverse is `mkdir(dir_path)` |

*(Note: External HTTP `curl`, `git`, compilers, and package managers are intentionally excluded from $\Sigma_{\text{file}}$ and governed separately by [`environment_and_exemptions.md`](environment_and_exemptions.md).)*

### 2.2 Step 2 — Provide Minimal Combinator Syntax (`bash` Lowering)
To let models compose base instructions naturally without opening a Turing-complete shell escape, an in-process POSIX parser accepts a **closed combinator grammar** and lowers every statement into $\Sigma_{\text{file}}$:
- **Projection & Slicing Aliases**: `head`, `tail`, `nl`, `wc` lower to `cat` + in-memory line/byte counting; `rg` and `find` lower to `grep` / `ls`.
- **Write Sugar**: `echo ... > p`, `echo ... >> p`, `cp a b`, `touch p`, and `sed -i` lower deterministically to `sed` (after reading target pre-image into `ReadSet` when appending/copying).
- **Bounded Combinators**:
  - In-memory pipes `cmd_1 | cmd_2` (bounded buffer, pure stream filtering over `cat`/`grep`/`ls` outputs);
  - Short-circuit sequencing `cmd_1 && cmd_2` (compiled into a single atomic `ops[]` batch committed together or aborted together).
- Forbidden constructs (background `&`, subshell process substitution `<(...)`, arbitrary binary execution, network upload flags) fail at parse time with a single-root-cause rewrite hint.

### 2.3 Step 3 — Five-Language `reassay_shim` & Local-Only Execution
1. **Registered Local Script Languages (`Rust, Python 3, Java, TypeScript, Go`)**:
   - Pre-compile AST rewriting redirects standard filesystem/process/HTTP imports to [`shim/`](../../shim/README.md) (`reassay_shim`), rejecting `unsafe`, `syscall`, `ctypes`, `cffi`, and `jni`, and reverse-mapping compiler diagnostics to original user `(path, logical_line, utf8_col)` spans.
   - C/C++ is excluded from local registration.
2. **Local-Only Execution Scope (Zero Cloud / Zero WSL2 Complexity)**:
   - To keep implementation simple and deterministic, Phase 1 restricts all execution strictly to the **local host** (accepting slower bounded/serialized local concurrency as a clean engineering tradeoff; remote cloud execution is deferred to [`../open/workflow_and_experiment.md`](../open/workflow_and_experiment.md)).
   - Virtual `bash` runs in-process against local PostgreSQL/CAS, and registered 5-language scripts execute natively on the local host (including Windows via `Windows Shim` without WSL2) over loopback JSON-RPC (`REASSAY_BRIDGE_ADDR`).
