# Existing Implementation and Implicit Knowledge

Historical snapshot (updated 2026-11-14). Not current truth — current: [contract](../contract.md), [commands.json](../data/commands.json). Record only things that would cause repeated mistakes if not written down; omit what can be seen from the code.

## I. Current Capabilities

The FS surface list has a single source: [`data/commands.json`](../data/commands.json). Read commands write a `read/1` evidence line (protected content unchanged); write commands enter the chain in pairs, `undo` inverts, and `verify` compares the world with the chain.

## II. Implicit Knowledge

**1. World = set of files; directories are not in the world.**
`(relative path, bytes)`; `snapshot()` collects only regular files; `mkdir`/`rmdir` are no-ops on replay, and `verify` still holds. Do not create state for directories—that would write into the protected content model (0009).

**2. Deletion is hiding, not removing.**
`rm` writes only a marker; the bytes stay where they are; `undo` removes the marker. The hidden set is at the state root (outside the subtree), shared by all four exits: `read_bytes`/`exists_file`/`list`/`snapshot`. Changing only one exit means deleted content can still be read.

**3. Read-only entry points must also attach the hidden set.**
Use `reassay::engine::open_workspace` (`Engine::open` calls it internally); copy this for new read-only entry points, and do not connect directly to `FsWorkspace::open`.

**4. `verify` uses strict equality, not containment.**
`replay_internal_state` compares `world == workspace.snapshot()`; a script file placed in the world directory yields `matched=false`; that is an out-of-log file, not a bug.

**5. The two construction paths behave differently.**
`Engine::open` attaches the hidden set (`rm` = marker); `Engine::with_registry` (used in tests) does not, falling back to object-store semantics (copy the bytes, then actually delete). When changing deletion semantics, think about both.

**6. The inverse is computed before `apply`, from the pre-image.**
`execute` calls `inverse` and then `apply`; the inverse of a line-level `Edit` is therefore written as `from..from+新行数-1`. (as of 2026-11-14; the line-level `Edit` is stored as `SedSubst`, and `edit`/`insert`/`truncate` were removed 2026-11-19, ADR-0050)

**7. `echo` appends a newline; `|` is decided by quoting.**
`echo a > f` writes `a\n`, `echo -n` does not append. An unquoted `|` is a pipe; only a quoted one is a literal. Pipes are evaluated as a chain in memory: the first segment produces text, middle segments accept only `cat/grep/sort/uniq/cut/head/tail/wc`, and the last stage may be `tee [-a] PATH...`; no temporary files are written, and no second process is started.

**8. The inverse of `Append`/`Insert` is still the whole file.**
`truncate` is a standalone M verb (first N bytes of the pre-image, zero-padded if shorter), and it does not change this exception; the only place where the chain grows with the file is here (`sed_subst`/`sed_delete` are already line-level). (as of 2026-11-14; `truncate`/`edit`/`insert` were removed 2026-11-19, ADR-0050)

**9. `sed` line numbers are 1-based; `0` is rejected.**
`0` is a special sed address (before line 1); this implementation reports an error directly instead of silently treating it as line 1. An address past the last line is handled in the opposite way: it silently does nothing (`2a`/`2i`/`2d`/`2c` are all the same)—a bash address that does not match simply does not match. The text for `a`/`i` consumes the leading whitespace after the command letter and one `\` (`2a X` inserts `X`).

**10. The surface is not a shell: line-by-line execution, narrow subset.**
A bad line stops only at that step; earlier steps are already in the chain, and a denial is left behind (the failing line carries its own verb and path; host text is localized, so the path is the stable half). Unsupported: `$(…)`/backticks/`${x}`/`$NAME`, glob expansion, `for/while/case`, functions; bare `&` is always rejected (in bash it is a background control operator, so treating it as a filename would silently change semantics). Quoting is unified by `shellwords`, so `cat "my file.txt"` is one argument; `$` is special only when followed by an expansion starter (`s/$/x/`, a trailing `$` is still literal). Redirection is generic (stdout-type verbs + `>`/`>>`; verbs that write protected content are rejected); `;` is accepted literally only on `echo` lines and rejected on others; `if` conditions recognize `[ -e|-f p ]`/`[ ! -e p ]`, plus the non-bash aliases `test`/`exists`, which new scripts should not use. Before adding a verb, first ask whether bash has the same name and meaning.

**11. Registered commands keep only what bash has.**
`rm_undo` exists only as an internal instruction for `undo`; it has no surface verb. bash has no `restore`. Before adding a command, first ask whether bash has it.

**12. Local `%TEMP%` is not writable by child processes.**
`cargo test` produces widespread false reds, and `libsqlite3-sys`'s `cl.exe` also reports D8050; before running, point `TEMP`/`TMP` to a directory inside the repo. This has bitten us twice.

**13. The inverse of a line-level delete is "insert after `from-1`".**
After deleting a line the document gets shorter; inverting with `sed_subst{from..to}` would go out of bounds; the inverse of `sed_delete` is assembled from the registered `sed_insert { after: from-1 }`. An inverse may have multiple steps; do not invent commands.

**16. `cd` is a parse-time path prefix; there is no cwd in world state.**
Relative paths after `cd sub` are expanded at parse time into `sub/...`; `cd` produces no chain record and needs no inverse. Cost: a `cd` in an untaken `if` branch still affects subsequent lines (bash would not). `pwd` prints the current prefix (root is `.`); `/x` maps to `x` under the world root.
