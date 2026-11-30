# `Filesystem`: Partitioned CAS Storage, Kernel ISA, and Local `Boxfile`

> **Module Boundary**
> - **Owns**: Partitioned content-addressed `Filesystem` storage (`file.blobs`, `file.snap_trees`, `file.tx_log`), curated model-agnostic Bash/kernel ISA (`cat`, `ls`, `grep`, `diff`, `splice`, `rm`, `rm_restore`, `mv`, `mkdir`, `rmdir`), closed read/batch combinators, local `Boxfile` (`reassay.box.toml`) toolchain exemptions with incremental `mtime`-preserving mirrors, honest Windows Job Object boundary, and `curl` transport quarantine guards.
> - **Excludes (By Design)**: Model-facing file-editing tool syntaxes (`sed`, Claude `str_replace`, Codex `apply_patch`, or harness-specific edit contracts for DeepSeek/Qwen/Kimi/GLM/Hunyuan). Every model-specific edit tool lives in **`Preset`** ([`tape.md`](tape.md)) and lowers deterministically onto the single kernel primitive `splice`.
> - **Delegates To**: [`authority.md`](authority.md) (universal instruction permission gate, path-prefix isolation, Two-Room taint guard), [`concurrency.md`](concurrency.md) (`(ReadSet ∪ WriteSet)` validation & non-blocking probe verification), [`backtracking.md`](backtracking.md) (Copy-on-Branch snapshots, inverse ledger, and unified `Snapshot + OTel ES` interface), [`workspace.md`](workspace.md) (human CodeMirror 6 edits lowered directly to `splice`/`rm`), [`schema_and_contracts.md`](schema_and_contracts.md) (exact PostgreSQL DDL and JSON-RPC contracts).

---

## 1. Partitioned `Filesystem` Region & Write-Once Immutable Storage

`Filesystem` is a **strictly partitioned, content-addressed storage region** backed by PostgreSQL rather than an ambient host directory:

### 1.1 Bijective Canonical Path Boundary
- Every path is a canonical forward-slash relative UTF-8 string (`src/lib.rs`), mounted virtually at `/<workspace_name>`.
- Rejected at parse time: host absolute paths, `.` / `..`, dot-prefixed metadata (`.git/`, `.env`, `.reassay/`), symlinks/junctions, NTFS alternate data streams (`:`), trailing dots/spaces, and Windows reserved device names (`CON`, `NUL`, `AUX`, `PRN`, `COM1..9`, `LPT1..9`). Every valid path maps 1:1 across Linux and Windows.
- `git` operates at region boundaries via `import_from_git(repo, commit_ish) -> snap_0` and `export_to_git(snap_k, branch_name)` (plus read-only inspection via `Boxfile`).

### 1.2 Write-Once Immutable `zstd` Blobs (Phase 1)
- Each content-addressed entry `file.blobs(blob_sha256 PK, raw_size, payload_zstd, created_hlc)` is **write-once immutable**, compressed at fixed `zstd` level 3 upon insert.
- Because blobs never mutate in place, foreground `cat` / `diff` / `grep` reads require **zero row locks and zero `last_accessed` write amplification** (multi-stage hot/cold dictionary tiering is deferred as an optional future optimization).
- External modules interact strictly through immutable **`Snapshot`** primitives: `checkout_copy(snap_id)`, `diff(snap_a, snap_b)`, `commit(base_snap_id, read_set, ops[])`, and `adopt_winner_snap(branch_id, candidate_snap_id)`. *(There is intentionally NO multi-branch merge primitive; see [`session.md`](session.md).)*

---

## 2. Closed Kernel ISA (Model-Agnostic Storage Primitives)

Every instruction in the closed kernel set $\Sigma_{\text{file}}$ has exact `ReadSet`/`WriteSet` semantics and closed algebraic reversibility. **`sed` is deliberately excluded from $\Sigma_{\text{file}}$** because text-edit surface syntax is model/harness-dependent and belongs strictly to `Preset` adapters ([`tape.md`](tape.md)).

