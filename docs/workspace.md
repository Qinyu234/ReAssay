# `workspace` (Page 1)

- **Owns**: Lightweight multi-project mount view over `Filesystem` trees (`meta_workspace_roots`), `.gitignore` & project-instruction discovery, default developer tools & local execution environment (`Boxfile` / open Docker evaluation), and Page 1 reader-first Web UI.
- **Links**: [`filesystem.md`](filesystem.md) · [`execution_history.md`](execution_history.md) · [`authority.md`](authority.md) · [`concurrency.md`](concurrency.md) · [`schema_and_contracts.md`](schema_and_contracts.md).

---

## 1. Lightweight Multi-Project Mount View & Discovery

`Workspace` pulls chosen host [`filesystem`](filesystem.md) trees into one clean hierarchy—standard model-facing layout:
```text
workspace/
  project_name/
    fs_1/ ...
    fs_2/ ...
  project_2/
    fs_1/ ...
    fs_2/ ...
```

| Design Choice | Rule | Tradeoff / Open |
|---|---|---|
| **IDE-Style Two-Tree Model (OS Directory Tree vs. Workspace Directory Tree)** | There are only two trees: the **OS directory tree** (`host_path`) and the **Workspace directory tree** (`mount_path` view)—modeled directly after how an IDE opens folders/workspaces. A workspace can be opened multiple times, and `fs_1`, `fs_2`, etc. **may point to the same, different, or nested OS directories**; each `mount_path` mapping in `meta_workspace_roots` is unique. **Safety invariants**: `host_path` is canonicalized via OS realpath (case-folded on Windows/macOS); no `is_private = 0` root may equal, contain, or be contained by any `is_private = 1` root; and conflict/authority checks resolve via OS path. | Matches familiar IDE multi-folder ergonomics (no artificial "open once" restriction) while closing Two-Room taint and prefix aliasing bypasses. |
| **Live Sync by Default; External Edits Isolated & Diffed on Restart *(Tentative)*** | Mounts default to **`live`** (CAS/SQLite commits first, then atomically materializes to the OS directory tree advancing `last_synced_snap_id`). **External host edits are treated as isolated during active runs; on startup/restart, ReAssay runs a lightweight snapshot comparison** against the OS directory tree to detect and reconcile drift. Forking into an isolated **`copy`** (`eh.fork`) writes to Run-Plane `workspace_copy_mounts` (never mutating Admin `meta_workspace_roots`) and requires an **explicit manual choice**. | *Tentative*: Avoids per-turn host polling overhead while keeping restarts drift-aware; revisit if real UX reveals hazards. |
| **`.gitignore` != Permission** | Automatically honors `.gitignore` for default discovery/snapshot scope (and records consulted `.gitignore` paths in `ReadSet`). | Discovery convenience only—never grants or revokes access ([`authority.md`](authority.md)). |
| **Project Instructions & Git Boundary** | Hierarchically reads `AGENTS.md`, `AGENTS.override.md`, `CLAUDE.md`, `GEMINI.md` preserving source path/scope. Git remains explicit (`import_from_git`, `export_to_git`). | Interoperates with existing repos without format translation or importing private user memory; non-Git fallback scope remains open. |
| **Canonical Path Guard** | Forward-slash relative paths under `mount_path` (checked on both workspace and OS paths); rejects `..`, absolute paths, case-insensitive `.git/`, `.env`, `.reassay/`, trailing dots/spaces (`.env.`, `.git `), NTFS 8.3 short-name matches, symlinks/junctions, NTFS streams (`:`), Windows reserved names, and case-colliding siblings on case-insensitive hosts. | Prevents root escape, `.git`/`.env` bypasses on Windows, and NTFS case-collision snapshot corruption. |

---

## 2. Default Developer Tools, Execution Environment (`Boxfile` / Open Docker) & `curl`

