# `workspace`

Standard shape: **Definition → Necessity → Supported → Basic / minimum units & syntax**.

Reference: [`reference/README.md`](reference/README.md). Upstream captures: [`reference/upstream/`](reference/upstream/).

## Definition

`workspace` is an **OS-level virtual work place / namespace**, not merely host-filesystem mounts: it arranges `filesystem` roots, app documents, software domains, and toolchain slots. Real OS bytes remain [`filesystem.md`](filesystem.md); permission remains [`authority.md`](authority.md).

## Necessity

A human needs a stable, inspectable place to organize work; reuse, sandboxing, remote execution, and intrusive integration are easier as virtual arrangements over real or app-provided sources than as requirements on one real filesystem. Adapters/shims can expose ComputerUse, Blender, Unity, and other software inside existing `workspace`, `model_actuation`, `human_interface`, `history`, `trace`, `authority`, `concurrency`, and `workflow` boundaries.

**Extension boundary:** adapters/shims translate existing APIs, documents, app state, and actions; semantics need not match. Compatibility does not imply hidden side channels, new kernel objects, silent apply, fake undo, permission bypass, or semantic equivalence. Domain state stays in adapters; effects keep recorded correlation, authority, concurrency, reversibility/irreversible markers, and honest gaps.

## Supported

Instruction families we aim to cover (units/atoms or Preset lowering), not every vendor surface:

| Family | Supported examples (upstream) |
|---|---|
| Open app / join app | Open/create/join/leave/switch app or session; choose or launch an app workspace. Resulting root/mount/discovery/toolchain changes belong here; lifecycle belongs to `human_interface`. Launch/join grants no permission or trust; mounting does not launch or join. |
| Open roots | VS Code multi-root `folders[]`; Gemini `rootDirectory`; Pi `cwd`; Cline `--workspace`; attach/add/close root |
| Navigate / confine | Paths under mounts; explorer / `pwd` |
| Discover instructions | `AGENTS.md`; `GEMINI.md`; `CLAUDE.md` / Cursor rules; hierarchical, scoped |
| Ignore / scope | `.gitignore` / `.geminiignore`; Kimi/Qwen default respect |
| Trust UX (analogue only) | VS Code Workspace Trust; Copilot path allows / sandbox RW·RO·Denied |
| Run local tools | VS Code tasks/debug; Docker exec; allowlisted `Boxfile` |
| Fetch inbound | Size-capped quarantine inbox |

**Not compatible by design:** becoming a second filesystem (bytes stay under [`filesystem.md`](filesystem.md)); becoming the permission model (permission lives in [`authority.md`](authority.md)); ignore as ACL; auto-trusting in-repo tasks/settings; overlapping private/non-private `host_path`; scripting a sandbox language as mount API.

## Basic / minimum units & syntax

**Units:** **mount** → **root set** → **discovery scope** → **toolchain slot**.

| Unit | Role |
|---|---|
| **mount** | `mount_path` ↔ `host_path` (`live` or `copy`) |
| **root set** | Active mounts for the working period |
| **discovery scope** | Default walk/search + instruction-file discovery (e.g. `.gitignore`, `AGENTS.md` / `CLAUDE.md` / `GEMINI.md`) |
| **toolchain slot** | Leased place for compilers/tests/hardened `git` (`Boxfile` probe) |

**Form:** arrangement atoms, not filesystem atoms. Usage: `<req>` / `[opt]`; closed flags.

### Open roots

| Usage | Meaning |
|---|---|
| `list_roots [wp_id]` | List admin + copy mounts |
| `bind_mount <mount_path> <host_path> [--mode live\|copy]` | Declare mount; default `--mode live` |
| `unbind <mount_path>` | Drop mount from root set |

### Navigate / confine

`resolve <path>` confines a path under mounts and rejects it outside them.

### Discover / ignore

| Usage | Meaning |
|---|---|
| `discover_instructions [-n <name>...]` | Hierarchical `AGENTS.md` / `CLAUDE.md` / `GEMINI.md` (defaults if `-n` omitted) |
| `apply_ignore [--include-ignored]` | Walk/search scope from `.gitignore` (+ siblings); scope ≠ permission |

Discovery and ignore shape **attention** inside an authorized read scope; they never grant or deny access. [`authority.md`](authority.md) owns the boundary.

### Run tools / fetch

| Usage | Meaning |
|---|---|
| `boxfile.run_probe <argv...> [--cwd path] [--timeout-ms N]` | Allowlisted probe under [`authority.md`](authority.md); process tree with group kill, exit/signal capture, output spill; irreversible effects need concrete approval |
| `quarantine_fetch <url> [--max-bytes N]` | Size-capped, stripped inbound to quarantine mount |

**Syntax:** mounts are declared data, not a scripting language; toolchain invocations are allowlisted probes. Private and non-private `host_path` trees must not overlap (equal, contain, or be contained). Instruction discovery records provenance, never execution permission. External writes on a `live` mount are observed and attributed by [`history.md`](history.md) and [`concurrency.md`](concurrency.md), never silently merged.
