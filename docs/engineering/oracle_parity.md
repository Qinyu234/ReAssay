# Oracle parity audit

## Gate status

| Gate | Runner | Required tooling |
|---|---|---|
| Formatting | `node tools/gates.mjs --only fmt` | `cargo fmt` |
| Lints | `node tools/gates.mjs --only lint` | `node`, `tools/lint.mjs` |
| Clippy | `node tools/gates.mjs --only clippy` | `cargo-clippy` |
| Tests, including WSL oracle checks | `node tools/gates.mjs --only test` | Rust test harness; WSL2 Ubuntu-24.04 with GNU coreutils for oracle checks |
| Fuzz | `node tools/gates.mjs --only fuzz` | `cargo-nightly`, `cargo-fuzz`, clang compiler-rt |
| Mutation | `node tools/gates.mjs --only mutants` | `cargo-mutants` |
| CRAP | `node tools/gates.mjs --only crap` | `cargo-llvm-cov`, `node`, `tools/crap.mjs` |

A missing binary, missing WSL distribution, or missing corpus must produce `NOT_RUN` plus the reason and fail; it is not a silent skip.

## Goal

Pin each filesystem atom to its upstream reference: GNU coreutils (`stat`, `ls`, `cat`, `sha256sum`, `tee`, `mv`, `rm`, `mkdir`, `rmdir`, `chmod`), GNU Grep / ripgrep, GNU Sed, GNU Diffutils, and Claude Code `Edit`. A mismatch with no design line is a bug. Entries under "Whitelisted deviations" are accepted by design and are not bugs.

## Oracle harness

The reference oracle runs through WSL2 Ubuntu-24.04: bash 5.2.21, GNU grep 3.11, sed 4.9, diff 3.10, coreutils 9.4. A test invokes the real binary on the same fixture and compares the canonical result. If `wsl` is unavailable, the oracle test reports `NOT_RUN` plus the missing requirement and fails. Registered commands still perform no shell-out; the WSL call is test-only. Proof: `cargo test -p reassay-fsatoms`.

Environment note (2026-12-11): in some empty-context sandbox sessions the Rust test process cannot spawn WSL successfully, even though a standalone Rust program issuing the same `wsl.exe -d Ubuntu-24.04 -- bash -lc ...` command succeeds and `wsl.exe` from the shell finds every tool. The oracle tests then correctly report `NOT_RUN oracle parity: <tool> required` and fail; this is an environment limitation of that sandbox, not a silent skip and not a code defect. The main checkout passes the full workspace test.

GNU-oracle covered atoms: `stat`, `sha256sum`, `cat`, `ls`, `grep -F`, `tee` create/append, `sed` replace, `mv`, `rm`, `mkdir`, `rmdir`, `cp`, `touch`, `truncate`.

Not yet GNU-oracle covered: `find`/Glob, `sed_insert`, `sed_delete`, `chmod` (exec bit is `#[cfg(unix)]` and is a no-op on this runner).

The oracle test is a shadow-traffic check: the real upstream binary runs against an isolated fixture, our atom runs against the twin fixture, and canonical results are compared.

## Fuzz gate

Runs under WSL2 Ubuntu-24.04: Rust nightly 1.102.0, `cargo-fuzz` 0.13.2, clang 18 with the compiler-rt fuzzer runtime. The fuzz package lives in `fuzz/` as its own workspace and is excluded from the Windows `--workspace` gate. Seed corpus is committed under `fuzz/corpus/<target>/`; discovered inputs are persisted back into it.

