# `filesystem`

Standard shape: **Definition → Necessity → Supported → Basic / minimum units & syntax**.

Survey: [`engineering/research/filesystem_product_survey.md`](engineering/research/filesystem_product_survey.md). Upstream: [`engineering/reference/upstream/`](engineering/reference/upstream/).

## Definition

`filesystem` is the **host-tree operation object**: a portable read/write language for real OS paths.

## Necessity

A POSIX-shaped path language is the shared surface beneath the five-language task face. Code, compilers, tests, and patches all meet as files. One small filesystem ISA keeps that ground uniform instead of making each harness reinvent paths, edits, and search.

## Supported

Surface mimicry (Preset / accept set), not a third capability axis:

| Surface (habit) | Our side |
|---|---|
| `Glob` / `ls` / `find` / `list_directory` | **read** |
| `Read` / `cat` / `view` | **read** |
| `Grep` / `grep_search` | **read** |
| `Write` / `tee` / `>` | **write** (reversible when recorded) |
| `Edit` / `str_replace` / `apply_patch` | **write** (reversible when recorded) |
| `rm` / `mv` / `mkdir` | **write** (reversible when recorded) |
| External push / purge / public egress from private data / open shell side effects | **irreversible** — classify + gate; do not invent fake undo |

**Not compatible by design:** open shell as the file API; fuzzy edit; treating ignore as ACL; pretending irreversible ops are rewindable.

## Basic / minimum units & syntax

**Units:** **path** → **file** → **line** → **character**.

**Form:** bash-shaped declarative atoms. `<req>` / `[opt]`; closed flags or reject. Paths must resolve under mounts. Habit tools: [`model_actuation.md`](model_actuation.md). Read, write, and irreversible effects follow [`authority.md`](authority.md).

### Read

| Usage | Meaning |
|---|---|
| `stat <path>` | Metadata |
| `ls <path>` | Shallow list (not recursive) |
| `glob <dir> [-p <pattern>] [-d <depth>]` | Bounded match; default `-p '**/*'` |
| `cat <path> [-n <offset>] [-l <limit>]` | Read file; 1-based line window |
| `sed_r <path> [-n <offset>] [-l <limit>]` | Read slice (print) |
| `grep <pattern> <path> [-F] [-i] [-m <N>]` | Search; `-F` literal; `-i` case-insensitive; `-m` max hits |

### Write (reversible)

Tree effects that go through [`history.md`](history.md) — compensable via `history.rewind` when committed. Do not invent a separate “mutate” capability. Every write validates the base it read: if the bytes changed since that read (a human save, a formatter, or another writer), the write fails closed with a stale anchor and must be re-read.

| Usage | Meaning |
|---|---|
| `tee <path> <content>` | Create/overwrite whole file |
| `sed <path> <old> <new> [--all]` | Exact replace; unique unless `--all`; no fuzzy |
| `mkdir <path>` | One directory (no auto parents in v1) |
| `rmdir <path>` | Empty directory |
| `mv <src> <dst>` | Rename/move within mounts |
| `rm <path>` | File or empty dir (no `-r` / `-rf` in v1) |
| `chmod <path> --exec <bool>` | Exec bit only |

### Irreversible (classify only)

Not fake-undoable. Not a richer capability under [`authority.md`](authority.md) — a **label** + gate.

| Class | Examples | Rule |
|---|---|---|
| External egress | `git push`, mutating SaaS, public network after reading private data | `is_reversible = 0`; human approval + authorization |
| Destructive beyond tape | Physical purge, host deletes outside CAS | Refuse or mark irreversible |
| Irreversible execution | Anything `Command` cannot lower to a recorded reversible write | reject, or classify as irreversible + human approval + authorization |

Every write is checked against its read base. A base changed by a human or an external tool is an external fact, not a silent overwrite: the stale write fails closed.

Reads never need reversibility. Reversible writes must leave enough on the tape for compensation. Irreversible execution must be **named as such** in approvals and recorded as irreversible.

**Syntax:** `SimpleCmd (';' SimpleCmd)*` only; no mutation-driving `|`, redirects, `$`, subshells, control flow; closed flags; race-free roots.
