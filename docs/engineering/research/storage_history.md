# Storage & History — Wheel Evaluation (items 1, 5, 8, 11, 22)

> Scope: assigned wheel-inventory items only. Sources checked 2026-12-02 against module proxies (`goproxy.cn`), `raw.githubusercontent.com`, upstream docs, and vendored module zips. No Go toolchain was installed on the research host, so everything below is source/proxy verification, not compile verification.

## Executive Summary

- **Item 1 → WRAP `go-git` v5.19.4.** Its `EncodedObjectStorer` is the only mature pure-Go, Apache-2.0 Git object codec that can be implemented *over* our SQLite tables; adopt the codec, reject its storage layout, keep GC bespoke.
- **Item 5 → KEEP BESPOKE.** `sqlite3session` captures *writes only* (no read-set), and no usable Go binding exists for it; copy PostgreSQL SSI's rw-antidependency matrix and FoundationDB's read/write conflict-range API shape instead.
- **Item 8 → KEEP BESPOKE (~200 LoC).** `cockroachdb/hlc` is not a standalone module and its 2024 license change plus contradictory file headers block reuse; copy the algorithm and the persisted-upper-bound guard, drop cockroach's "wait out max-offset at startup" behaviour.
- **Item 11 → KEEP BESPOKE, copy two jj op-log decisions** (full `view` snapshot per op; op-head set + 3-way view merge). Keep `tx_log` linear and derive the DAG in a rebuildable projection so Global Time Tree DDL stays unfrozen.
- **Item 22 → KEEP BESPOKE but SHRINK.** jj's op-log subsumes History-adjusting semantics with an actual correctness story, so `derived_views` should become a read-time projection and its DDL dropped or deferred out of Phase 1.

---

## 1. CAS + Merkle object store in Go

**Specified in**: `schema_and_contracts.md` §1.2 (`file_blobs`, `file_trees`, `snapshots`), `execution_history.md` §1, `filesystem.md` §1.
**Constraint**: snapshot metadata must live in the same single-writer SQLite DB; `import_from_git`/`export_to_git` must be byte-identical round-trips.

### Candidates

| Candidate | Version (2026-12-02) | License | Go | Notes |
|---|---|---|---|---|
| `github.com/go-git/go-git/v5` | **v5.19.4** (2026-12-01) | Apache-2.0 | pure Go, no cgo | Stable line. `plumbing.Hash` = `[20]byte` (SHA-1 only). |
| `github.com/go-git/go-git/v6` | v6.0.0-beta.2 (2026-12-01) | Apache-2.0 | pure Go, needs **go 1.26** | Format-aware `ObjectID` (`[32]byte` + format) → SHA-256 capable. Still beta. |
| `libgit2` + `git2go` | libgit2 v1.9.x; v2.0.0-rc.1 tagged; `git2go` **v34.0.0 (2022-10)** is the newest on any proxy | libgit2: GPL-2.0 **with linking exception**; git2go: MIT | **cgo required** | Binding is 4 years stale; libgit2 2.0 announces API/ABI breaks for SHA-256. |
| `restic` / `borg` | restic v0.20.0 (2026-11-19); borg 2.x | BSD-2 / GPL-3 | restic: Go | Content-defined chunking + own repo format; not Git-compatible. |
| `ncruces/go-sqlite3` / `modernc.org/sqlite` | v0.38.2 / v1.64.0 | MIT / BSD-3 | Go | Irrelevant here; listed because item 5 depends on the same driver choice. |

### Findings

