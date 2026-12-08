# Filesystem Tools — Build/Buy Evaluation

> Scope: items 3, 4, 7, 16, 19, 20 of the filesystem research batch. Versions and maintenance status verified 2026-12-02 against crates.io, the Go module proxy (goproxy.cn), pkg.go.dev and GitHub. Verdicts are per item: **COPY** (adopt exact lib/version), **WRAP** (adopt behind our own interface), **KEEP BESPOKE** (write it, with justification).

## Executive Summary

1. Of six candidates, four stay bespoke — the grep engine, the startup change detector, the safe-path resolver, and cp/mv — each failing on the taint/authority gate, the no-shell-out rule, or the exact-inverse requirement, not on library quality.
2. Two are wrapped: go-git v6's `.gitignore` matcher (the only Go implementation ported from git's own `wildmatch.c`, with `git check-ignore` conformance tests) and go-udiff v0.4.2 (Myers core only, behind our own hunk IR).
3. Stdlib `os.Root` (Go ≥1.25) is the security boundary, not `cyphar/filepath-securejoin`: `os.Root` is race-free and cross-platform, while securejoin's safe API is Linux-only and its portable API is self-declared unsafe.
4. No maintained Go binding to ripgrep's crates exists; the one pure-Go "ripgrep port" shells out to `git config`, which disqualifies it outright.
5. Every library below opens paths directly — none may touch the OS tree, so "wrap" always means *pure matcher/compute in, our gated bytes and our walker out*.

---

## 3. Embeddable grep engine

**Candidates.** Rust crates from the ripgrep workspace: `grep-searcher` 0.1.18, `grep-regex` 0.1.15, `grep-matcher` 0.1.10, `ignore` 0.4.35, `globset` 0.4.22 (all published 2026-11-22, `Unlicense OR MIT`, ripgrep 16.0.0, repo active 2026-11-24). Go side: `BurntSushi/rure-go` (cgo → `rust-lang/regex` C API via the `rure` crate 0.2.5); `startvibecoding/go-ripgrep` v0.0.7 (2026-08-22, MIT, "pure Go port of ripgrep").

**Findings.**

| Fact | Consequence |
|---|---|
| The crates require `edition = "2024"`, `rust-version = "1.96"` (verified in the published `Cargo.toml` of both `grep-searcher` and `ignore`). | cgo build ⇒ a pinned Rust toolchain in CI plus static libs per target (`windows/amd64`, `linux/amd64`, later `arm64`). |
| `Searcher::search_reader(matcher, impl io::Read, sink)` and `search_slice(matcher, &[u8], sink)` take an arbitrary reader — they never open a path. Only `search_path`/`search_file` do. | A gated byte source *is* composable with `grep-searcher`. This is the one real argument for the Rust route. |
| The `ignore` crate's `WalkBuilder`/`WalkParallel` do their own `opendir`/`read`/`mmap`. | The walker — where `.gitignore` precedence, binary sniffing and parallel ordering actually live — cannot be routed through the gate. Adopting `ignore` forfeits the constraint. |
| `rure-go` is a 2015-era demo ("I wrote these bindings primarily as a test case for the C API"), has no tags/modules, and covers only the regex engine — none of searcher/binary-detection/encoding/gitignore. | Not a grep engine binding; abandoned for our purposes. |
| `go-ripgrep` v0.0.7 calls `exec.Command("git", "config", "--global", "core.excludesfile")` in `pkg/ignore/ignore.go:118`. | Violates **no shell-out, ever**, and `git` is the only permitted binary and only under the hardened flag allowlist. Disqualified on that alone; also 0 importers, v0.0.x. |
| Go's `regexp` is RE2: linear-time, same algorithmic guarantee as Rust `regex`. `filesystem.md` already scopes `fs_grep` to a *finite* `rg`/`grep` profile with a closed flag allowlist. | The exotic regex surface that motivates Rust `regex` (large Unicode classes, heavy alternation) is outside our allowlist. |
| ripgrep's throughput comes mostly from parallel walking + `mmap` + SIMD `memchr`. Gating removes `mmap` (a mapped file's bytes are read outside the taint commit) and we own the walker. | The residual engine advantage shrinks to the inner loop, i.e. the part least worth an FFI boundary. |

