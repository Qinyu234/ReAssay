# FS instructions: bash comparison and reversible rewriting

Updated 2026-11-14. This document keeps rules only; the per-command list (whether it writes protected content, inverse, implementation status) lives solely in [`data/commands.json`](../data/commands.json).

Premise: **the FS itself has no history.** Reversibility comes only from the `(forward, inverse)` pair stored on each `instruction` record; if backward cannot be computed before execution, the command is refused at the entry point.

## Three facts

Each verb defines only three things: **whether it writes protected content** (`writes`), **whether it has an inverse** (`inverse`), and **whether it can be represented** (`rejected`). Combined, there are only four dispositions:

| Case | Chain | Auth |
|---|---|---|
| Read-only, `writes=false` | write one `read/1` evidence row | `Cap::Fs` |
| Writes protected content, has inverse | entered into the chain as a pair | `Cap::Fs` + Registry |
| Writes protected content, no inverse | instruction + authorization audit | 0034 five steps (human only) |
| Not representable, `rejected` | not entered into the chain | refused directly at the entry point |

## 1. Read-only

Read-only is **not silent**: `cat/head/tail/wc/ls/grep/glob/diff/find/du` and `sed -n p` write one `read/1` evidence row (digest + length, no bytes stored), protected content unchanged; `diff` writes one row for each of its two operands.

`grep`'s "global" = **the currently visible world**, not the full history; search scans only the visible snapshot. The content-addressed object store is at `<state>/objects/` (`blobs/` + `links/`); `reassay objects-grep` scans blobs (see [`objects`](../../src/objects.rs)).

Current gaps: `ls -l` is explicitly refused because the world has no mode bits. `chmod`/`chown`/`ln` are not implemented—the state they need is not in `(path, bytes)`; the refusal reason is `not representable: the world is (path, bytes)`. Same for `stat`: its default output is mode/owner/timestamps, and all we can give is byte count (`wc -c`) and existence (`ls`); fabricating a `stat` with two lines less would only fool scripts.

Filled in: `find [DIR] [-name GLOB]` (`-name` matches basename only, `*` does not cross `/`; directories are not in the (path, bytes) content model, so only files are listed; output carries the given prefix and sorts by path rather than directory order), `du`, `grep -n`/`-i`/`-v`, `ls -a`, pipelines `|` (the first segment produces text, middle segments recognize only `cat/grep/sort/uniq/cut/head/tail/wc`, the last stage may be `tee [-a]` with multiple targets).

## 2. Write

The inverse is taken from the pre-image **before** `apply`. `sed -i` must land as line-level `sed_subst`/`sed_delete`/`sed_insert`, not a whole-file write; addresses are `N` or the range `N,M` (`N,Mc` is one `sed_subst` covering the span, `N,Md` one `sed_delete`), line numbers start at 1, `0` is refused, an address whose start is past the last line does nothing silently (same for `d`/`c`/`a`/`i`—a bash address that does not hit simply does not hit) while a range end past the last line is clamped to it. A text command (`c`/`a`/`i`) takes the rest of its `-e` as text, so chaining a further command after it needs another `-e`. Shrinking a file is expressed as deletion (`sed -i Nd`) or a rewrite; there is no separate truncate verb ([`0050`](../adr/0050-sed-only-line-edits.md)).

**The inverse of a line edit is `fs.sed_restore`, and it is content-anchored** ([`0051`](../adr/0051-content-anchored-inverse.md), [R31](../requirements/features.md)): it carries the block to write back (`pre`), the block it expects to find (`post`, the edit's post-image), an optional anchor line for a pure insertion, and the line number only as a tie-break hint. Applying it locates `post` and rewrites there, so a revert lands on its own lines after other instructions shifted the file; when `post` is gone it refuses through the denial path instead of overwriting whichever line now sits at the old number. `redirect_append`'s inverse is still the whole file. Undoing a write does not resurrect deleted bytes: a later write to the same path clears the hidden marker ([R30](../requirements/features.md)), and `fs.rm_undo` on that path then reports `no hidden marker for restore` rather than restoring bytes that belong to a file that is gone.

`rm f` writes only an invisibility marker; the bytes stay in place. The hidden set is at the state root (outside the subtree) and must be attached to all four exits `read_bytes`/`exists_file`/`list`/`snapshot` at once.

Directories are not in the (path, bytes) content model: `mkdir`/`rmdir` enter the chain as a pair, but replay is a no-op and `verify` still holds.

`mv` is a rename, O(1); currently an **existing target is refused**—an intentional deviation from bash, not to be written as overwrite.

## 3. Auth status

- **Grammar gate**: `KindSet::admits` checks only whether the instruction kind is registered.
- **Kernel gate**: `gate_instruction` currently refuses only event-only sources; it does no path/capability checks.
- **Capability gate**: `Cap::Fs` is checked per step on the script path (`run_planned`); `Engine::execute` itself does not take `Caps`, and `AuthTemplate` is not connected on this path either.
- **Structural gate**: separate review for cross-directory `mv` and non-empty `rmdir` is not implemented; `rmdir` relies only on "fails if the directory is non-empty".

Operations without an inverse always go through the [`0034`](../adr/0034-dangerous-operation-auth.md) five steps first; the only one executable today is `history truncate`, and `vacuum` is not implemented.

## 4. Data tables

The list is only in [`data/commands.json`](../data/commands.json): `bash` is the surface spelling, `writes` records whether it writes protected content, `inverse` is the bash-level reverse operation, and `implemented`/`rejected`/`note` record the current status.

Non-bash read-only exceptions (such as `glob`) and internal instructions (`restore` → `rm_undo`) are marked `not_bash`/`internal` in the table; `restore` has no surface verb and is used only by `undo`.