1. **go-git is a codec, not a storage engine, and that is the point.** `plumbing/storer.EncodedObjectStorer` (v6 `plumbing/storer/object.go`) is an implementable interface: `RawObjectWriter`, `NewEncodedObject`, `SetEncodedObject`, `EncodedObject`, `IterEncodedObjects`, `HasEncodedObject`, `EncodedObjectSize`, `AddAlternate`, `EncodedObjectType`, `DeltaObject`, `Begin` (transaction), `ForEachObjectHash`, `LooseObjectTime`, `DeleteLooseObject`, `ObjectPacks`, `DeleteOldObjectPackAndIndex`, `PackfileWriter`, `PromisorPackfileWriter`, `ReadPack`. The in-repo memory backend (`storage/memory/storage.go`) is a full worked implementation of the whole `Storer` family (`ObjectStorage`, `ReferenceStorage`, `ShallowStorage`, `IndexStorage`, `ConfigStorage`, `ModuleStorage`, `ReflogStorage`) against an in-memory map. A SQLite-backed `Storer` is therefore a bounded, ~500–800 LoC adapter with a reference implementation to copy from — **no `.git` directory, no second on-disk format, no second writer.** This satisfies the stated constraint exactly.
2. **Tree encoding is Git-exact and already fsck-shaped.** `object.Tree.Encode` emits `"%o %s" + 0x00 + raw-hash` per entry, and the entry order rule is Git's real rule, not plain byte sort: `treeEntrySortName` appends `/` to directory names before comparison (`tree.go`, "Git compares tree entries as if directory names had a trailing slash"). `Tree.Validate` additionally mirrors `fsck_tree`: null-hash entries, empty names, embedded `/`, duplicates, `ErrEntriesNotSorted`, canonical mode set, and the four symlink-disguised-metadata rules. **This is precisely what item 23 (`entries_json` ordering) got wrong** — a JSON map is unordered and `tree_sha256` over `entries_json` bytes is not stable.
3. **`RepackObjects` is not the GC we need.** It requires `storer.PackedObjectStorer`, otherwise returns `ErrPackedObjectsNotSupported`, and it deletes *packs*, not individual loose/row objects. Mark-and-sweep over `file_trees` reachability stays bespoke — which the spec already says.
4. **SHA-256 vs SHA-1 is a hard schema conflict.** `file_blobs.blob_sha256 BLOB PRIMARY KEY CHECK (typeof(...)='blob' AND length(...)=32)` and `snapshots.root_tree_sha256 BLOB NOT NULL` accept 32 bytes only. Git SHA-1 OIDs are 20 bytes. Two options: (a) keep the spec's SHA-256 as the **CAS identity** and treat git OIDs as a re-derived export artifact, or (b) require SHA-256 object-format repos (`git init --object-format=sha256`) for `import_from_git`. Option (a) works on v5 and needs no beta dependency; option (b) needs v6 (v5 `plumbing.Hash` is fixed at 20 bytes) and libgit2 ≥ 2.0 for interop.
5. **Maintenance is real but thin.** go-git states it is "actively maintained by individual contributors", backed by GitSight and (since 2026) Entire; `HISTORY.md` records the source{d} bankruptcy in 2019 and voluntary maintenance through 2025. 7.9k stars, pushed 2026-12-02. Known gaps that matter to us: `apply` ❌, `cherry-pick` ❌ (removed in v6), `rebase` ❌, `revert` ❌, `merge` fast-forward only. None of those are needed for blob/tree read-write.
6. **Not found**: any third-party SQLite-backed go-git `Storer` (`pkg.go.dev` search "go-git sqlite storer" → 0 modules). We write the adapter.

### Fit vs constraint

- *Same single-writer SQLite DB*: **satisfied** by implementing `Storer` over `file_blobs`/`file_trees`/`branches` (no packfiles, no alternates, no promisor support — return errors for those methods).
- *Byte-identical round-trip*: **satisfied** only if `tree_sha256` is defined as the Git tree object hash over sorted entries, or if the raw Git tree bytes are stored. A JSON-map hash will not round-trip.
- *Reachability GC*: bespoke either way.
- *cgo / Windows*: go-git is pure Go, so the Windows+Linux story needs no toolchain gymnastics. git2go would force cgo and a stale 2022 binding.

**Verdict: WRAP — `github.com/go-git/go-git/v5` v5.19.4.** Implement `plumbing/storer.Storer` over `file_blobs` + `file_trees` + `branches`; use `object.{Blob,Tree,Commit}.Encode/Decode` and `plumbing.NewHasher` as the only Git serialization path; keep mark-and-sweep GC bespoke; add a property test asserting `import_from_git → history.commit_batch → export_to_git` is byte-identical. Do **not** take v6 beta, and do **not** take libgit2/git2go. Fix `tree_sha256` to be hash-of-sorted-`(mode,name,child_hash)` so it equals the Git tree OID.

---

## 5. OCC validation mechanism

