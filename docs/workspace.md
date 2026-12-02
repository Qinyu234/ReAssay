# `workspace` (Page 1): Multi-Folder Reader-First Surface, Local `Boxfile`, and Nord UI

> **Module Boundary**
> - **Owns**:
>   1. **Multi-Folder Project Scope & Discovery**: Selecting one or more folder roots (`meta_workspace_roots`), canonical `/` path rules (`<root_alias>/<canonical_rel_path>`), `.gitignore`-aware discovery scope (**distinct from `authority` permission**), native project instruction discovery (`AGENTS.md`, `AGENTS.override.md`, `CLAUDE.md`, `GEMINI.md`), non-Git fallback scope, and `git` lifecycle boundary import/export.
>   2. **Local `Boxfile` (`reassay.box.toml`) Toolchain Exemptions & Quarantined `curl`**: Per-slot leased staging mirrors with shared build caches, monotonic `mtime` bump on restore, strict `lstat` no-symlink-follow diffing, zero-overhead **Windows Job Objects** (no WSL2 / no AppContainer overhead), Linux `bwrap + OverlayFS`, and `QuarantineInbox` SSRF-hardened transport guards.
>   3. **Global Eye-Friendly Nord Visual System & Page 1 (`Workspace`) UI**: Deliberately lightweight, **reader-first** desktop-like surface (not a VS Code / full IDE clone), Logical vs. Visual line bridge, CodeMirror 6 human edits lowered to `file.line_replace` (`file.splice`) + `fs.bind`, `@pierre/diffs`, `@pierre/trees`, `dockview`, Comments & References, snapshot scrubber, and **Human-Owned UI Discipline**.
> - **Delegates To**: [`filesystem.md`](filesystem.md) (bottom pure `File` CAS ISA & upper `Filesystem` Merkle namespace ISA), [`execution_history.md`](execution_history.md) (snapshot reconstruction & minimal compensation records), [`authority.md`](authority.md) (universal compiled-effect gate, `wp_scopes` / `path_prefixes`, Two-Room taint & external app exemptions), [`concurrency.md`](concurrency.md) (typed `(ReadSet ∪ WriteSet)` validation & non-blocking probes), [`trace.md`](trace.md) (workspace event linkage), [`context.md`](context.md) (Page 2 `Session`), [`workflow.md`](workflow.md) (Page 3 `Workflow / Trace`).

---

## 1. Multi-Folder Project Scope, Canonical Paths & Discovery Rules

`workspace` is a lightweight, reader-first working surface over one or more folders (and selected external app/software surfaces authorized via [`authority.md`](authority.md) §4.1) managed by the [`filesystem`](filesystem.md) layer without introducing a second filesystem model:

### 1.1 Multi-Root Scope, `.gitignore` & Native Project Instructions
- **Multi-Folder Roots (`meta_workspace_roots`)**: A workspace may bind one or more host folders, each assigned a unique `root_alias` (e.g., `repo`, `shared-lib`). Every canonical path is addressed unambiguously as `<root_alias>/<canonical_rel_path>` (eliminating path collisions across roots while preserving native directory trees).
- **Automatic `.gitignore` Discovery (Not Permission)**: Read `.gitignore` automatically. Tracked files and unignored new files enter the default discovery/snapshot scope; ignored untracked files are excluded unless explicitly selected. **Ignore rules define discovery scope only—never authorization.** [`authority`](authority.md) decides what any actor may access.
- **Project-Native Instruction Discovery**: Discover `AGENTS.md`, `AGENTS.override.md`, `CLAUDE.md`, and `GEMINI.md` hierarchically from root to subdirectory, retaining each file's exact path and scope without translating formats or importing private user-level context by default.
- **Git Lifecycle Boundary**: `git` staging and commits remain explicit user actions. Workspace snapshots interface with repositories via `import_from_git(repo, commit_ish) -> snap_0` and `export_to_git(snap_k, branch_name)` (plus read-only inspection via `Boxfile`). Non-Git folders require an explicit fallback discovery scope.