| Target | Entry point | Runs / 31 s | exec/s | New units | Invariant checked |
|---|---|---|---|---|---|
| `path_containment` | `reassay_path::RelPath::parse` | 146,110 | 4,713 | 494 | Validated path never escapes root: no leading `/`, no `\`, no `:`, no empty/`.`/`..` segment; depth equals segment count; parent + file name round-trips. |
| `pyflow_compile` | `reassay_pyflow::compile` | 125,859 | 4,059 | 618 | No panic on arbitrary bytes; same source compiles to the same IR/hash twice (determinism). |
| `endpoint_parse` | `reassay_provider::Endpoint::parse` | 1,854,560 | 59,824 | 189 | No panic on arbitrary bytes; any accepted URL is `http://` with a non-empty host and no trailing slash on the path prefix. Rejected inputs return `Err` rather than panicking; bad-port and empty-host rejection are pinned by unit tests, not asserted by this target. |

Deviation vs `backend_design.md` §293: the design lists a `Program::parse` (bash subset) fuzz target and a grep pattern-compile target. The current code has no `Program` type, and grep is fixed-string only (no regex compilation), so those two fuzz targets do not exist yet.

## Provider gate (MVP local Ollama `qwen3.5:4b`)

| Target | Evidence | Status |
|---|---|---|
| Model identity | `session.create` without a model returns `qwen3.5:4b` | pass (live) |
| Real reply | one `session.send` returns non-empty content within the 120 s TTFT / 120 s completion caps; latency recorded | pass live, 2.6–5.7 s (`think: false`); see deviations. |
| Provider down | closed endpoint → `provider_unreachable`, one rejected trace, no fabricated reply | pass (RPC test against a closed port) |
| Bad reply | 200 with an unusable body → `provider_malformed` | pass (stub: empty body / missing `message.content`) |
| No silent retry | exactly one outbound connection per `session.send` | pass (stub connection counter = 1) |
| Bounded wait | silent provider → `provider_timeout` at the configured cap | pass (stub that accepts but never answers) |
| Append-only turn | one send appends exactly one user and one assistant message | pass (RPC stub test; live `session.read` shows 1 user + 1 assistant) |

Deviation: the request carries `think: false` so the local CPU model skips its reasoning chain; with the chain on, the same model can take 190–200 s and over 1000 reply tokens. The Ollama non-stream runtime holds response headers until the body is ready, so the TTFT stage also covers local generation; the caps are 120 s TTFT and 120 s completion. The adapter performs one outbound call only, with no retry loop.

## Read atoms

| Atom | Upstream reference | Wired | Parity | Note |
|---|---|---|---|---|
| `stat` | coreutils `stat` | yes | partial | Reports `kind`, `size`, `exec`, `mtime_ms`. Exec bit is `#[cfg(unix)]`; mtime is milliseconds, not upstream nanoseconds. |
| `ls` | coreutils `ls` | yes | partial | One directory, sorted by name bytes, kinds listed, cap honored. `--ignore`, `--respect-ignore` flags are not implemented. |
| `find` / Glob | GNU Findutils | yes | partial | `*` / `?` segment matching; recursive or shallow; skips `.git`/`.reassay`, symlinks; explicit limit. No path-recursive wildcard or directory traversal patterns. |
| `cat` | coreutils `cat` | yes | partial | Line/char window; trailing `\r` is stripped; UTF-8 is lossy by design. |
| `grep` | GNU Grep / ripgrep | yes | partial | Literal match, `-i`, `-r`, skips `.git`/`.reassay`, skips symlinks, match cap. `-F`, `-n`, `-A/-B/-C`, `-l/-c`, `--glob`, `--type`, `--multiline` are not implemented. |
| `diff` | GNU Diffutils | yes | partial | LCS hunk; 20k generated pairs reconstruct the new text from the old. No GNU `diff` oracle run; parity is by reconstruction, not upstream comparison. |
| `sha256sum` | coreutils `sha256sum` | yes | yes | Known digest pinned in test. |

## Write atoms