**Specified in**: `concurrency.md` §3 (typed predicates, two-phase protocol), `schema_and_contracts.md` §1.4 (`staged_reads`), `backend.md` §2 item 3.
**Constraint**: single-writer SQLite; predicates are OS-path-scoped, not row-scoped; must catch negative absence reads.

### Candidates

| Candidate | Status | License | Go | Verdict on applicability |
|---|---|---|---|---|
| SQLite **session extension** (`sqlite3session`) | Part of SQLite since 3.13.0 (2016); needs `-DSQLITE_ENABLE_SESSION -DSQLITE_ENABLE_PREUPDATE_HOOK` | Public domain | **No usable binding** | Records **writes only**. No read tracking. Wrong tool. |
| PostgreSQL **SSI** (`SIREAD` predicate locks, rw-antidependency) | Current, documented in `transaction-iso.html` | PostgreSQL License | N/A (server) | Conflict-*rule* source, not embeddable. |
| FoundationDB **conflict ranges** | Current (v7.x/8.x API docs) | Apache-2.0 | `apple/foundationdb` bindings | Right *API shape*; wrong engine (needs a cluster). |
| Build-system input digests (Bazel action cache, `redo`) | Current | — | — | Solves "did inputs change since X", i.e. exactly `WritesSince`. |
| `BEGIN IMMEDIATE` + `PRAGMA data_version` | Current | Public domain | yes | Coarse "somebody else committed" only — no per-path granularity. |

### Findings

1. **The session extension cannot do OCC.** It records INSERT/UPDATE/DELETE into a *changeset*, which you later `sqlite3changeset_apply` to another database with the same schema, and can `invert` or `rebase` (`sqlite3rebaser_*`). There is **no read-set capture anywhere in the API** — the documented limitation list is about PKs, WITHOUT ROWID, and virtual tables, never about reads. A session changeset answers "what did I write", never "what did I read". Our Phase-2 check is `(ReadSet ∪ WriteSet) ∩ WritesSince = ∅`; the read half is unrepresentable.
2. **No Go binding exists, and the drivers diverge.** `mattn/go-sqlite3` v1.14.53 ships the amalgamation *with* the session code (`sqlite3-binding.c` contains 4 occurrences of `SQLITE_API int sqlite3session_…`) but **never defines `SQLITE_ENABLE_SESSION`** in any `.go` file (0 occurrences) and exposes no Go API — you would have to add a cgo shim. `ncruces/go-sqlite3` v0.38.2 (WASM) has no session package at all. `modernc.org/sqlite` v1.64.0 is compiled **with** `-DSQLITE_ENABLE_SESSION -DSQLITE_ENABLE_PREUPDATE_HOOK` but only exposes raw `libsqlite3.Xsqlite3session_*` symbols, and inconsistently across targets (e.g. `sqlite3session_create` appears in `sqlite_windows.go` and one `sqlite_g_*.go` group, while `sqlite_linux_amd64.go` has none of `create/attach`). That is a maintenance trap, not a dependency.
3. **`PRAGMA data_version` is a connection-local change counter**, different for every connection even when the DB is identical, and unchanged for commits on the same connection (verified in SQLite docs). It detects "another writer committed", not "path `p` changed". Useful as a cheap Phase-1 short-circuit; useless as the validator.
4. **The prior art that actually transfers is the conflict *matrix*, not the engine.** PostgreSQL SSI's contribution is the rw-antidependency edge set plus the observation that read locks must outlive the reader's commit until overlapping rw transactions finish — which maps 1:1 onto our `staged_reads.expires_at_ms` and the rule that a *reader's* predicate survives past its own commit. FoundationDB's `fdb_transaction_add_conflict_range(READ|WRITE)` is the exact API shape our typed predicates need: *declare* a range you read (including a range you read and found empty) without performing the read, so the DB can conflict it later. Copy that shape; `DirListing` vs `ContentRead` vs `GlobMatch` become three range kinds.
5. **Negative absence reads are the known break point in every homegrown OCC.** FDB handles them by making the *absence* a read conflict range over the key interval where the key would have been. We have no key interval — we have an OS path — so the equivalent is: record `ContentRead(os_path)` even (especially) when `fs_cat`/`fs_sed` returned `ENOENT`, and make every create (`fs_tee` on a new path) conflict with that predicate. The spec already requires "including negative absence reads" in Phase 1; that sentence is the whole feature.

