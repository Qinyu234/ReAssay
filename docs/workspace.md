# `Workspace` (Page 1): `Filesystem`-Managed Namespace, Local `Boxfile`, and Nord Reader UI

> **Module Boundary**
> - **Owns**:
>   1. **Backend `Filesystem` Namespace Layer** managing every `Workspace` (`Workplace`): canonical `/` path rules, `Path -> File` snapshot trees (`file.snap_trees`), branches (`file.branches`), **`Filesystem` ISA ($\Sigma_{\text{fs}}$)**, local `Boxfile` (`reassay.box.toml`) toolchain exemptions with incremental `mtime`-preserving mirrors, honest Windows Job Object boundary, and `curl` transport quarantine guards (`QuarantineInbox` workspace).
>   2. **Frontend Page 1 (`Workspace`) & Global Nord Theme**: Eye-friendly **Nord** visual system (**Nord Dark** primary, **Nord Light** optional), Reader-First Logical vs. Visual line bridge, CodeMirror 6 human edits lowered cleanly to `file.splice` + `fs.bind`, `@pierre/diffs` snapshot viewer, `@pierre/trees`, `dockview`, Comments & Symbol References, and Workspace snapshot scrubber.
> - **Delegates To**: [`file.md`](file.md) (bottom pure immutable `File` substrate & effect-typed Bash lowering), [`authority.md`](authority.md) (universal gate, `wp_scopes` / `path_prefixes`, Two-Room taint guard), [`concurrency.md`](concurrency.md) (`(ReadSet ∪ WriteSet)` validation at `Filesystem` commit time & non-blocking probes), [`backtracking.md`](backtracking.md) (Copy-on-Branch snapshots & unified `Snapshot + OTel ES`), [`session.md`](session.md) (Page 2), [`workflow.md`](workflow.md) (Page 3).

---

## 1. `Workspace` Managed by `Filesystem` (`Path -> File` Namespace Layer)

While the bottom kernel stores only immutable content-addressed **`File`** objects ([`file.md`](file.md)), every **`Workspace`** (`Workplace`) is a **versioned `Filesystem` namespace** mapping canonical POSIX paths to `File` references (`blob_sha256`) and directories:

### 1.1 Bijective Canonical Path Boundary
- Every path inside a `Workspace` is a canonical forward-slash relative UTF-8 string (`src/lib.rs`), mounted virtually at `/<workspace_name>`.
- Rejected at parse time: host absolute paths, `.` / `..`, dot-prefixed metadata (`.git/`, `.env`, `.reassay/`), symlinks/junctions, NTFS alternate data streams (`:`), trailing dots/spaces, and Windows reserved device names (`CON`, `NUL`, `AUX`, `PRN`, `COM1..9`, `LPT1..9`).
- `git` operates at workspace lifecycle boundaries via `import_from_git(repo, commit_ish) -> snap_0` and `export_to_git(snap_k, branch_name)` (plus read-only inspection via `Boxfile`).
- Private code workspaces, read-only `Skills` directories (`AGENTS.md` / `SKILL.md` / `skills/*.md`), and the Room-1 `QuarantineInbox` all reuse the exact same `Filesystem`-over-`File` substrate under distinct `Authority` scopes.

### 1.2 `Filesystem` Namespace ISA ($\Sigma_{\text{fs}}$)
`Filesystem` operations manipulate **only** namespace bindings and branch cursors—never raw bytes inside files—making effect footprints (`PathReadSet`, `PathWriteSet`, `path_prefixes`) exact:

| Kernel Instruction | Kind | Signature | Effect & Reversibility |
|---|---|---|---|
| `fs.resolve` | Tree Read | `(snap_id, path) -> blob_ref \| ABSENT` | Records `(path, pre_ref)` in `ReadSet`; flips `tainted_private` if workspace is private. |
| `fs.ls` | Tree Read | `(snap_id, dir_path) -> []Entry` | Records directory manifest digest in `ReadSet`. |
| `fs.tree_diff_refs` | Tree Read | `(snap_a, snap_b, path?) -> [](path, blob_a, blob_b)` | Enumerates changed `File` pairs for `file.diff`. |
| `fs.bind` | Tree Write | `(snap_id, path, expected_pre_blob, new_blob) -> new_snap` | Atomically rebinds `path` to a new `file.splice` output; inverse rebinds `expected_pre_blob` (or unlinks if newly created). |
| `fs.rm` | Tree Write | `(snap_id, path) -> new_snap` | Unbinds `path` into `hidden_trash` while keeping the underlying `File` blob untouched; inverse is `fs.rm_restore`. |
| `fs.rm_restore` | Tree Write | `(snap_id, path, pre_sha256) -> new_snap` | Precondition: `path` is currently `ABSENT`; inverse is `fs.rm`. |
| `fs.mv` | Tree Write | `(snap_id, src, dst) -> new_snap` | Precondition: `dst` is `ABSENT`; inverse is `fs.mv(dst, src)`. |
| `fs.mkdir` / `fs.rmdir` | Tree Write | `(snap_id, dir_path) -> new_snap` | Empty directory create/remove; exact mutual inverses. |
| `fs.checkout_copy` | Branch Op | `(snap_id) -> new_branch` | $O(1)$ immutable Copy-on-Branch fork. |
| `fs.adopt_winner_snap` | Branch Op | `(branch_id, expected_base_snap, candidate_snap)` | Atomic single-winner pointer advance for vertical competition Mode B ([`session.md`](session.md)); **zero merging**. |