### 1.2 Bijective Canonical Path Boundary
- Every path inside a `Workspace` is a canonical forward-slash relative UTF-8 string (`<root_alias>/src/lib.rs`).
- Rejected at parse time: host absolute paths, `.` / `..`, dot-prefixed metadata (`.git/`, `.env`, `.reassay/`), symlinks/junctions, NTFS alternate data streams (`:`), trailing dots/spaces, and Windows reserved device names (`CON`, `NUL`, `AUX`, `PRN`, `COM1..9`, `LPT1..9`).
- Private code workspaces, read-only `Skills` directories (`AGENTS.md` / `SKILL.md` / `skills/*.md`), and the Room-1 `QuarantineInbox` all reuse the exact same `Filesystem`-over-`File` substrate under distinct `authority` scopes (with Bell-LaPadula No-Write-Down preventing tainted sessions from writing into non-private workspaces).

---

## 2. Local `Boxfile` (`reassay.box.toml`) Exemptions & Quarantined `curl`

Phase 1–2 executes all `Boxfile` toolchains **strictly on the local host** under a bounded local concurrency semaphore:

### 2.1 Platform Execution & Honest Security Boundary
- **Native Linux Host**: Runs inside `bubblewrap` (`bwrap`) + kernel `OverlayFS` (`metacopy=off,redirect_dir=off`, immutable `lowerdir`, `--unshare-net` for real kernel offline isolation).
- **Local Windows Host (Zero WSL2, Zero AppContainer Memory Overhead)**:
  - Uses **Windows Job Objects** (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` + memory ceiling) for deterministic process-tree cleanup and RAM capping at negligible kernel memory cost, paired with sanitized env vars (zero API keys or DB tokens).
  - **Honest Security Boundary Statement**: On Windows without WSL2/VM/AppContainer/WFP, local `Boxfile` execution guarantees **workspace reversibility, diff auditability, RAM capping, and clean process-tree teardown**—it does **NOT** enforce OS-level outbound network blocking or host filesystem sandboxing against adversarial binaries. Real offline socket blocking requires Linux `bwrap --unshare-net` (or future Windows WFP/AppContainer).

### 2.2 Per-Slot Leased Staging Mirrors, Shared Caches, `mtime` Safety & Symlink Guard
- **Per-Slot Exclusive Staging Lease (Zero Concurrent Probe Races)**: Each concurrent worker slot leases its own exclusive staging directory (`staging/slot_<k>`)—never sharing one mutable staging directory across async `YieldedTool` probes and active edits/halt reverts.
- **Shared Build Caches (Preventing Disk Explosion)**: Rather than duplicating multi-GB `target/` or `node_modules/` directories per branch, staging slots point build caches (`CARGO_TARGET_DIR`, `UV_CACHE_DIR`, `GOMODCACHE`, `PNPM_STORE_DIR`) at a shared scratch cache directory excluded from snapshots.
- **Incremental Sync With Monotonic `mtime` Bump**: Before each `Boxfile` run on `base_snap_id`, ReAssay syncs **only paths whose `blob_sha256` changed**—keeping `mtime` untouched on unchanged files for incremental builds, while setting `mtime = max(now, prev_mtime + 1s)` on **any modified or rolled-back path** so `cargo`/`tsc`/`make` never skip recompilation and produce stale-binary false `PASS` results after a revert.
- **Strict `lstat` Diffing (No Symlink/Junction Exfil)**: On exit `0`:
  - **Read-only probes** (`cargo test`, `pytest`, `tsc --noEmit`, `go test`): discard staging writes and return single-root-cause diagnostics tagged with `verified_against_snap_id` ([`concurrency.md`](concurrency.md)).
  - **Codegen/formatters** (`rustfmt`, lockfiles): walk staging using strict **`lstat` (never following symlinks or NTFS junctions)**, reject any newly created symlink/reparse point, exclude `scratch_caches`, hash new regular files into on-disk CAS `file_blobs`, and commit via `fs.bind` / `fs.rm`.

### 2.3 `reassay.box.toml` Manifest & Three Exemption Classes
```toml
[environment]
toolchains = ["rust@1.85", "python@3.13", "uv@0.6", "node@24", "go@1.24", "git@2.47"]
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
1. **Class A (`exec_offline`)**: Enforces kernel `--unshare-net` on Linux (`bwrap`); on Windows relies on sanitized proxy env + honest non-adversarial boundary (see §2.1). Long runs detach onto `YieldedTool`.
2. **Class B (`pkg_registry`)**: Traffic routed strictly through a local `GET`/`HEAD`-only Registry Proxy with install scripts disabled (`--ignore-scripts`). Because GET paths against registries (e.g., `proxy.golang.org`) could carry crafted names as an exfil side-channel, `pkg_registry` is **forbidden in `tainted_private` sessions** unless a human explicitly approves the requested package names at `BlockedHuman`.
3. **Class C (`git`)**: Read-only inspection runs locally; remote/mutating boundary ops (`git fetch`, `git push`, `git export`) require `BlockedHuman`.

### 2.4 Cautious `curl` Transport Guards (`QuarantineInbox` Workspace)
- Excluded from default `Preset`s (`net_domains = ∅`) and governed strictly by **Two-Room Taint Monotonicity** ([`authority.md`](authority.md)): networked Room-1 grants hold `NONE` on private workspaces and write sanitized captures exclusively into the `QuarantineInbox` workspace. *(Note: registered model endpoints and browser/external app connectors use separate typed exemptions `allowed_endpoints` / `allowed_apps`, not raw `curl`.)*
- Local HTTP proxy enforces:
  - **Ports `80` and `443` only**;
  - **Dial-time IP pinning** rejecting all non-global IPv4 and IPv6 ranges (`127.0.0.0/8`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `169.254.0.0/16`, `100.64.0.0/10`, `0.0.0.0/8`, `::1/128`, `::ffff:0:0/96`, `fc00::/7`, `fe80::/10`);
  - Zero cross-host redirects, `<= 2 MiB` response cap, HTML script stripping, and exact secret-string redaction.

---

## 3. Global Visual System: Eye-Friendly Nord & Human-Owned UI Discipline

All three screens (`Workspace`, `Session`, `Workflow / Trace`) share a lightweight pure Web SPA **Nord** visual system (avoiding >1 GB Electron bloat, Tauri/GPUI ecosystem friction, and Codex-style view flashing on file-path switches):

> **UI Engineering Discipline (Do Not Delegate UI Taste to Downstream Models)**: Even with a complete visual specification, delegating visual layout, spacing rhythm, and interactive polish to downstream coding models produces persistent alignment drift. Visual architecture, Nord token tuning, and layout composition across Pages 1–3 are strictly **human-owned**; downstream models may only wire typed state/RPC plumbing beneath locked MIT UI primitives.

1. **Nord Dark (Primary Default — `Polar Night` + `Snow Storm`)**:
   - `--bg-canvas`: `#2E3440` (`nord0`), `--bg-surface`: `#3B4252` (`nord1`), `--bg-elevated`: `#434C5E` (`nord2`), `--fg-muted-divider`: `#4C566A` (`nord3`), `--fg-primary`: `#D8DEE9` / `#E5E9F0` (`nord4` / `nord5`).
2. **Nord Light (Optional Toggle — `Snow Storm` + `Polar Night`)**:
   - `--bg-canvas`: `#ECEFF4` (`nord6`), `--bg-surface`: `#E5E9F0` (`nord5`), `--bg-elevated`: `#D8DEE9` (`nord4`), `--fg-primary`: `#2E3440` (`nord0`).
3. **Two-Accent Semantic Cap**:
   - `Active / Focus`: **Nord Frost** (`#81A1C1` / `#88C0D0`);
   - `Attention / Gate / Halt`: **Nord Aurora** (`#EBCB8B` amber for `BlockedHuman` / `YieldedTool`, `#BF616A` muted red for `Halted`).
4. **Typography & Chrome Discipline**:
   - Monospace `font-variant-numeric: tabular-nums` for `seq`, HLC stamps, SHA-256 prefixes, logical line numbers, and durations. Border radii `<= 4px`. Terminal / Bash drawer collapsed by default.

---

## 4. Page 1 (`Workspace` UI): Reader-First Bridge & Human Lowering

`Workspace` is **reader-first** (open, navigate, inspect, review—never chasing full IDE / VS Code feature parity) and maps 1:1 onto the separated `Filesystem` and `File` layers:

- **Logical vs. Visual Line Bridge**:
  - **Logical Line** (`1..N` on `\n` + UTF-8 byte offset bound to `File` blob): Sole coordinate system sent over Gateway contracts.
  - **Visual Line** (soft-wrapped rows & rendered Markdown/HTML block heights): Client-only `LogicalLineSpan <-> VisualDOMBlock` map powering smooth in-place **`Source <-> Rendered`** toggling.
- **Human Gestures Lowered Through Universal `authority` Gate**:

| Human Gesture | Frontend Component | Internal `Filesystem` + `File` Lowering | Concurrency & `execution_history` |
|---|---|---|---|
| **Open / Select / Copy** | CodeMirror 6 | `b = fs.resolve(snap, path)` $\to$ `file.read(b)` | Records `ContentRead(path)` in buffer `ReadSet`. |
| **Type / Paste / Delete** | CodeMirror 6 `ChangeSet` (`fromB, toB, inserted`) | Subsumed by logical-line replacement (`file.line_replace` over `file.splice`) $\to$ `fs.bind(snap, path, pre, post)` | Checked via typed `(ReadSet ∪ WriteSet) ∩ WritesSince = ∅`; compensated in $O(1)$ byte-exact form via `comp.rebind_path(path, pre_blob_sha256, pre_exec_bit)`. |
| **Tree Delete / Rename / New** | `@pierre/trees` | `fs.rm` / `fs.mv` / `file.line_replace(EMPTY_BLOB) + fs.bind` | Soft-delete preserves on-disk `File` blob; compensated uniformly via `comp.rebind_path` / `comp.set_dir` (no bespoke `fs.rm_restore` twin required). |

- **Page 1 Layout**:
  - **Left Rail (`Filesystem` ISA)**: Multi-folder canonical `/`-path tree (`@pierre/trees`) with instant filter and create/rename/soft-delete.
  - **Center Canvas (`File` ISA)**: Generous reader-first measure, smooth **`Source <-> Rendered`** toggle, CodeMirror 6 for reading & CJK-safe lightweight edits, dedicated `@pierre/diffs` snapshot comparison mode, optional Bash drawer collapsed by default.
  - **Right Inspector**: Logical-line-anchored **Comments** + **Incoming / Outgoing References** (`path:logical_line`).
  - **Workspace Time-Travel**: Snapshot scrubber over [`execution_history`](execution_history.md) (`eh.range_diff(snap_a, snap_b)` + 1-click `eh.fork(snap_k)`).

### Locked MIT Component Stack (Shared Across Pages 1–3)
| UI Subsystem | Locked MIT Package | Scope & Prohibition |
|---|---|---|
| **Workbench Split & Drawer Shell** | [`dockview`](https://github.com/dockview/dockview) | Owns split panes, tabs, and collapsible Bash drawer. Custom CSS drag splitters forbidden. |
| **Page 1: Path-First File Tree** | [`@pierre/trees`](https://github.com/pierrecomputer/pierre/tree/main/packages/trees) | Keyed by canonical `/` paths (`Filesystem` ISA); virtualized tree and context menus. |
| **Page 1: Reader & Human Editing** | [`codemirror`](https://github.com/codemirror/dev) (CodeMirror 6) | Nord-themed smooth Reader + CJK-safe cursor/delete/paste emitting `ChangeSet -> file.line_replace / file.splice + fs.bind`. |
| **Page 1: Snapshot Diff Viewer** | [`@pierre/diffs`](https://github.com/pierrecomputer/pierre/tree/main/packages/diffs) | Dedicated split/stacked snapshot diff comparison and logical-line review portals. |
| **Page 2: Triage, Tree & Stream Lists** | [`@tanstack/react-virtual`](https://github.com/TanStack/virtual) | Fixed-density triage/subagent tree rows and collapsible chat turn rows. |
| **Page 3: Read-Only Graph & Run Table** | [`@xyflow/react`](https://github.com/xyflow/xyflow) + [`d3-dag`](https://github.com/erikbrinkman/d3-dag) + [`@tanstack/react-table`](https://github.com/TanStack/table) | Deterministic `sugiyama` layout (`nodesDraggable={false}`) and run table directly over local SQLite `trace_span_*`. |
| **Command Palette, Selectors & Icons** | [`cmdk`](https://github.com/pacocoursey/cmdk) + [`@radix-ui/primitives`](https://github.com/radix-ui/primitives) + [`@vscode/codicons`](https://github.com/microsoft/vscode-codicons) | Powers `/compact`, `Preset`, and `(provider * model * thinking_effort)` pickers; `@vscode/codicons` only. |

### Compensation Boundary & Open Workspace Questions
Workspace scope changes (roots, virtual `cwd`, `.gitignore` overrides) are infrequent and compensated by storing the compact prior scope tuple (`comp.restore_workspace_scope` in `domain_compensations`), while local `Boxfile` staging mirrors re-sync only changed paths back to `base_snap_id` with monotonic `mtime` bump ([`execution_history.md`](execution_history.md) §2). External host paths, overlapping folder roots, exact non-Git discovery fallback scope, and how selected external apps/software surfaces appear alongside folders remain open while keeping the default experience reader-first.