### Fit vs constraint

- *Single-writer SQLite*: the session extension's own value proposition (apply my changeset to *another* DB) is dead in a single-writer world; its only salvageable use is post-hoc audit, not validation.
- *OS-path predicates*: unrepresentable in any candidate; `staged_reads.predicates_json` + a Go conflict matrix is the only option.
- *Cost*: the bespoke part is ~1 conflict table + ~1 SQL range query over `tx_log`/`file_trees` diffs, and it is the correctness heart of Reversible-first. It deserves hand-written negative tests, not a library.

**Verdict: KEEP BESPOKE.** Do not take the SQLite session extension (write-only, no Go binding, per-target symbol drift). Port the conflict matrix verbatim from PostgreSQL SSI rw-antidependency rules, adopt FoundationDB's "declare a read range without reading it" API shape for the three predicate kinds, and make the negative-absence case a first-class `ContentRead` recorded on `ENOENT`.

---

## 8. HLC library in Go

**Specified in**: `concurrency.md` §1, `schema_and_contracts.md` (every `hlc_wall_ms`/`hlc_counter` pair, `UNIQUE (hlc_wall_ms, hlc_counter)`).
**Constraint**: monotonic `(wall_ms, counter)` with skew guards, mappable onto a SQLite `UNIQUE` column pair with retry-on-constraint.

### Candidates

| Candidate | Version | License | Go | Assessment |
|---|---|---|---|---|
| `cockroachdb/hlc` | **does not exist as a module.** Lives at `pkg/util/hlc` inside `github.com/cockroachdb/cockroach` (v19.2.12+incompatible, 2021) | repo: **CockroachDB Software License** (source-available, not OSI) since 2024 | yes, but importing drags the monorepo | Not importable as a library. |
| `github.com/cockroachdb/cockroachdb-parser/pkg/util/hlc` | v0.25.2 (2025-06-05) | repo `LICENSE` = Apache-2.0, **but every source file header says "governed by the CockroachDB Software License included in the /LICENSE file"** | yes | Vendored fork; contradictory licensing; pulls `apd/v3`, `errors`, `redact`, `pgcode`, `pgerror`, `timeutil`, `tracing`. |
| `lafikl/hlc` | last push 2017-07-03 | BSD-3 | yes | Abandoned, no skew guard. |
| `glycerine/hlc` | v0.3.3, pushed 2026-01-24 | BSD-3 (Go-style) | yes | 251 LoC, `HLC int64` packed; `CreateSendOrLocalEvent` / `ReceiveMessageWithHLC`. No persisted upper bound. |
| `olekukonko/hlc` | pushed 2026-11-28 | MIT | yes | 244 LoC, packs `(wall48, counter16)` into `uint64` — **16-bit counter** and loss of `int64` wall ms; no `MaxOffset` concept. |
| `anaregdesign/lantern/core/hlc` | v0.21.4 (2026-11-18) | MIT | yes | Closest to what we need: `DefaultMaxSkew = 500ms`, `ErrSkewExceeded`, `RestoreFloor`, explicit skew guard. **But the module path does not resolve** (`goproxy.cn` returns not found for both `.../lantern` and `.../lantern/core`), 4 importers. |
| `github.com/brunoga/deep/v6/crdt/hlc` | v6.7.0 (2026-09-08) | Apache-2.0 | yes | CRDT sub-package; unknown skew semantics. |

### Findings