---

## 2. Local `Boxfile` (`reassay.box.toml`) Exemptions & Quarantined `curl`

Phase 1 executes all `Boxfile` toolchains **strictly on the local host** under a bounded local semaphore:

### 2.1 Platform Execution & Honest Security Boundary
- **Native Linux Host**: Runs inside `bubblewrap` (`bwrap`) + kernel `OverlayFS` (`metacopy=off,redirect_dir=off`, immutable `lowerdir`, `--unshare-net`).
- **Local Windows Host (Zero WSL2, Zero AppContainer Memory Overhead)**:
  - Uses **Windows Job Objects** (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` + memory ceiling) for deterministic process-tree cleanup and RAM capping at negligible kernel memory cost, paired with sanitized env vars and local proxy rules.
  - **Honest Boundary Statement**: On Windows without WSL2/VM/AppContainer, local `Boxfile` execution guarantees **workspace reversibility, diff auditability, and process-tree cleanup**—not an OS-level hard security sandbox against adversarial binaries.

### 2.2 Incremental `mtime`-Preserving Local Mirror
- Each active workspace branch maintains a persistent local staging directory paired with scratch caches (`target/`, `node_modules/`, `.venv/`, `.lake/build/`).
- Before each `Boxfile` run on `base_snap_id`, ReAssay syncs **only paths whose `blob_sha256` changed**, preserving `mtime` on untouched files so `cargo` / `tsc` / `go` stay incremental.
- On exit `0`:
  - **Read-only probes** (`cargo test`, `pytest`, `tsc --noEmit`): discard staging writes and return single-root-cause diagnostics tagged with `verified_against_snap_id` ([`concurrency.md`](concurrency.md)).
  - **Codegen/formatters** (`rustfmt`, lockfiles): diff modified/deleted paths (excluding `scratch_caches`), hash new blobs into `File`, and commit via `fs.bind` / `fs.rm`.

### 2.3 `reassay.box.toml` Manifest & Three Exemption Classes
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
1. **Class A (`exec_offline`)**: Outbound network disabled; long runs detach onto `YieldedTool`.
2. **Class B (`pkg_registry`)**: Traffic routed strictly through a local `GET`/`HEAD`-only Registry Proxy; install scripts disabled (`--ignore-scripts`); optional `BlockedHuman` gate on manifest changes.
3. **Class C (`git`)**: Read-only inspection runs offline; remote/mutating boundary ops require `BlockedHuman`.

### 2.4 Cautious `curl` Transport Guards (`QuarantineInbox` Workspace)
- Excluded from default `Preset`s (`net_domains = ∅`) and governed by **Two-Room Taint Monotonicity** ([`authority.md`](authority.md)): networked Room-1 grants hold `NONE` on private workspaces and write sanitized captures exclusively into the `QuarantineInbox` workspace.
- Local HTTP proxy enforces dial-time IP pinning (blocking loopback, RFC1918, link-local, metadata CIDRs), zero cross-host redirects, `<= 2 MiB` response cap, HTML script stripping, and Aho-Corasick secret scrubbing.

---

## 3. Global Visual System: Eye-Friendly Nord & Human-Owned UI Discipline

All three screens (`Workspace`, `Session`, `Workflow`) share a pure Web SPA **Nord** visual system (avoiding Tauri/GPUI ecosystem friction):

> **UI Engineering Discipline (Do Not Delegate UI Taste to Downstream Models)**: Even with a complete visual specification, delegating visual layout, spacing rhythm, and interactive polish to downstream coding models produces persistent alignment drift. Visual architecture, Nord token tuning, and layout composition across Pages 1–3 are strictly **human-owned**; downstream models may only wire typed state/RPC plumbing beneath locked MIT UI primitives.

1. **Nord Dark (Primary Default — `Polar Night` + `Snow Storm`)**:
   - `--bg-canvas`: `#2E3440` (`nord0`), `--bg-surface`: `#3B4252` (`nord1`), `--bg-elevated`: `#434C5E` (`nord2`), `--fg-muted-divider`: `#4C566A` (`nord3`), `--fg-primary`: `#D8DEE9` / `#E5E9F0` (`nord4` / `nord5`).
2. **Nord Light (Optional Toggle — `Snow Storm` + `Polar Night`)**:
   - `--bg-canvas`: `#ECEFF4` (`nord6`), `--bg-surface`: `#E5E9F0` (`nord5`), `--bg-elevated`: `#D8DEE9` (`nord4`), `--fg-primary`: `#2E3440` (`nord0`).
3. **Two-Accent Semantic Cap**:
   - `Active / Focus`: **Nord Frost** (`#81A1C1` / `#88C0D0`);
   - `Attention / Gate / Halt`: **Nord Aurora** (`#EBCB8B` amber for `BlockedHuman` / `YieldedTool`, `#BF616A` muted red for `Halted`).
4. **Typography & Chrome Discipline**:
   - Monospace `font-variant-numeric: tabular-nums` for `seq`, HLC stamps, SHA-256 prefixes, logical line numbers, and durations. Border radii `<= 4px`. Bash drawer collapsed by default.

---

## 4. Page 1 (`Workspace` UI): Reader-First Bridge & Human Lowering

Because `Filesystem` (`Workspace` tree) and `File` (content) are cleanly separated, Page 1 maps 1:1 onto the two layers:

- **Logical vs. Visual Line Bridge**:
  - **Logical Line** (`1..N` on `\n` + UTF-8 byte offset bound to `File` blob): Sole coordinate system sent over Gateway contracts.
  - **Visual Line** (soft-wrapped rows & rendered Markdown/HTML block heights): Client-only `LogicalLineSpan <-> VisualDOMBlock` map powering in-place **`Source <-> Rendered`** toggling.
- **Human Gestures Lowered Through Universal `Authority` Gate**:

| Human Gesture | Frontend Component | Internal `Filesystem` + `File` Lowering | Concurrency & Backtracking |
|---|---|---|---|
| **Open / Select / Copy** | CodeMirror 6 | `b = fs.resolve(snap, path)` $\to$ `file.read(b)` | Records `Read(path)` in buffer `ReadSet`. |
| **Type / Paste / Delete** | CodeMirror 6 `ChangeSet` (`fromB, toB, inserted`) | Pure `post = file.splice(pre, ...)` $\to$ `fs.bind(snap, path, pre, post)` | Checked via `(ReadSet ∪ WriteSet) ∩ WritesSince = ∅`; exact reverse `splice`. |
| **Tree Delete / Rename / New** | `@pierre/trees` | `fs.rm` / `fs.mv` / `file.splice(EMPTY_BLOB) + fs.bind` | Soft-delete preserves `File` blob (`fs.rm_restore`); non-overwriting `fs.mv`. |

- **Page 1 Layout**:
  - **Left Rail (`Filesystem` ISA)**: Canonical `/`-path tree (`@pierre/trees`) with instant filter and create/rename/soft-delete.
  - **Center Canvas (`File` ISA)**: Generous Reader-First measure, **`Source <-> Rendered`** toggle, CodeMirror 6 for reading & CJK-safe lightweight edits, dedicated `@pierre/diffs` snapshot comparison mode, optional Bash drawer collapsed by default.
  - **Right Inspector**: Logical-line-anchored **Comments** + **Incoming / Outgoing References** (`path:logical_line`).
  - **Workspace Time-Travel**: Snapshot scrubber over `Snapshot` (`diff(snap_a, snap_b)` + 1-click `fs.checkout_copy(snap_k)`).

### Locked MIT Component Stack (Shared Across Pages 1–3)
| UI Subsystem | Locked MIT Package | Scope & Prohibition |
|---|---|---|
| **Workbench Split & Drawer Shell** | [`dockview`](https://github.com/dockview/dockview) | Owns split panes, tabs, and collapsible Bash drawer. Custom CSS drag splitters forbidden. |
| **Page 1: Path-First File Tree** | [`@pierre/trees`](https://github.com/pierrecomputer/pierre/tree/main/packages/trees) | Keyed by canonical `/` paths (`Filesystem` ISA); virtualized tree and context menus. |
| **Page 1: Reader & Human Editing** | [`codemirror`](https://github.com/codemirror/dev) (CodeMirror 6) | Nord-themed smooth Reader + CJK-safe cursor/delete/paste emitting `ChangeSet -> file.splice + fs.bind`. |
| **Page 1: Snapshot Diff Viewer** | [`@pierre/diffs`](https://github.com/pierrecomputer/pierre/tree/main/packages/diffs) | Dedicated split/stacked snapshot diff comparison and logical-line review portals. |
| **Page 2: Triage, Tree & Stream Lists** | [`@tanstack/react-virtual`](https://github.com/TanStack/virtual) | Fixed-density triage/subagent tree rows and collapsible chat turn rows. |
| **Page 3: Read-Only Graph & Run Table** | [`@xyflow/react`](https://github.com/xyflow/xyflow) + [`d3-dag`](https://github.com/erikbrinkman/d3-dag) + [`@tanstack/react-table`](https://github.com/TanStack/table) | Deterministic `sugiyama` layout (`nodesDraggable={false}`), run table, and Langfuse OTLP deep links. |
| **Command Palette, Selectors & Icons** | [`cmdk`](https://github.com/pacocoursey/cmdk) + [`@radix-ui/primitives`](https://github.com/radix-ui/primitives) + [`@vscode/codicons`](https://github.com/microsoft/vscode-codicons) | Powers `/compact`, `Preset`, and `(provider * model * thinking_effort)` pickers; `@vscode/codicons` only. |