| Component | Design | Tradeoff / Open |
|---|---|---|
| **Default Workspace Tools (Also Usable via Bash)** | **`git`** (always invoked with `-c core.fsmonitor=false -c core.pager=cat -c diff.external= -c core.hooksPath=/dev/null -c protocol.ext.allow=never` and `GIT_CONFIG_NOSYSTEM=1` to prevent `.git/config` RCE) plus everyday real-project development toolchains (`cargo`, `go`, `node`/`tsc`, `python`/`pytest`, `javac`, formatters/linters). | Covers daily software engineering natively without malicious-repo git config RCE; **`docker`-class tools and browser integration remain uncertain/open**. |
| **Execution Environment (Local vs. Dockerized)** | Local baseline: **Linux** `bubblewrap` (`bwrap`) + `OverlayFS` (`--unshare-net`); **Windows** **Job Objects** (`KILL_ON_JOB_CLOSE` + RAM cap) + sanitized env. **Open / Knowledge Gap**: whether the workspace execution environment should be **Dockerized** remains an open question to evaluate. | *Tradeoff*: Local Windows Job Objects avoid WSL2/AppContainer RAM overhead (guaranteeing process cleanup & snapshot reversibility, **NOT** an OS network/FS sandbox—tainted Windows `Boxfile` runs therefore require `WaitingHuman` or explicit trust opt-in); Docker would add stronger isolation at higher setup/resource cost. |
| **Per-Slot Staging & Partitioned Caches** | Each worker slot leases an exclusive staging dir (`staging/slot_<k>`) with caches (`CARGO_TARGET_DIR`, `UV_CACHE_DIR`, `GOMODCACHE`, `PNPM_STORE_DIR`) **strictly partitioned by `(taint_tier, wp_id)`** (never shared writable across taint tiers or concurrent slots). A slot is **never re-leased** until the prior Job Object / `bwrap` process group is confirmed dead. Restored/changed files bump `mtime = max(now, prev_mtime + 1s)`. Diff walks use strict **`lstat`**. | Prevents cross-room cache poisoning (`*-property` leak), concurrent probe races, zombie-writer corruption, stale-binary false `PASS` after revert, and symlink exfil. |
| **Three `Boxfile` Exemption Classes (`meta_workspaces.boxfile_toml`)** | **Admin `meta_workspaces.boxfile_toml` is the sole runtime policy** (repo `reassay.box.toml` is guarded read-only and requires `WaitingHuman` diff approval to import). 1. `exec_offline`: local compilers/tests/linters (always requires explicit `exempt_exec` opt-in—even `boxfile.run_probe` runs arbitrary repo code like `build.rs`/`conftest.py` and is never covered by default `RO` FS grants; long probes detach to `WaitingTool`).<br>2. `pkg_registry`: local `GET`/`HEAD`-only proxy (`--ignore-scripts`), blocked when `tainted_private` without `WaitingHuman` approval.<br>3. `git`: hardened read-only locally; `fetch`/`push`/`export` require `WaitingHuman`. | Blocks self-privilege escalation via editing repo `reassay.box.toml` and keeps arbitrary test/build code out of default `RO` mode. |
| **Quarantined `curl`** | Excluded from default `Preset` (`net_domains = ∅`); writes only to `QuarantineInbox` (`workspace_kind = 'quarantine'`); proxy pins validated IP in `DialContext` (anti-DNS-rebinding), enforces ports `80`/`443`, blocks IPv4/IPv6 non-global + IPv4-mapped IPv6 (`::ffff:127.0.0.0/104`) + NAT64 + cloud metadata CIDRs, blocks cross-host/port/scheme-downgrade redirects, `<= 2 MiB`, script strip, secret redaction. | Keeps raw web fetches isolated from private repos; reading `QuarantineInbox` inside `RW`/`exempt_exec` sessions requires explicit opt-in or `WaitingHuman` (honest prompt-injection boundary). |

---

## 3. Page 1 UI: Lightweight Reader-First Web SPA

- **Human-Owned UI Discipline**: Visual layout, spacing, and polish across Pages 1–3 are **human-owned** (never delegated to downstream coding models); models only wire typed state/RPC plumbing beneath locked MIT primitives.
- **Visual Scheme**: Pure Web SPA (avoiding >1 GB Electron bloat and Codex-style synthetic path flickering), currently using **Nord Dark / Light** as one concrete theme (not the only valid choice), tabular monospace metadata, terminal drawer collapsed by default.
- **Reader-First Bridge**: Logical lines (`1..N` on `\n`) over RPC; client-side `LogicalLineSpan <-> VisualDOMBlock` (`data-ll-start`/`data-ll-end` on rendered blocks; CodeMirror line as logical) powers smooth `Source <-> Rendered` toggling and keeps place when Edit squeezes the read pane — **re-anchor by logical line, never raw scroll pixels**. Rendered views may show non-source representations. Model-visible edits are Read/Edit/StringReplace; internal lowering may use `fs_*`. UI stack: CodeMirror 6 + `@pierre/trees` + `@pierre/diffs` + `execution_history` scrubber (`eh.diff` / `eh.fork` / `eh.rollback_to`).
- **Locked MIT Stack (Pages 1–3)**: `dockview` (shell), `@pierre/trees` (tree), `codemirror` 6 (reader/editor), `@pierre/diffs` (diffs), `@tanstack/react-virtual` (lists), `@xyflow/react` + `d3-dag` + `@tanstack/react-table` (Page 3), `cmdk` + `@radix-ui/primitives` + `@vscode/codicons`.