1. **The library named in the wheel inventory does not exist as an importable Go module.** There is no `github.com/cockroachdb/hlc`; `go get` fails at `git ls-remote`. The only way to get Cockroach's implementation is to import the whole `cockroach` monorepo, or to take `cockroachdb-parser`'s vendored copy — whose files are headed with the restrictive CockroachDB Software License while the repo `LICENSE` is Apache-2.0. That contradiction is a legal blocker for a product, regardless of technical fit.
2. **Cockroach's semantics are wrong for a desktop agent anyway.** Its strict-monotonicity-across-restart guarantee is implemented by **waiting out `maxOffset` at process startup** before serving requests (`ensureClockMonotonicity`), plus optional periodic persistence of the HLC upper bound (`server.clock.persist_upper_bound_interval`, disabled by default). A local-first desktop app cannot stall its UI for a skew window on every cold start. Also: `Timestamp.WallTime` is **nanoseconds** and `Logical` is `int32`; our schema is `hlc_wall_ms INTEGER` + `hlc_counter`, so every call site needs a unit conversion.
3. **What we actually need is smaller than any candidate.** Single writer, single process, no cross-node message exchange → HLC degenerates to: `now = max(wall_ms, last_wall_ms); counter = (now == last_wall_ms) ? last_counter+1 : 0`. The only genuinely non-trivial parts are (a) persisting an upper bound so a backwards clock step after restart cannot issue a duplicate `(wall_ms, counter)`, and (b) a **policy** for what to do when the OS clock jumps backwards.
4. **The policy is the design decision, and no library gives it to us.** Cockroach waits (unacceptable UX). The alternative that fits `single-writer + UNIQUE(wall_ms, counter)` is *logical dominance*: on a backwards jump, do **not** rewind — keep issuing `(persisted_upper_bound.wall_ms, counter++)`, and record `clock_regression_ms` as a diagnostic span event. Correctness then depends only on the `UNIQUE` constraint + retry loop, not on clock monotonicity. This must be written down; it is the whole reason to own the code.
5. **`UNIQUE (hlc_wall_ms, hlc_counter)` retry loop is 5 lines** and belongs next to the `BEGIN IMMEDIATE` batch commit, not inside a clock library: on `SQLITE_CONSTRAINT`, drop the cached clock to the row that collided, bump counter, retry once.

### Fit vs constraint

- *Map onto UNIQUE column pair*: every candidate returns a single `uint64`/struct that we would have to unpack into two INTEGER columns anyway; `olekukonko` and `glycerine` pack into 64 bits and would force schema concessions.
- *Skew guards*: only lantern models a `MaxSkew` ceiling, and it is not consumable.
- *License*: the only production-grade implementation is license-encumbered.

**Verdict: KEEP BESPOKE (~150–250 LoC, plus tests).** Copy the *algorithm* from Kulkarni et al. and the *guard shape* from Cockroach (`MaxOffset` ceiling, persisted upper bound, `ClockTimestamp`/`Timestamp` separation), but implement locally with three deltas: millisecond `int64` wall clock matching the DDL, persisted upper bound read in the same `BEGIN IMMEDIATE` as the first batch commit, and logical-dominance on backwards clock steps instead of startup waiting. Do not depend on `cockroachdb/*` in any form.

---

## 11. Version-graph / op-log data model

**Specified in**: `trace.md` §1 (view 3, "Global Time Tree"), `frontend.md` §6, `schema_and_contracts.md` (`branches`, `snapshots`, `tx_log`, `workspace_copy_mounts`, `derived_views`).
**Constraint**: Global Time Tree is still unspecified; DDL should not over-freeze. Must represent irreversible no-op tx nodes, fork/copy-mount edges, session overlays.

### Candidates

| Candidate | Version | License | Go | Assessment |
|---|---|---|---|---|
| **Jujutsu (jj)** op-log | jj **v0.47.1** (2026-11-05); `jj-lib` and `jj-core` crates published, 614k downloads | Apache-2.0 | **Rust only**, no Go | Best structural match; reference only. |
| Git DAG via `libgit2` revwalk | libgit2 v1.9.x / v2.0.0-rc.1 | GPL-2.0 + linking exception | via git2go (stale, cgo) | Commits cannot express a tree-unchanged tx node. |
| **Sapling** | current monorepo | **GPL-2.0** | no | Prior art only; license excludes linking. |
| **Dolt** | v2.7.8 (2026-11) | Apache-2.0 | Go, but it *is* a SQL server, not a lib | Commit graph over prolly trees; history rewrite via `dolt_rebase`. |

### Findings

