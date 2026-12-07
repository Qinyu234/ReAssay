# `filesystem`

Standard shape: **Definition → Necessity → Supported → Basic / minimum units & syntax**.

Reference: [`reference/README.md`](reference/README.md). Upstream captures: [`reference/upstream/`](reference/upstream/).

## Definition

`filesystem` is the **OS-level real host-tree object**: a portable read/write language for real OS paths; virtual places, mounts, and software domains belong to [`workspace.md`](workspace.md) and do not make it virtual.

## Necessity

A POSIX-shaped path language is the shared surface beneath the five-language task face — code, compilers, tests, patches; one small ISA avoids reinventing paths, edits, search.

## Supported

Surface mimicry, not a capability axis:

- **read**: `Glob` / `ls` / `find` / `list_directory`, `Read` / `cat` / `view`, `Grep` / `grep_search`
- **write** (reversible when recorded): `Write` / `tee`, `Edit` / `str_replace` / `apply_patch`, `mkdir` / `rmdir` / `mv` / `rm` / `chmod`
- **irreversible** (classify + gate; no fake undo): external push / purge / public egress from private data / open shell side effects

**Not compatible by design:** open shell as file API; fuzzy edit; ignore as ACL; irreversible ops as rewindable.

## Basic / minimum units & syntax

**Units:** **path** → **file** → **line** → **character**.

**Form:** bash-shaped declarative atoms; `<req>` / `[opt]`; paths resolve under mounts. See [`model_actuation.md`](model_actuation.md) and [`authority.md`](authority.md).

### Read

| Usage | Meaning |
|---|---|
| `stat <path>` | Metadata |
| `ls <path>` | Shallow, non-recursive |
| `glob <dir> [-p <pattern>] [-d <depth>]` | Bounded; default `-p '**/*'` |
| `cat <path> [-n <offset>] [-l <limit>]` | 1-based line window |
| `sed_r <path> [-n <offset>] [-l <limit>]` | Print slice |
| `grep <pattern> <path> [-F] [-i] [-m <N>]` | Search; `-F` literal, `-i` ignore case, `-m` max |

### Write (reversible)

Writes go through [`history.md`](history.md), compensable via `history.rewind` when committed; no separate “mutate” capability. A write validates the base it read: changed bytes (human save, formatter, another writer) fail closed with a stale anchor and require a re-read.

| Usage | Meaning |
|---|---|
| `tee <path> <content>` | Create/overwrite file |
| `sed <path> <old> <new> [--all]` | Exact replace; unique unless `--all`; no fuzzy |
| `mkdir <path>` | One directory; no auto parents (v1) |
| `rmdir <path>` | Empty directory |
| `mv <src> <dst>` | Rename/move within mounts |
| `rm <path>` | File or empty dir; no `-r` / `-rf` (v1) |
| `chmod <path> --exec <bool>` | Exec bit only |

### Irreversible (classify only)

A **label** + gate, not fake undo or a richer [`authority.md`](authority.md) capability.

| Class | Examples | Rule |
|---|---|---|
| External egress | `git push`, mutating SaaS, public egress after private read | `is_reversible = 0`; human approval + authorization |
| Destructive beyond tape | Physical purge, host deletes outside CAS | Refuse or mark irreversible |
| Irreversible execution | `Command` cannot lower to a recorded reversible write | Reject, or irreversible + human approval + authorization |

Reads need no reversibility; reversible writes leave enough tape for compensation; irreversible execution is **named as such in approvals** and recorded.

**Syntax:** `SimpleCmd` only; no pipes, redirects, `$`, subshells, control flow, or chaining; closed flags; race-free roots. `;`, `|`, `>`, `<`, `&&`, `||`, `&` are rejected, not interpreted.