**Recommendation.** Implement `fs_grep` natively: our walker (item 19 matcher) → gate + taint commit → `io.Reader` → literal-prefilter fast path (`bytes.Index`/`memchr`) → `regexp` for the residual. Budget the ripgrep-semantics surface explicitly rather than inheriting it: `.gitignore` precedence (item 19), binary detection (`\x00` in the first buffer, `quit` vs `convert`), encoding (UTF-16 BOM sniff + `golang.org/x/text/encoding`), line terminator handling, and `\ No newline`-style edge output. Add a benchmark gate: if `fs_grep` on a 1 GB corpus is >3× slower than `rg` for the allowlisted profile, revisit `grep-searcher` via a cgo shim that exposes `search_reader` over a callback — accepting the toolchain cost at that point, not before.

**On the parallel walker (unnamed above — it is ours).** `charlievieth/fastwalk` v1.0.14 (MIT, `go 1.21`, published 2025-09-09; source read: 43 files, `LICENSE` = MIT, `go.LICENSE` = Go's BSD for the vendored `x/tools` lineage) is the strong reference: worker pool over `filepath.WalkDirFunc`, `Config{Follow, ToSlash, Sort, NumWorkers, MaxDepth}`, `EntryFilter` keyed on the Windows `(VolumeSerialNumber, FileIndexHigh, FileIndexLow)` triple — i.e. the same `file_id` identity item 7 needs for tunnel-proof change detection. But it is **path-based by construction**: Unix reads via `syscall.Open(dirName, ...)` in `fastwalk_unix.go:24`, Windows falls back to `portableDirent` over `os.ReadDir`. Using it would re-open every directory component by name, defeating the "handles, never strings" rule from item 16. ⇒ Copy its shape (worker pool + file-key dedupe + bounded `MaxDepth`), not the package.

**Verdict: KEEP BESPOKE.** Native Go walker + gate + `regexp`; no maintained Go binding to the ripgrep crates exists, and the only pure-Go "port" shells out to `git`.

---

## 4. Diff/patch library + wire format

**Candidates.** Go: `sergi/go-diff` v1.4.5 (2026-11-17, MIT); `bluekeyes/go-gitdiff` v0.9.0 (2026-07-18, MIT); `aymanbagabas/go-udiff` v0.4.2 (2026-11-15, `BSD-3-Clause AND MIT`, zero deps, `go 1.24`); `sourcegraph/go-diff` v0.11.0 (2026-11-26); `pkg/diff` v0.0.0-20241224192749 (BSD-3); go-git v6 `plumbing/format/diff`. Rust: `similar` 3.2.1 (2026-10-24, Apache-2.0). Format: OpenAI `apply_patch` (grammar read from `codex-rs/apply-patch/src/parser.rs`).

**Findings.**

| Candidate | What it actually does | Why it cannot be the canonical layer |
|---|---|---|
| `sergi/go-diff` v1.4.5 | diff-match-patch port: char-level `DiffMain`, own `Patch` format via `PatchMake`. | Emits *its* patch dialect, not unified diff; `go-udiff`'s README calls it "no longer reliable" (issues #123/#141); go-git's own wrapper notes it is a thin shim. |
| `bluekeyes/go-gitdiff` v0.9.0 | Parses `git diff`/`git apply`-accepted patches **including binary patches**; `Apply` is *strict only*. | Does not *compute* diffs; `File.String()` is documented as "may not be the same as the original input" ⇒ cannot guarantee byte-exact output. Excellent as an **ingest validator**, wrong as an emitter. |
| `aymanbagabas/go-udiff` v0.4.2 | Copy of `golang.org/x/tools/internal/diff`: Myers, `Lines`/`Strings`, `Apply`, `ToUnified`, structured `Hunks` with `Kind`/`Content`; reproduces GNU `-0,0` empty-file quirk and `\ No newline at end of file`. | Computes and formats, but owns neither the hunk IR nor file headers/modes/rename metadata. |
| `pkg/diff` | Fine-grained `myers`/`edit`/`ctxt`/`write`. | Unmaintained-ish and self-declared "API is not yet settled"; `write/unified.go` still carries `TODO: '\ No newline at end of file'` ⇒ byte-exactness unachievable. |
| go-git v6 `format/diff` | `UnifiedEncoder` with `DefaultContextLines`, `a/`/`b/` prefixes, color config; diff core delegated to `go-xdiff`. | `go-xdiff` is **LGPL-2.1** — a license hazard for a closed local binary; encoder also drops similarity scores. |
| `similar` 3.2.1 | Myers/patience/histogram + git's indent heuristic + unified output, 269M downloads. | Rust; same cgo/toolchain cost as item 3, for a component that is not performance-critical. |

**Canonical format.** `history.diff` must be byte-exact and export as SWE-bench `model_patch`, which is `git diff` text applied by `git apply`. Therefore the **internal representation must already be a git-shaped hunk list** — `(old_path, new_path, old_mode, new_mode, is_new/is_delete/is_rename, []Hunk{old_pos, old_lines, new_pos, new_lines, []Line{Op, Text, NoEOL}})` — and export is pure concatenation, never a translation. `bluekeyes/go-gitdiff`'s `File`/`TextFragment`/`Line` types are already exactly this shape and are the natural *schema* to mirror (schema inspiration, not a runtime dependency).

**Lowering.** `apply_patch_v1` and `str_replace_editor` lower to line edits, not to hunks: `*** Update File:` + `@@ ctx` blocks → `fs_sed` line ranges; `*** Add File:` → `fs_tee`; `*** Delete File:` → `fs_rm`; `*** Move to:` → `fs_mv`. Parse the `apply_patch` grammar directly (Lark grammar is in the codex parser and is small: 5 markers + `@@`/`@@ ctx` + `+`/`-`/` ` + `*** End of File`), and note upstream parses **leniently** in practice (`PARSE_IN_STRICT_MODE = false`) — matching that leniency is a compatibility requirement, not sloppiness.

**Recommendation.** Wrap `go-udiff` v0.4.2 as the edit-script generator (`udiff.Lines(old, new)` → edits), own the hunk IR, own the emitters (git-style file header, mode/rename lines, 3-line context, `\ No newline`, `a/`/`b/` prefixes, path quoting for non-ASCII), and use `bluekeyes/go-gitdiff` v0.9.0 in **tests only** as a differential oracle (`parse(emit(x)) == x`).

**Verdict: WRAP** — `aymanbagabas/go-udiff` v0.4.2 for the Myers core; hunk IR, git/unified emitters, and vendor-edit lowering stay bespoke. `go-gitdiff` v0.9.0 is a test-only ingest oracle.

---

## 7. Filesystem change-detection at startup

**Candidates.** Hashing: `zeebo/blake3` v0.2.4 (2024-08-14, CC0-1.0, pure Go + avo-generated AVX-512/AVX2/SSE4.1/SVE2/NEON, has `Digest.Seek`); `lukechampine/blake3` v1.5.3 (2026-11-23, MIT, assembly). Detection designs: `go-git` `Worktree.Status()` (v5.19.4 / v6.0.0-beta.2, Apache-2.0); `restic/chunker` v0.5.0 (2026-06-20, BSD-2) + restic tree blobs; borg manifests; `fsnotify` v1.10.1 (2026-05-04, BSD-3).

**Findings.**

| Option | Assessment |
|---|---|
| `go-git` `Status()` | Answers "changed vs the git index", not "changed vs `last_synced_snap_id`". Also hashes with SHA-1 and walks through `go-billy`, i.e. reads the tree outside our gate. Unusable as the detector; useful only as a *cross-check* on a repo that is also a git worktree. |
| restic / borg manifests | The transferable idea, not the code: **tree-per-directory** with per-subtree content hash + size + mtime, so a restart descends only into subtrees whose hash differs. restic's repo format is restic-specific; borg is Python. Take the shape, not the library. |
| `restic/chunker` | Content-defined chunking (Rabin) — irrelevant at our granularity: our CAS unit is a whole file blob addressed by Merkle `file_trees` (~2 KB/edit per `execution_history.md`). Do not adopt. |
| `fsnotify` v1.10.1 | Windows backend is `ReadDirectoryChangesW` with an explicit `ErrEventOverflow` and an "events have likely been missed" path — a watcher is *not* authoritative even when present. v1 forbids live watching anyway. Defer. |
| blake3 in Go | Both libraries are pure Go + asm, **no cgo**. `zeebo` has `Digest.Seek` (resumable/parallel hashing) and is the more complete API; `lukechampine` is the more recently released. BLAKE3 over SHA-256 buys ~5–10× on the walk, which matters because a cold restart hashes every file whose metadata moved. |

**Design.** Startup detection is a *metadata-first, hash-on-suspect* walk, per `backend.md` §2.4: walk the mount with the item-19 matcher → for each path compare `(size, mtime, mode, file_id)` against the `last_synced_snap_id` projection → hash only where metadata disagrees **or** where the platform cannot be trusted. Reconcile as *drift*, never as overwrite: a host-modified file becomes a conflict surfaced to the human, per "no silent overwrite of host edits".

**Platform caveats to encode, not discover.**

- NTFS `mtime` is 100 ns and reliable; FAT/exFAT is 2 s — treat sub-second equality as "unknown, hash it".
- NTFS **file tunneling** can restore the original timestamp when a file is deleted and recreated with the same name within the tunnel window. Mitigate with `file_id` (volume serial + file index) from `GetFileInformationByHandle`, not timestamp alone. This is exactly the "no silent overwrite" guarantee.
- `mtime` bumps on restore: `workspace.md` already mandates `mtime = max(now, prev_mtime + 1s)` after restore — the detector must therefore compare against the *projection*, not against wall-clock heuristics.
- Reuse `fastwalk`'s `EntryFilter` key, `(VolumeSerialNumber, FileIndexHigh, FileIndexLow)` from `GetFileInformationByHandle` (`entry_filter_windows.go`), as the `file_id` column — it is the same identity that defeats tunneling and it comes free with the walk.

**Verdict: KEEP BESPOKE** (the detector); **COPY** `github.com/zeebo/blake3` v0.2.4 for hashing (fall back to `lukechampine/blake3` v1.5.3 if the CC0 dedication is unacceptable — both cgo-free). Do not adopt `go-git Status`, `restic/chunker`, or `fsnotify` in v1.

---

## 16. Cross-platform safe-path resolver

**Candidates.** `cyphar/filepath-securejoin` v0.7.0 (2026-06-18, `BSD-3-Clause AND MPL-2.0`, 740 importers); `openat2(RESOLVE_BENEATH)`; Windows `GetFinalPathNameByHandleW` + reparse checks; stdlib `os.Root`/`os.OpenRoot`.

**Version floor (verified against the per-release `api/go1.NN.txt` and release notes).** `os.OpenRoot`/`os.Root`/`os.OpenInRoot` shipped in **Go 1.24** (#67002). Go **1.25** added the methods this design depends on: `Root.Chmod`, `Chown`, `Chtimes`, `Lchown`, `Link`, `MkdirAll`, `ReadFile`, `Readlink`, `RemoveAll`, `Rename`, `Symlink`, `WriteFile`, and made `Root.FS` implement `io/fs.ReadLinkFS`. Go 1.26 and 1.27 contain **no** `os.Root` changes. ⇒ **Require Go ≥ 1.25**, not 1.24 — a 1.24-only build cannot express the rename/remove primitives in §"what `os.Root` does not cover". Toolchain on this machine: 1.27.4 / 1.26.11.

**Findings — the decisive one.** `os.Root` already implements the handle-relative, component-at-a-time walk we were going to write, and it is the only option that is both race-free *and* cross-platform:

- **Linux/Unix** (`src/os/root_unix.go`, `root_openat.go`): every component opened with `openat(parent, name, O_NOFOLLOW|O_CLOEXEC)`; symlinks are re-read and **resolved inside the root**, with `..` handled by *restarting resolution from the root fd* (never `openat(dir,"..")`), bounded by `rootMaxSymlinks = 8`, `maxSteps = 255`, `maxRestarts = 8`. This is the same guarantee `RESOLVE_BENEATH` gives, without requiring kernel ≥5.6.
- **Windows** (`src/os/root_windows.go`, `internal/syscall/windows/at_windows.go`): `NtCreateFile` with `OBJ_DONT_REPARSE`, plus `FILE_OPEN_REPARSE_POINT`, `FILE_SHARE_READ|WRITE|DELETE`, and a `GOOS=windows`-only lexical pre-clean via `GetFullPathName` against a fixed `\\?\?` prefix to detect `..` escapes; a documented fallback for pre-`OBJ_DONT_REPARSE` builds re-checks `FILE_ATTRIBUTE_REPARSE_POINT` **on the handle** after open. `Create`/`Remove`/`Rename` all go through `NtCreateFile`/`NtSetInformationFile` with `FILE_RENAME_INFORMATION_EX | FILE_RENAME_POSIX_SEMANTICS` and `FILE_DISPOSITION_INFORMATION_EX | FILE_DISPOSITION_POSIX_SEMANTICS | IGNORE_READONLY_ATTRIBUTE`.
- Documented limits (`src/os/root.go`): on Windows reserved device names (`NUL`, `COM1`) are rejected; on Unix `Chmod`/`Chown`/`Chtimes` are racy against a symlink swap but *cannot escape the root*; `Root` does not prohibit crossing bind mounts / `/proc` / device files.

**Why securejoin is not the answer.** Its own README: legacy `SecureJoin` is "**fundamentally unsafe** against attackers that can modify path components after `SecureJoin` returns", and the new safe API (`OpenInRoot`, `MkdirAll`, `Reopen`) is "**only supported on Linux**" (`openat2`/`RESOLVE_IN_ROOT`, `fsopen`/`open_tree`). We are Windows-first; the safe half does not exist there and the portable half is the unsafe half.

**What `os.Root` does *not* cover — this is our layer.** Verified by probe on this NTFS host and by reading the stdlib:

| Hazard | Observed / expected | Our obligation |
|---|---|---|
| **8.3 short names** | `dir /x` shows `VERYLO~1.TXT` for `verylongfilename_number_two_document.txt`; the FS resolves the alias transparently. | Reject any path component matching `^[^.]{1,6}~[0-9]+(\.[^.]{0,3})?$` unless the long name is confirmed via `GetLongPathName`/`FileNameInformation` on the handle. |
| **ADS** | `ads.txt:hidden:$DATA` created and read successfully; `dir /r` lists it. `os.Root`'s main `NtCreateFile` path passes `:` through — `OBJECT_ATTRIBUTES.init` only calls `NewNTUnicodeString(name)` with no colon check — while only the pre-`OBJ_DONT_REPARSE` *fallback* path rejects `:`. No upstream Go issue tracks this (the sole search hit, #43930, is an unrelated meeting-notes umbrella thread), so treat it as permanent. | Reject `:` in any component unconditionally (already required by `workspace.md` "Canonical Path Guard"). |
| **Trailing dots/spaces** | `New-Item "trail."` and `"trail "` both **created `trail`** — silent aliasing, no error. | Reject trailing `.`/space before any syscall; never rely on the OS to normalize. |
| **Reserved names** | `os.Root` rejects `NUL`/`COM1` on Windows; `isReservedName` in `filepathlite` strips at the first `.`/`:` and trailing spaces. | Keep our own check for portability of the *rule* (so Linux mounts of Windows-authored trees behave identically) and because `CON.txt` is legal since Win11. |
| **Case collisions** | NTFS is case-insensitive; `Openat` sets `OBJ_CASE_INSENSITIVE` unless `POSIX_SEMANTICS` is requested. | Snapshot/`file_trees` must key on a case-folded path on Windows/macOS, and registration must reject case-colliding siblings — already specified in `workspace.md`; the *resolver* must be the enforcement point. |
| **Canonicalization of mount roots** | `filepath.EvalSymlinks` is string-based. | Use `GetFinalPathNameByHandleW` (`VOLUME_NAME_NT`/`GUID`) on Windows and `o_path`+`/proc/self/fd` on Linux to canonicalize `meta_workspace_roots.host_path`, matching the `realpath` requirement. |

**Recommendation.** Every `fs_*` operator resolves through a single `securepath` package that (1) validates the workspace-relative path against the hazard table above *lexically*, (2) opens one `*os.Root` per mount at registration and confines all I/O to it, (3) returns `*os.File` handles, never strings, so no downstream code can re-open by path, and (4) optionally upgrades the Linux path to `unix.Openat2(..., RESOLVE_BENEATH|RESOLVE_NO_MAGICLINKS)` for `/proc` hardening.

**Verdict: KEEP BESPOKE**, implemented *on top of* stdlib `os.Root` (+ `golang.org/x/sys/windows` for `GetFinalPathNameByHandleW`/`FileNameInformation`). Do **not** adopt `cyphar/filepath-securejoin` — Linux-only where it is safe, unsafe where it is portable.

---

## 19. `.gitignore` matching in Go

**Candidates.** `go-git` v6 `plumbing/format/gitignore` (v6.0.0-beta.2, 2026-12-01, Apache-2.0); `sabhiram/go-gitignore` (pseudo-version 2021-09-23, repo last pushed 2024-02-16, MIT, 538 importers); `monochromegane/go-gitignore` (2020-06-26, MIT); `shibumi/go-pathspec` v1.3.0 (2021-10-17, Apache-2.0); Rust `ignore` 0.4.35.

**Findings.**

| Candidate | Semantics |
|---|---|
| `sabhiram/go-gitignore` | Per-line regex compilation. Carries `TODO: Handle [Rule 3]` for escaped trailing spaces, uses `strings.Trim(line, " ")` (strips *escaped* trailing spaces), has no "cannot re-include under an excluded directory" rule, no `matched_path_or_any_parents`, no `**` edge parity. Popular but not git-exact. |
| `monochromegane`, `denormal`, `shibumi` | Stale (2018–2021), unproven against git's test suite, no ancestor-exclusion model. |
| **`go-git` v6** | `pattern.go` is a **port of canonical git `wildmatch.c` at tag v2.54.0** (with a bracket-cache optimization that keeps bracket matching linear); `scope.go` adds `Scope`, which tracks *excluded-ancestor* state that a flat `[]Pattern` provably cannot express (`ReadPatterns` is now marked `Deprecated` for exactly this reason); `conformance_test.go` cross-validates against `git check-ignore` as an oracle over `t/t0008-ignores.sh` and `t/t3070-wildmatch.sh`. |
| Rust `ignore` 0.4.35 | Same lineage as `rg`, but see item 3: it owns the walk and reads the tree itself. |

**Wrapping, precisely.** `ParsePattern(p string, domain []string) Pattern`, `NewScope(base []Pattern) *Scope`, `Scope.Descend(dir []string, readOwn func() ([]Pattern, error))`, `Scope.Match(path []string, isDir bool) bool` are **pure** — they take `[]string` path components and a closure. The `billy.Filesystem` helpers (`DirPatterns`, `RootPatterns`, `ReadPatterns`) are the only I/O and we simply never call them: `readOwn` is supplied by our gated reader. This gives one matcher serving both `fs_grep` and workspace discovery, as the constraint requires.

**Two real gaps to close in our wrapper.**

1. **Case folding.** `matcher.go` is unconditionally case-sensitive — the conformance suite says so explicitly and skips case-dependent assertions on case-folding platforms. Windows/macOS `core.ignorecase=true` behavior must be layered on at the *component* level (fold the pattern and the candidate identically before `Match`), and the folded form must be the same one used for snapshot keys in item 16, or the two subsystems will disagree.
2. **Dependency weight.** Importing `github.com/go-git/go-git/v6` for one package pulls `go-billy/v6`, `x/crypto`, `x/net`, `ssh_config`, `sha1cd`, `circl` into `go.sum`, and v6 is still **beta**. Acceptable if we also want go-git for `Status` cross-checks; otherwise **vendor the three files** (`pattern.go`, `matcher.go`, `scope.go`, ~29 KB) under Apache-2.0 with a `NOTICE`, which is the same code with none of the module graph. The second option is preferable for a single-writer local binary.

**Verdict: WRAP** — `go-git` v6 `gitignore` (`ParsePattern`/`NewScope`/`Descend`/`Match` only, vendored to avoid the beta module graph), behind ReAssay's own `ignore.Matcher` interface; case-folding layer is ours. Reject `sabhiram`, `monochromegane`, `shibumi`.

---

## 20. coreutils-compatible `cp`/`mv` in Go

**Candidates.** `otiai10/copy` v1.14.1 (2025-01-05, MIT, 773 stars); `u-root` `pkg/cp` + `cmds/core/mv` (u-root active 2026-12-01, BSD-3); POSIX `mv` semantics as reference.

**Findings.**

| Candidate | Behavior |
|---|---|
| `otiai10/copy` | Defaults: `OnSymlink → Shallow` (recreates the link), `OnDirExists → merge`, `os.MkdirAll(filepath.Dir(dest), os.ModePerm)` (i.e. 0777 before umask), `Sync:false`, `PreserveTimes:false`, `PreserveOwner:false`, concurrent by default. Rich hooks, but the default posture is *merge and best-effort*, which is the opposite of an invertible operation. |
| `u-root` `pkg/cp` | `Copy`/`CopyTree` only. `copyRegularFile` uses `O_RDWR|O_CREATE|O_TRUNC` (clobbers silently, no `O_EXCL`), copies perm bits only — no times, no xattrs, no hardlink preservation, no atomic temp+rename. |
| `u-root` `cmds/core/mv` | A 40-line wrapper over `os.Rename` with `-u`/`-n`. No cross-device fallback, no symlink-vs-directory disambiguation beyond `destInfo.IsDir()`, no "same file" detection, no `mv dir dir/sub` rejection. |

**Why nothing can be adopted.** The requirement is not "copy files" but "forward op and CAS compensation op are *provably exact inverses*". That property comes from the operation's **shape**, not its implementation: `fs_mv` must be `comp.rebind_path(old → new)` and `fs_cp` must be `comp.rebind_path(new)` over a blob already `fsync`ed into CAS by `execution_history`. A library that merges into an existing directory, or truncates a destination in place, destroys the ability to write that compensation record — there is no pre-state to rebind. Every candidate also takes plain `string` paths, bypassing `os.Root` (item 16) and therefore the security boundary.

**Semantics we must own** (the POSIX edge cases the spec already names, plus the ones it does not):

- `dst` is an existing directory → target is `dst/<basename(src)>`; `dst` does not exist → rename.
- `dst` is an existing file → unlink then rename (`mv -f`), never `rename` over a live handle on Windows (`ERROR_SHARING_VIOLATION` when another process holds it without `FILE_SHARE_DELETE`; our own handles open with `FILE_SHARE_DELETE`, other processes' may not).
- `src` and `dst` are the same file → error, not a no-op.
- `mv dir dir/sub` → reject before any syscall.
- Trailing slash on `src` requires a directory; trailing slash on `dst` requires a directory.
- Cross-device (`ERROR_NOT_SAME_DEVICE` / `EXDEV`) → do **not** silently copy+unlink; in a snapshot substrate a copy-unlink is two compensable ops and must be recorded as such.
- `--` terminator and closed flag allowlist on every operator (already mandated in `filesystem.md`).

**Recommendation.** Implement both as thin compositions over `os.Root` (`OpenFile`/`Create` + `io.Copy` for payload, `Root.Rename` for the metadata-only move), emitting one `tx_log` record per primitive so `history.rollback_to` is a pointer rebind. Use `x/sys/windows.CopyFile`/`CopyFile2` behind the same interface if profiling shows the payload copy matters on Windows — the oplog does not change either way.

**Verdict: KEEP BESPOKE.** Reject `otiai10/copy` (merge-by-default, 0777 dirs, shallow symlinks) and `u-root` `cp`/`mv` (clobbering, no metadata, `Rename`-only) — none can express an exact inverse, and all bypass the path boundary.

---

## Verdict Roll-Up

| # | Item | Verdict | Adopt |
|---|---|---|---|
| 3 | Embeddable grep engine | **KEEP BESPOKE** | — (revisit `grep-searcher` 0.1.18 via cgo only behind a 3× perf gate) |
| 4 | Diff/patch + wire format | **WRAP** | `aymanbagabas/go-udiff` v0.4.2 (Myers core); `bluekeyes/go-gitdiff` v0.9.0 tests only |
| 7 | Startup change detection | **KEEP BESPOKE** | `zeebo/blake3` v0.2.4 |
| 16 | Safe-path resolver | **KEEP BESPOKE** | stdlib `os.Root` (Go **≥1.25**) + `golang.org/x/sys/windows` |
| 19 | `.gitignore` in Go | **WRAP** | `go-git` v6 `gitignore` (vendored), `Pattern`/`Scope` only |
| 20 | coreutils `cp`/`mv` | **KEEP BESPOKE** | — |

**Cross-item invariant.** Four of six end up bespoke for the same structural reason: a library that opens paths owns the read, and in ReAssay only the gateway owns the read. `go-git`'s gitignore and `go-udiff` are wrapped precisely because they are the two candidates whose core is a *pure function of bytes and path components*.
