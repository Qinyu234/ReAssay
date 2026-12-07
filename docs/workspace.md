# `workspace`

Standard shape: **Definition → Necessity → Supported → Basic / minimum units & syntax**.

Reference: [`reference/README.md`](reference/README.md). Upstream captures: [`reference/upstream/`](reference/upstream/).

## Definition

`workspace` is an **OS-level virtual work place / namespace**, not merely a set of host-filesystem mounts. It arranges real `filesystem` roots, app-provided documents, software/application domains, mounts, root sets, discovery scopes, and toolchain slots. Real OS bytes remain [`filesystem.md`](filesystem.md); permission remains [`authority.md`](authority.md).

## Necessity

A human needs a stable, inspectable place to organize work. Reuse, sandboxing, remote execution, and intrusive software integration are easier to model as virtual arrangements over real or app-provided sources than as requirements on one real filesystem. Future adapters/shims can expose ComputerUse, Blender, Unity, and other human/application software inside existing `workspace`, `model_actuation`, `human_interface`, `history`, `trace`, `authority`, `concurrency`, and `workflow` boundaries.

**Extension boundary:** adapters/shims translate existing system APIs, documents, app state, and actions; they need not make underlying semantics identical. Compatibility does not imply hidden side channels, new kernel objects, silent apply, fake undo, permission bypass, or semantic equivalence. Domain-specific state and checks stay in adapters; effects retain recorded correlation, authority, concurrency, reversibility/irreversible markers, and honest gaps.

## Supported

Instruction families we aim to cover (via units/atoms or Preset lowering), not a promise to mount every vendor surface:

| Family | Supported examples (upstream) |
|---|---|
| Open app / join app | Open, create, join, leave, or switch an app/session; choose an app workspace; launch a tool app; only resulting root, mount, discovery, or toolchain changes belong to `workspace`, and app/session lifecycle belongs to `human_interface` |
| Open roots | VS Code folder / multi-root `.code-workspace` `folders[]`; Gemini `rootDirectory` + `includeDirectories`; Pi `cwd`; Cline `--workspace`; attach/add root; close root |
| Navigate / confine | Resolve paths under mounts; Gemini tools confined to workspace root; explorer tree / `pwd` |
| Discover instructions | `AGENTS.md` (agents.md); `GEMINI.md` hierarchy; `CLAUDE.md` / Cursor rules — hierarchical, scoped |
| Ignore / scope | `.gitignore` (git + ripgrep); `.geminiignore`; Kimi/Qwen default respect of ignore |
| Trust UX (analogue only) | VS Code Workspace Trust; Copilot CLI path allows / local sandbox RW·RO·Denied |
| Run local tools | VS Code tasks/debug; Magentic Coder Docker exec; harness shell — we keep allowlisted `Boxfile` probes |
| Fetch inbound | Size-capped quarantine inbox (`curl`-class) |

**Not compatible by design:** becoming a second filesystem (bytes stay under [`filesystem.md`](filesystem.md)); becoming the permission model (permission lives in [`authority.md`](authority.md)); ignore files as ACLs; auto-trusting in-repo tasks/settings as permissions; overlapping private vs non-private `host_path` trees; scripting a sandbox language as the mount API.

## Basic / minimum units & syntax

**Units:** **mount** → **root set** → **discovery scope** → **toolchain slot**.

| Unit | Role |
|---|---|
| **mount** | `mount_path` ↔ `host_path` (`live` or `copy`) |
| **root set** | Active mounts for the working period |
| **discovery scope** | Default walk/search + instruction-file discovery (e.g. `.gitignore`, `AGENTS.md` / `CLAUDE.md` / `GEMINI.md`) |
| **toolchain slot** | Leased place for compilers/tests/hardened `git` (`Boxfile` probe) |

**Form:** arrangement atoms, not filesystem atoms. Usage: `<req>` / `[opt]`; closed flags.

### Open app / join app vs. open roots

**Virtual document connections are only part of `workspace`.** `bind_mount` / `unbind` connect host or app-provided documents and roots to mounts. **Open app**, **join app**, **open root**, **attach root**, **leave/switch app**, **close root**, and **launch tool app** are lifecycle or app-level operations, usually exposed by `human_interface`, not hidden inside `bind_mount`. They lower to `bind_mount`, `unbind`, discovery, or toolchain changes only when host roots, mounts, or slots actually change. App launch/join does not itself grant read, write, exec, ownership, or trust; mounting a document does not launch or join an app.

### Open roots

| Usage | Meaning |
|---|---|
| `list_roots [wp_id]` | List admin + copy mounts |
| `bind_mount <mount_path> <host_path> [--mode live\|copy]` | Declare mount; default `--mode live` |
| `unbind <mount_path>` | Drop mount from root set |

### Navigate / confine

| Usage | Meaning |
|---|---|
| `resolve <path>` | Confine path under mounts; reject outside them |

### Discover / ignore

| Usage | Meaning |
|---|---|
| `discover_instructions [-n <name>...]` | Hierarchical `AGENTS.md` / `CLAUDE.md` / `GEMINI.md` (defaults if `-n` omitted) |
| `apply_ignore [--include-ignored]` | Default walk/search scope from `.gitignore` (+ siblings); scope ≠ permission |

Discovery and ignore shape **attention** inside an authorized read scope; they never grant or deny read access. [`authority.md`](authority.md) owns the hard boundary.

### Run tools / fetch

| Usage | Meaning |
|---|---|
| `boxfile.run_probe <argv...> [--cwd path] [--timeout-ms N]` | Allowlisted probe under [`authority.md`](authority.md); runs as a process tree with group kill, exit and signal capture, and output spill; irreversible effects need concrete approval |
| `quarantine_fetch <url> [--max-bytes N]` | Size-capped, stripped inbound into quarantine mount |

**Syntax:** mounts are declared data, not a scripting language. Toolchain invocations are allowlisted probes. Private and non-private `host_path` trees must not overlap (equal, contain, or be contained). Instruction discovery records provenance; it does not grant execution permission. On a `live` mount a human or external tool may write at any time; such drift is observed and attributed by [`history.md`](history.md) and [`concurrency.md`](concurrency.md), never silently merged.