1. **jj's op-log is the right shape, and it validates the spec's instinct while invalidating part of the DDL.** Per the upstream docs: each operation object contains (a) a **full snapshot of the repo state at the end of the operation** — the "view" object, holding bookmark/tag/git-ref targets, the set of heads, and the working-copy commit per workspace — plus (b) pointers to the immediately-preceding operation(s), and (c) metadata (timestamps, username, hostname, description). Operation and view objects are stored **content-addressed, exactly like Git commits**, and the current head is a *file whose name is the operation ID*, written then the old one removed, which is what makes the transaction atomic.
2. **No-op nodes are native, not a special case.** An operation that changes nothing still produces a view identical to its parent's; it is a normal DAG node. That is exactly our `is_reversible = 0 AND new_snap_id = base_snap_id` irreversible marker — but as a *node in the graph*, not a flag on a row.
3. **Divergence is materialized, not rejected.** When jj finds multiple op-log heads it does a **3-way merge of the view objects** against their common ancestor (possibly several merges), and records conflicts *inside the resulting view* (e.g. a bookmark "moved from A to B or C"). This is how jj gets lock-free concurrency without lock files. **Our single-writer SQLite removes the concurrency motivation, but keeps the modelling benefit**: a copy-mount fork and a session overlay are naturally "two views of the same base that coexist", which is precisely a merged view with recorded divergence.
4. **`tx_log` must stay linear.** `tx_log` has `tx_seq INTEGER PRIMARY KEY AUTOINCREMENT`, `UNIQUE (hlc_wall_ms, hlc_counter)`, and `CREATE UNIQUE INDEX uq_tx_log_reversible_base ON tx_log(branch_id, base_snap_id) WHERE is_reversible = 1`. That last index is an *assertion of linearity per branch* (one reversible commit per `(branch, base)`), and it is load-bearing for `ErrStale` semantics. Adding DAG columns to `tx_log` would fight it. The DAG belongs in a **projection** that is cheap to rebuild from `tx_log` + `snapshots.parent_snap_id` + `workspace_copy_mounts`, not in the append-only canonical log.
5. **Dolt is a negative signal, not a candidate.** It is Apache-2.0 Go, but its history model is a SQL server's commit graph over prolly-tree tables; the rebase machinery is exposed as *SQL system tables* (`dolt_rebase` exists only while an interactive rebase is in progress, on the branch being rebased). There is no reusable library boundary.
6. **The DDL is already over-frozen in one place.** `derived_views` carries `derived_snap_id` with a FK into `snapshots`, plus `ACTIVE/DISCARDED/ADOPTED` — that commits to *materializing* rewritten snapshots, which is the expensive half and the one with no correctness contract (see item 22). `branches`, `snapshots.parent_snap_id`, and `workspace_copy_mounts` are the minimal set the Global Time Tree actually needs.

### Fit vs constraint

- *Irreversible no-op nodes*: representable today (`is_reversible = 0`, `new_snap_id = base_snap_id`, `descriptor_json`) — jj confirms this is a node property, so the graph projection must emit nodes for them, not filter them.
- *Fork / copy-mount edges*: `workspace_copy_mounts(source_snap_id → branch_id)` is sufficient as an edge source; no new DDL needed.
- *Session overlays*: `trace_span_*` already carries `session_id`/`context_id`; jj's "working-copy commit per workspace" is the analogue and argues for **one** timeline source, consistent with `trace.md`'s own rule.
- *Do not over-freeze*: satisfied by the projection approach — the canonical tables are already validated executable in `:memory:`, and the graph becomes a pure read model that can churn freely.

**Verdict: KEEP BESPOKE**, with two decisions copied from jj: (a) model the time tree as **op nodes carrying a full state view**, so no-op/irreversible nodes and overlays are ordinary nodes; (b) keep the **head set + mergeable view** concept, which gives fork/copy-mount without new DDL. Keep `tx_log` linear and append-only; build the DAG as a **rebuildable read projection** over `tx_log` + `snapshots.parent_snap_id` + `workspace_copy_mounts` + `trace_span_*`, and do not add graph columns to canonical tables. Sapling is GPL-2.0 (prior art only); Dolt and libgit2 revwalk are rejected as non-libraries for this purpose.

---

## 22. History-rewriting prior art

**Specified in**: `concurrency.md` §2 (History-adjusting, manual opt-in), `schema_and_contracts.md` §1.2 (`derived_views`), `frontend.md` §9 (no UI).
**Constraint**: the mode is explicitly "not a correctness guarantee" and out of Phase-1 scope.

### Candidates

