# filesystem

`filesystem` reads and changes real file bytes through a `Root` supplied by `workspace`. It does not grant permission, order concurrent work, execute arbitrary processes, or keep snapshots.

## Types

| Type | Meaning |
|---|---|
| `path` | Canonical relative path from the root. `/` separated, no empty, `.` or `..` component, no NUL, `\` or `:`, no trailing space or dot, no Windows device name. |
| `dir` | A `path` that must currently resolve to a directory. |
| `file` | Exact file content as bytes. No encoding or newline conversion. |
| `line` | 1-based line number, or a non-negative line count. Lines are split on `\n`. |
| `char` | 0-based Unicode code-point offset inside a line, or a non-negative character count. A trailing `\r` is not part of the line. |

Symlinks are leaf nodes. They are reported by `stat` and `ls`, but no path component is followed and no command reads or writes through one.

## Tier 1: atomic commands

Each Tier 1 command is one atom: one check, one effect, one result.

| Atom | Syntax | Effect |
|---|---|---|
| `stat` | `stat <path:path>` | Read node metadata: `kind`, `size`, `mode`, `mtime_ns`. |
| `cat` | `cat <path:path> [--line <start:line>] [--char <start:char>] [--chars <count:char>]` | Read exact bytes of a regular file from one position. |
| `ls` | `ls <dir:dir> [--ignore <pattern:char+>]... [--respect-ignore] [--limit <count:line>]` | List one directory, sorted by name bytes. |
| `grep` | `grep [-r] <pattern:char+> <path:path> [-F] [-i] [-n] [-A <n:line>] [-B <n:line>] [-C <n:line>] [-m <n:line>] [-l] [-c] [--glob <pattern:char+>] [--type <name:char+>] [--include-ignored] [--multiline] [--after <n:line>] [--limit <n:line>]` | Search one file, or a tree with `-r`, without mutating. |
| `sed` | `sed <path:path> --old <old:file> --new <new:file> [--line <line:line>] [--all]` | Replace exact text. Unique by default; `--all` replaces every match. |
| `sed` insert | `sed <path:path> --insert <at:line>:<char> <text:file>` | Insert exact text at one character position. |
| `sed` delete | `sed <path:path> --delete <at:line>:<char> <count:char>` | Delete one character range. |
| `tee` | `tee <path:path> <content:file> [--append] [--create-parents] [--expect-absent]` | Create or replace one file; append with `--append`. |
| `rm` | `rm <path:path>` | Remove one file, symlink, or empty directory. |
| `mv` | `mv <src:path> <dst:path>` | Move or rename one node. Never overwrites. |
| `mkdir` | `mkdir <dir:path>` | Create one directory; parent must exist. |
| `rmdir` | `rmdir <dir:dir>` | Remove one empty directory. |
| `chmod` | `chmod +x <path:path>` or `chmod -x <path:path>` | Set or clear the executable bit on one regular file. |

`tee`, exact `sed`, and `chmod` are atomic writes. A failed atom leaves the target unchanged. `sed --insert` and `sed --delete` are the character-level form of the same `sed` atom family.

## Tier 2: bash-native composition

These commands are accepted by the parser and lower into Tier 1 atoms. Mutating compositions produce one `traceability` batch.

| Command | Lowering |
|---|---|
| `head -n <count:line> <path:path>` | `cat` line window |
| `tail -n <count:line> <path:path>` | `cat` line window |
| `find <dir:dir> -name <pattern:char+> [--maxdepth <depth:line>] [--hidden] [--include-ignored]` | `ls` plus bounded glob filtering |
| `file <path:path>` | `cat` prefix plus type detection |
| `diff <path:path> <path:path>` | two `cat` reads plus line diff |
| `cmp <path:path> <path:path>` | two `cat` reads plus byte comparison |
| `comm <path:path> <path:path>` | two `cat` reads plus sorted-line comparison |
| `wc [-l] <path:path>` | `cat` plus counting |
| `sort <path:path>` | `cat` plus pure line sorting |
| `uniq <path:path>` | `cat` plus adjacent-line deduplication |
| `cut -d <delimiter:char> -f <field:line> <path:path>` | `cat` plus pure field selection |
| `tr <from:char> <to:char>` | pure byte/character translation on stdin |
| `sha256sum <path:path>` | `cat` plus SHA-256 |
| `basename <path:path>` | pure path transform |
| `dirname <path:path>` | pure path transform |
| `cp <src:path> <dst:path>` | `cat` + `tee` |
| `cp -r <src:dir> <dst:dir>` | `ls` + `mkdir` + recursive `cp` |
| `rm -r <dir:dir>` | recursive `ls` + `rm` + `rmdir` |
| `mkdir -p <dir:path>` | repeated `mkdir` |
| `touch <path:path>` | `tee` with empty content when absent, otherwise metadata update |
| `truncate -s <size:char> <path:path>` | `cat` prefix + `tee` |

No Tier 2 command has its own hidden effect. Its effect is fully described by the Tier 1 atoms it lowers to.

## Bash syntax

The command parser accepts a declarative subset of bash syntax:

- Simple commands with literal arguments, single quotes, double quotes, and backslash escapes.
- Sequential commands separated by `;`.
- Bounded workspace globs `*`, `**`, `?`, with depth and result caps.
- Input redirection `<`.
- Terminal output redirection `>` and `>>`; these require mutation opt-in.
- Read-only pipelines `|` whose every stage is a pure read or pure filter. A pipeline value never selects a downstream mutation target.

The parser rejects shell code and dynamic behavior:

- `if`, `case`, `for`, `while`, `until`, functions, `test`, `[[ ]]`.
- `&&`, `||`, background `&`, jobs, `wait`, signals, subshells, grouping.
- `$VAR`, `${...}`, `$'...'`, `$(...)`, backticks, arithmetic expansion, process substitution, tilde and brace expansion.
- `eval`, `sh -c`, `source`, `export`, `unset`, `set`, `shopt`.
- `find -exec`, `find -delete`, arbitrary `xargs`, arbitrary `sed` or `awk` scripts.
- Non-stdio file descriptors such as `2>`, `&>`, `<>`.

## Atomicity and compensation

- A Tier 1 atom has exactly one effect.
- A read-only Tier 2 composition has no effect.
- A mutating Tier 2 composition lowers to explicit Tier 1 atoms and commits as one `traceability` batch.
- Compensation is automatic when the operation explicitly enables it. Once enabled, the recorded inverse runs automatically; there is no second confirmation prompt.
- A failed atom or failed batch leaves no partial state.

## Unique forms that lower into this surface

| Source syntax | Lowering |
|---|---|
| `read_many_files {include, exclude, recursive, useDefaultExcludes}` | one `cat` per resolved file |
| `str_replace_editor view {path, view_range?}` | `cat` for a file; `ls` for a directory |
| `str_replace_editor create {path, file_text}` | `tee --expect-absent` |
| `str_replace_editor str_replace {path, old_str, new_str}` | `sed --old --new` |
| `str_replace_editor insert {path, insert_line, new_str}` | `sed --insert <insert_line>:0 <new_str>` |
| `Edit/replace {path, old_string, new_string, replace_all?}` | `sed --old --new [--all]` |
| `Write/write_file {path, content, mode?}` | `tee [--append]` |
| `apply_patch {patchText}` | parsed into `sed`, `tee`, `rm`, `mv`, `mkdir` atoms in one `traceability` batch |
| `NotebookEdit {notebook_path, cell_id, new_source, cell_type, edit_mode}` | `cat` notebook, adapter edits cell, `tee` whole file |
| `ReadMediaFile/read_image {path}` | `cat` bytes; adapter supplies media type and rendering |

## Errors

`invalid_path`, `not_found`, `exists`, `wrong_kind`, `not_empty`, `unsupported`, `invalid_pattern`, `io`.

An error names the command and the path. A failed command leaves the target unchanged.

## Not owned

- Roots, mounts, ignore rules, and instruction discovery: `workspace`.
- Read, write, and exec grants: `authority`.
- Ordering, claims, and compensation: `concurrency`.
- Snapshots, event records, diffs, and restore: `traceability`.
- Process execution and toolchains: `model_actuation`.