| Atom | Upstream reference | Wired | Parity | Note |
|---|---|---|---|---|
| `tee` | coreutils `tee` | yes | yes | Create/replace/append/`--expect-absent`; `--create-parents` optional. |
| `sed` Edit | GNU Sed, Claude Code `Edit` | yes | imitate GNU first-match | Decision: imitate GNU `sed 's/old/new/'` first-match; no non-unique-anchor rejection. The Claude Code unique-required contract lives in its own adapter, not in this kernel atom. |
| `sed_insert` | line/char insertion | yes | partial | 1-based line, 0-based char offset. No GNU `sed` oracle for insertion; covered by its own unit tests only. |
| `sed_delete` | range deletion | yes | partial | Offset and count clamp to the line. No GNU `sed` oracle for deletion; covered by its own unit tests only. |
| `mkdir` | coreutils `mkdir` | yes | yes | Parent must already exist; `mkdir -p` is Tier 2 repetition. |
| `rmdir` | coreutils `rmdir` | yes | yes | Empty directory only. |
| `mv` | coreutils `mv` | yes | whitelisted deviation | Never overwrites an existing destination; upstream `mv` overwrites by default. No-overwrite is the chosen design. |
| `cp` | coreutils `cp` | yes | yes | Single-file copy; never overwrites an existing target. Recursive `cp -r` still a Tier 2 composition. |
| `rm` | coreutils `rm` | yes | partial | File, symlink, empty dir; nonempty returns `not_empty`. `rm -r` missing. |
| `touch` | coreutils `touch` | yes | partial | Absent file becomes empty; existing bytes are kept (mtime update deferred, see deviations). |
| `truncate` | coreutils `truncate` | yes | yes | Cut to size, pad shorter with zero bytes. |
| `chmod` | coreutils `chmod` | yes | partial | Exec bit only (`+x`/`-x`); octal mode and other bits are out of subset. |

## Workspace / authority gaps

- `authority.takeover_write` is exposed over RPC; the internal `takeover` revokes the prior holder and the new holder can write.
- `workspace.open` and `workspace.refresh` are exposed. `open` loads the persisted mounts for a workspace and verifies each source; `refresh` rebuilds the in-memory overlay from the persisted mounts before verifying sources.

## Whitelisted design deviations

- Registered commands perform no shell-out; arbitrary `sed`/`awk`/shell scripts are rejected at parse time.
- `mv` never overwrites.
- `chmod` toggles only the executable bit.
- `grep` accepts fixed-string + `-i` only; context output and glob/type filters are deferred.
- `mtime` is reported in milliseconds, not nanoseconds.
- `cat` reads UTF-8 lossily.
- Directory byte size is platform-dependent (Windows reports 0, Linux 4096); the oracle compares directory kind only, size for regular files.
- `touch` on an existing file keeps its bytes and does not refresh mtime; coreutils updates the modified time.

## Adapter policy

- Keep one canonical atom per intent; per-vendor spellings are adapter inputs, never new kernel names.
- A special-form tool that differs per platform is kept as multiple adapters (e.g. Claude Code `Edit`, Pi `str_replace`, OpenAI `apply_patch`); do not flatten them into one implementation.
- The atom core must stay free of runtime-only assumptions so it can be ported to the target language runtimes: Rust, Go, TypeScript, Python 3 (`uv`), Java.

## Provider policy

- The model client exists to unify vendor/model APIs; reuse upstream provider abstractions instead of hand-adapting each vendor.
- Pi's model client is the reference for multi-vendor/multi-model message and response handling.
- Orca, T3 and similar upstream interfaces are reference-only; their shapes inform the seam but are not copied wholesale.

## Open gaps

1. `find`/Glob read atom: wildcard matcher + bounded recursion, not yet implemented.
2. `workspace.open` / `workspace.refresh` RPC lifecycle (deferred; `authority.takeover_write` already exposed).
3. Target language list for the portability policy above.
4. Provider seam reuse: port the Pi client contract into the Rust provider, or pull its source for comparison first.

## Anti-targets

- Do not treat coverage as parity.
- Do not whitelist a mismatch without a cited design line.
- Do not shell out from a registered command.
- Do not add a fuzzy or guessed match in `sed`.