| Candidate | Status | License | Go | Assessment |
|---|---|---|---|---|
| **jj op-log** (`jj op log/undo/restore/revert`, `--at-op`) | v0.47.1, actively developed | Apache-2.0 | no | **Subsumes the semantics** with a correctness story. |
| `git replace` (`refs/replace/*`) | Long-stable, in git core | GPL-2.0 | via go-git? **not supported** | Object-level aliasing; ignored by prune/pack/fsck reachability. |
| `git filter-repo` | Maintained; recommended by the git project over `filter-branch` | not verified here — **do not vendor** | Python CLI | Batch rewrite tool, not a model. |
| **Dolt** `dolt rebase` / `dolt_rebase` | Current (v2.7.8) | Apache-2.0 | Go server | Interactive-rebase semantics, exposed as SQL. |
| Event-sourcing projection rebuild | — | — | — | The pattern we actually want. |

### Findings

1. **jj has already solved the problem we are hedging on.** Because *every* mutation is an operation and the op-log is content-addressed with a mergeable view, "rewrite history" is not a special mode: `jj op revert <op>` is itself a new operation, `jj op restore` is a new operation, and `--at-op` loads the repo at any past operation without snapshotting the working copy. There is no `derived_views` analogue, no `ADOPTED` state, and **no undefined behaviour** — because nothing is rewritten; a new node asserts a new view. Our History-adjusting mode reimplements the same feature as a mutable side table with a `base_snap_id` compare-and-swap (`ErrStale` if the branch moved) and an explicit "possible UB" disclaimer.
2. **`git replace` is the cautionary tale, not the template.** It aliases objects via `refs/replace/<sha>` and is honoured by most commands but **not by reachability traversal (prune, pack transfer, fsck)** — Git's own docs call out `--no-replace-objects` / `GIT_NO_REPLACE_OBJECTS` as the escape hatch. That is exactly the split-brain hazard our `derived_views` would reproduce: a rewritten view that the canonical store does not agree with. Copy nothing from it.
3. **`derived_views` currently commits to materialization.** Columns are `base_branch_id`, `base_snap_id`, `derived_snap_id` (FK → `snapshots`), `plan_json`, `status ∈ {ACTIVE, DISCARDED, ADOPTED}`, plus HLC. Adopting a view must assert `branches.head_snap_id == derived_views.base_snap_id` inside `BEGIN IMMEDIATE`. Storing `derived_snap_id` means writing real `file_trees`/`snapshots` rows for a history that may never be adopted — i.e. paying the CAS cost, and adding reachable-but-unreferenced trees that the mark-and-sweep GC must then reason about.
4. **Event-sourcing is the cheaper implementation.** If a view is `plan_json` applied over an immutable `tx_log` prefix, it is a **pure function** and can be computed at read time (or cached in a non-canonical table). Then `ADOPTED` is not a status mutation on an append-only table (which the immutability triggers would forbid anyway) but a *new* `tx_log` row whose `descriptor_json` names the plan. That collapses `derived_views` to: `view_id, wp_id, base_snap_id, plan_json, created_hlc` — no FK into `snapshots`, no status machine.
5. **Scope discipline.** `backend.md` §3 lists "History-adjusting (causal-adjustment) concurrency mode — Reversible-first only" under *explicitly not built yet*, and `frontend.md` §9 gives it no UI. A table with no writer, no reader, no UI, and no correctness contract is pure schema debt; every future migration must carry it.

### Fit vs constraint

- *"Could subsume the mode"*: **yes.** jj's model does not merely subsume it; it supersedes it with stronger guarantees at lower cost.
- *"No correctness guarantee / out of Phase-1 scope"*: argues for **removing the DDL now** and re-adding it only if a real use case appears — which is the same threshold `workflow.md`/`experiment.md` already apply to themselves.
- *Immutability triggers*: `tx_log` rejects UPDATE/DELETE at the DB layer, so any `ACTIVE→ADOPTED` transition on an append-only history table is already architecturally inconsistent.

**Verdict: KEEP BESPOKE — but shrink it to a read-time projection and defer the DDL out of Phase 1.** Concretely: drop `derived_views.derived_snap_id` and the `ACTIVE/DISCARDED/ADOPTED` machine; if the mode is revived, express adoption as a normal `tx_log` commit whose `descriptor_json` carries the plan (jj's "an operation that asserts a new view"), and compute the rewritten view on read. Take no code from `git replace`, `git filter-repo`, Dolt, or Sapling; take the *model* from jj's op-log, which is already the recommendation for item 11.