| Kernel Instruction | Kind | Kernel Coordinates / Arguments | Concurrency Footprint | Reversibility Kernel |
|---|---|---|---|---|
| `cat` | Read | `path, start_line?, end_line?, base_snap_id` | Adds `(path, blob_sha256)` (or `ABSENT` marker) to `ReadSet` | Pure read |
| `ls` | Read | `dir_path, base_snap_id` | Adds directory manifest digest to `ReadSet` | Pure read |
| `grep` | Read | `dir_path, re2_pattern (<=256B), limit?, base_snap_id` | Linear-time RE2 (zero backtracking); adds scanned digests to `ReadSet` | Pure read |
| `diff` | Read | `snap_a, snap_b, path?` | Adds compared snapshot digests to `ReadSet` | Pure read |
| `splice` | Write | `path, byte_off, drop_len, ins_bytes, base_snap_id` | Adds `path` to `WriteSet` (and pre-image digest to `ReadSet`) | Exact reverse `splice` (or `unlink` if newly created) |
| `rm` | Write | `path, base_snap_id` | Adds `path` to `WriteSet` | Soft-delete keeping `pre_sha256` blob; inverse is `rm_restore` |
| `rm_restore` | Write | `path, pre_sha256, base_snap_id` | Precondition: `path` absent; adds `path` to `WriteSet` | Inverse is `rm(path)` |
| `mv` | Write | `src, dst, base_snap_id` | Precondition: `dst` absent; adds `{src, dst}` to `WriteSet` | Inverse is `mv(dst, src)` |
| `mkdir` | Write | `dir_path, base_snap_id` | Precondition: `dir_path` absent; adds `dir_path` to `WriteSet` | Inverse is `rmdir(dir_path)` |
| `rmdir` | Write | `dir_path, base_snap_id` | Precondition: dir empty; adds `dir_path` to `WriteSet` | Inverse is `mkdir(dir_path)` |

### Closed Combinator Lowering (`bash`)
An in-process POSIX parser accepts a **closed read & batch combinator grammar** and lowers statements into $\Sigma_{\text{file}}$:
- Read aliases (`head`, `tail`, `nl`, `wc`, `rg`, `find`) lower to `cat` / `grep` / `ls` + in-memory stream projection.
- Simple whole-file write sugar (`echo ... > p`, `cp a b`, `touch p`) lowers deterministically to kernel `splice`.
- Bounded stream pipes `cmd_1 | cmd_2` (read-only projection) and short-circuit `cmd_1 && cmd_2` (compiled into one atomic `ops[]` batch).
- Forbidden constructs (background `&`, `<(...)`, arbitrary host exec, network upload flags) fail at parse time with a single-root-cause hint.

### Kernel `splice` Contract (Target for Both Human UI and All `Preset` Edit Adapters)
$$\text{splice}(p,\; \text{byte\_off},\; \text{drop\_len},\; \text{ins\_bytes},\; \text{pre\_sha256},\; \text{post\_sha256})$$
- **Zero Heuristics in Kernel**: All fuzzy matching is forbidden. Any `Preset` edit adapter (e.g., Claude `str_replace`, Codex `apply_patch`, or domestic-model harness adapters) and human CodeMirror 6 `ChangeSet`s must lower deterministically to non-overlapping kernel `splice[]` operations against `base_snap_id`, preserving original `LF`/`CRLF` line endings unless explicitly transformed.

---

## 3. Declarative `Boxfile` (`reassay.box.toml`) & Local Execution Exemptions

Phase 1 executes all `Boxfile` exemptions **strictly on the local host** under a bounded local concurrency semaphore:

### 3.1 Platform Execution & Honest Security Boundary
- **Native Linux Host**: Runs inside `bubblewrap` (`bwrap`) + kernel `OverlayFS` (`metacopy=off,redirect_dir=off`, immutable `lowerdir`, `--unshare-net`).
- **Local Windows Host (Zero WSL2, Zero AppContainer Memory Overhead)**:
  - Uses **Windows Job Objects** (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` + memory ceiling) to guarantee clean process-tree teardown and runaway-RAM protection at negligible kernel memory overhead.
  - Runs with sanitized environment variables, restricted working directory, and local outbound proxy rules where applicable.
  - **Honest Boundary Statement**: On Windows without WSL2/VM/AppContainer, local `Boxfile` execution guarantees **workspace reversibility, exact diff auditability, and process-tree cleanup**—not an OS-level hard security sandbox against adversarial binaries.

### 3.2 Incremental `mtime`-Preserving Local Mirror
- Each active workspace branch maintains a persistent local staging directory paired with scratch caches (`target/`, `node_modules/`, `.venv/`, `.lake/build/`).
- Before each `Boxfile` run on `base_snap_id`, ReAssay diffs the staging manifest against `base_snap_id` and writes **only paths whose `blob_sha256` changed**, preserving `mtime` on untouched files to prevent full rebuilds.
- After exit `0`:
  - **Read-only probes** (`cargo test`, `pytest`, `tsc --noEmit`): discard staging writes and return single-root-cause filtered diagnostics tagged with `verified_against_snap_id` (see [`concurrency.md`](concurrency.md)).
  - **Codegen/formatters** (`rustfmt`, lockfile updates): diff modified/deleted paths (excluding `scratch_caches`) and commit them as standard kernel `splice`/`rm` operations.

### 3.3 `reassay.box.toml` Manifest & Three Exemption Classes
```toml
[environment]
toolchains = ["rust@1.85", "python@3.13", "uv@0.6", "node@24", "git@2.47"]
setup = ["cargo fetch --locked", "uv sync --frozen --no-install-project"]

[mounts]
scratch_caches = ["target", "node_modules", ".venv", ".gradle", ".lake/build"]

[exemptions.exec_offline]
allow = [
  "cargo check", "cargo build", "cargo test", "cargo clippy", "rustfmt",
  "pytest", "python -m unittest",
  "tsc --noEmit", "npm test",
  "go build ./...", "go test ./...",
  "javac", "lean", "lake build"
]

[exemptions.pkg_registry]
registries = ["crates.io", "static.crates.io", "pypi.org", "files.pythonhosted.org", "registry.npmjs.org", "proxy.golang.org"]
allow = ["cargo add", "cargo generate-lockfile", "uv add", "uv lock", "npm install --ignore-scripts", "go get"]
human_gate_on_manifest_change = true

[exemptions.git]
readonly = ["git status", "git log", "git show", "git blame", "git diff"]
boundary_human_gated = ["git fetch", "git push", "git export"]
```
1. **Class A (`exec_offline`)**: Outbound network disabled. Long runs detach cleanly onto `YieldedTool`.
2. **Class B (`pkg_registry`)**: Traffic routed strictly through a local `GET`/`HEAD`-only Registry Proxy to listed hosts; install scripts disabled (`--ignore-scripts`); optional `BlockedHuman` gate on manifest changes.
3. **Class C (`git`)**: Read-only inspection runs offline against `.git`; boundary/remote mutations require `BlockedHuman` approval.

---

## 4. Cautious `curl` Transport Guards & Optional `shim/` Role

1. **Quarantined `curl` (Never Default-Enabled)**:
   - Even `GET`/`HEAD` can exfiltrate private data via URL paths, query strings, or DNS labels. `curl` is excluded from default `Preset`s (`net_domains = ∅`) and governed by **Two-Room Taint Monotonicity** ([`authority.md`](authority.md)).
   - Transport enforcement at the local HTTP proxy: dial-time IP pinning (rejecting loopback, RFC1918, link-local, and cloud metadata CIDRs), zero cross-host redirects, `<= 2 MiB` response cap, HTML script stripping, and Aho-Corasick secret scrubbing.
2. **Optional Loopback RPC `shim/` (Not a Security Sandbox)**:
   - Phase 1 drops multi-language AST rewriting as a security mechanism. The lightweight modules in [`../shim/`](../shim/README.md) serve solely as optional loopback JSON-RPC helper clients under an active turn-scoped `principal_token`.
