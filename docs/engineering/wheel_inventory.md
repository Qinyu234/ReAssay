# Wheel-Reinvention Risk Inventory

> **Scope**: Every place ReAssay specifies a bespoke mechanism where a mature library, protocol, format, or tool plausibly already exists. "Suspected wheel" is a best guess to be verified by search — not a decision.
>
> **Ratings**: **HIGH** = correctness or security risk if hand-built, or ecosystem lock-out that is expensive to reverse. **MEDIUM** = real but contained build cost; a library exists, but bespoke has a stated justification. **LOW** = bespoke is defensible; verify and move on.
>
> **Copy-vs-build**: *Copy outright* (use the artifact as-is) · *Wrap existing lib* (thin adapter, own the contract) · *Keep bespoke* (justification recorded).

---

## Summary Table (ordered by risk)

| # | Component | Inventing | Suspected wheel | Risk | Recommendation |
|---|---|---|---|---|---|
| 1 | CAS blob store + Merkle snapshot model — `schema_and_contracts.md` §1.2, `execution_history.md` §1 | Content-addressed blob store with Merkle directory trees, GC, and reachability sweep | Git's object model (`git hash-object`/`cat-file`/`fast-import`), `libgit2`, `go-git`; `restic`/`borg` chunker+CAS; `casync`/`desync`; IPFS/IPLD layouts | **HIGH** | ✅ **RESOLVED — WRAP `go-git` v5.19.4** (`research/storage_history.md`): implement its `EncodedObjectStorer` over our SQLite tables — adopt the codec, reject its storage layout, keep GC bespoke. Fixed a real schema bug: `file_trees.entries_json` must be canonically sorted by Git's tree-entry rule (dirs sort as if trailing `/`) or `tree_sha256` can never equal a Git tree OID. Git = storage/interop layer only, never the truth source (content-hash identity, no trustworthy total order — HLC sovereignty stays in `tx_log`) |
| 2 | Declarative shell-subset grammar + allowlist filter — `filesystem.md` §3, `../reference/instruction_catalog.md` §6.2 | A zero-scripting shell grammar, canonical AST, and per-operator rewriting/template rules | `mvdan.cc/sh/v3/syntax` (named), Tree-sitter-bash, `google/shlex`, `shellwords`; **but** the *semantic* layer has no wheel: `shellfirm`, `bashlex`, `bash-ast` | **HIGH** | ✅ **RESOLVED — COPY parse layer, KEEP BESPOKE the boundary** (`research/protocol_authority.md`): `mvdan.cc/sh/v3/syntax` v3.15.0 + `github.com/gowebpki/jcs` v1.0.2 are correct and actively hardened; the allowlist filter and AST normalization pass have no off-the-shelf equivalent and ARE the security boundary |
| 3 | `fs_grep` / `fs_sed` / `fs_sed_r` semantics — `filesystem.md` §2, Tier 1 | Own implementations of grep-family search, sed-family substitution, and line-range read across Windows+Linux | `ripgrep` as a library (`grep-searcher`, `grep-regex`, `ignore` crates), `BurntSushi/ripgrep` internals, Go `regexp`, `rsc.io/quote`; reject `regexp2` / PCRE-style backtracking; `sed` engine: `rsc.io/sed`-class, `mvdan/sh` — no mature embeddable sed | **HIGH** | ✅ **RESOLVED — KEEP BESPOKE** (`research/filesystem_tools.md`): no maintained Go binding to ripgrep crates exists; the one pure-Go port shells out to `git config` — disqualified. Taint gate owns the read regardless: matcher-in/gated-bytes-out. `sed` restricted to a *declared* substitution subset |
| 4 | Edit lowering / `apply_patch` / diff representation — `session.md` §2, `filesystem.md` §2, `schema_and_contracts.md` §4 | Model-emitted patch → line-level `fs_sed`/`fs_tee` lowering, plus hunk representation for `history.diff` and `model_patch` export | Unified diff (POSIX/GNU diffutils format), `difflib`/Myers, `go-diff`, `@pierre/diffs` (already licensed), `patch`/`git apply`, OpenAI `apply_patch` spec, `similar` (Rust) | **HIGH** | ✅ **RESOLVED — WRAP** `go-udiff` v0.4.2 (**Myers core only**) behind our own **git-shaped hunk IR** (`research/filesystem_tools.md`): `model_patch` is `git diff` text applied by `git apply`, so the IR must already be git-shaped (export = concatenation); `bluekeyes/go-gitdiff` as schema/test oracle only. Anchor-validation policy stays bespoke; upstream `apply_patch` parses leniently (`PARSE_IN_STRICT_MODE = false`) — a compat requirement |
| 5 | OCC two-phase `(ReadSet ∪ WriteSet)` validation — `concurrency.md` §3 | Typed predicate conflict detection on OS paths, plus commit-time revalidation, over single-writer SQLite | SQLite `BEGIN IMMEDIATE` + `PRAGMA data_version`; SQLite **session extension** (`sqlite3session` changesets); PostgreSQL SSI (already cited); FoundationDB conflict ranges; `badger`/`bbolt` txn models; STM literature | **HIGH** | ✅ **RESOLVED — KEEP BESPOKE** (`research/storage_history.md`): the premise is void — `sqlite3session` captures **writes only** (no read-set anywhere in its C API) and no usable Go binding exists (`modernc.org/sqlite` exposes symbols inconsistently per-OS). Salvage the *conflict matrix* (PostgreSQL SSI rw-antidependencies) and the *API shape* (FoundationDB conflict ranges), not the engine |
| 6 | OTel `trace_span_*` tables — `traceability.md` §2, `schema_and_contracts.md` §1.5 | A hand-rolled span/event schema inside SQLite with custom attributes, plus a future OTLP exporter | **OTLP** wire protocol; OpenTelemetry Go SDK + `otlptracefile`/`otlphttp` exporters; `sqlite` span exporters (e.g. `otel-sqlite`, `sqlitespanstore`); Jaeger/Phoenix/Langfuse as inspectable backends; GenAI semantic conventions (already cited) | **HIGH** | ✅ **RESOLVED — WRAP `go.opentelemetry.io/otel/sdk` v1.47.0 via a custom `SpanProcessor`, NOT a `SpanExporter`** (`research/observability_ai.md`): an exporter only sees *ended* spans — it cannot populate `trace_span_starts` and would erase the in-flight evidence `WaitingTool` recovery depends on. GenAI semconv is unstable (`semantic-conventions-genai v0.1.0`, breaking renames, all attributes `Development`) → `gen_ai.*` keys become a **pinned ReAssay constant table**, never a transitive dep |
| 7 | Restart snapshot diff / drift reconciliation — `workspace.md` §1, `execution_history.md` §1 | "Lightweight snapshot comparison against the OS tree on startup" to detect external edits | `git status`-equivalents; filesystem watchers (`fsnotify`, `watchman`, `ReadDirectoryChangesW`, `inotify`); `restic`/`borg` scan+diff; `mtime`+size+hash manifests; `dirty`/`fclones` | **HIGH** | ✅ **RESOLVED — KEEP BESPOKE** (`research/filesystem_tools.md`): walk+hash pipeline is ours — the taint gate owns every read, and no library walk can interpose our per-file authority check; reconcile policy bespoke as planned; no live watcher in v1 stands |
| 8 | HLC implementation — `concurrency.md` §1 | A 2-tuple `(wall_ms, counter)` hybrid logical clock with `UNIQUE` ordering and cross-process propagation | `cockroachdb/hlc` (Go), `golang.org/x/...` HLC ports, `uulid`/`cuid2`-class monotonic IDs, `sony/sonyflake`, Cassandra/Spanner TrueTime analogues; **ULID/UUIDv7** for monotonic wall-clock IDs | **MEDIUM** | ✅ **RESOLVED — KEEP BESPOKE (~200 LoC)** (`research/storage_history.md`): `cockroachdb/hlc` is **not an importable Go module** (non-OSI-licensed monorepo package, contradictory file headers). Copy the *algorithm* + persisted-upper-bound guard; drop cockroach's wait-out-max-offset-at-startup behaviour |
| 9 | JSON-RPC 2.0 envelope + CSRF/DNS-rebinding hardening — `schema_and_contracts.md` §3, `backend.md` §2 | Own envelope validation, `Host`/`Origin` allowlist, per-boot admin token, SSE notifications | **MCP SDK** (`modelcontextprotocol/go-sdk`, `@modelcontextprotocol/sdk`) — already required for agent clients (stdio), so the envelope is duplicated; JSON-RPC libs (`go-jsonrpc`, `sourcegraph/jsonrpc2`); `gorilla/csrf`; `rs/cors` | **MEDIUM** | ✅ **RESOLVED — WRAP MCP Go SDK for the agent plane, KEEP BESPOKE the UI plane** (`research/protocol_authority.md`): `mcp.AddReceivingCustomMethod` genuinely solves one-dispatch-table across stdio + Streamable HTTP + legacy SSE; but the SDK cannot serve a non-MCP browser UI (no `initialize`, no `Mcp-Session-Id`) → UI plane stays a thin bespoke JSON-RPC/SSE handler sharing the same dispatch table behind `http.CrossOriginProtection` + per-boot admin token |
| 10 | Provider adapter layer — `session.md` §3, `backend.md` §1, `schema_and_contracts.md` §4 | Canonical block IR, per-wire lowering, `thinking_effort` per model, opaque-block replay gating | Pi `packages/ai`, OpenCode adapters (**already declared copy source**), plus `langchaingo`, `go-openai`, `anthropic-sdk-go`, `google-genai`, Vercel AI SDK, `llm` (Simon Willison) | **MEDIUM** | ✅ **RESOLVED — WRAP both adapter layers** (`research/observability_ai.md`): Pi (`pi-ai 1.7.0`, pinned `e00d10b5`) + OpenCode (`@opencode/ai 2.4.3`, pinned `d4cdd456`), both MIT, jointly cover the full wire matrix incl. per-model `thinkingLevelMap` and opaque replay. The TS→Go boundary rules out COPY — upstream is kept as an **executable fixture**, not a dependency. Narrowing: Pi already implements the `opaque_origin_tag` *policy* (`(provider, api, model)` equality); ReAssay's real additions are the **storage split** and the **send-reservation guard** only |
| 11 | Global Time Tree data model — `traceability.md` §1, `frontend.md` §6 | A cross-object version graph (branches, forks, copy mounts, sessions, spans) with lane layout and HLC-based x-axis | Git DAG + `libgit2` revwalk, `dagre`/ELK (already licensed), `@xyflow/react` (already licensed), `git log --graph` semantics, `dagre-d3`; **Jujutsu (jj)** operation-log DAG and **Sapling** are close prior art | **MEDIUM** | ✅ **RESOLVED — KEEP BESPOKE, copy two jj op-log decisions** (`research/storage_history.md`): full `view` snapshot per op; op-head set + 3-way view merge. `tx_log` stays linear; the DAG is a **rebuildable read-time projection** so Global Time Tree DDL stays unfrozen |
| 12 | `exec_tickets` / `principal_token` — `authority.md` §1, `schema_and_contracts.md` §1.4 | Turn-scoped opaque tokens, single-use hashed execution tickets, immutable vertical grant attenuation | **Macaroons** (attenuation is literally the core feature), **Biscuit** (Rust/Go, has attenuation + Datalog policies), `go-capability`, JWT/`paseto` with scopes, OAuth2 token exchange (RFC 8693); capability literature (Miller) already adjacent | **MEDIUM** | **Wrap existing lib**: Biscuit or macaroon gives attenuation, expiry, and revocation *for free* and is auditable; the bespoke `session_grants` lattice then becomes a policy compiler, not a token format | ✅ **RESOLVED — KEEP BESPOKE** (`research/protocol_authority.md`): every capability-token scheme is **rejected** — Biscuit/macaroon/PASETO/JWT/RFC 8693 all buy stateless offline verification and NO single-use enforcement, the exact two properties ReAssay does not need and cannot do without. `principal_token` + `exec_tickets` is a stateful reference-token design and is strictly safer here |
| 13 | `context_send_reservations` idempotency / anti-double-billing — `schema_and_contracts.md` §1.3, `concurrency.md` §3 | Pre-egress reservation with partial unique index, expiry, startup recovery of `IN_FLIGHT` rows | Idempotency-key patterns (Stripe), `outbox`/`inbox` patterns, `temporalio` activity idempotency, `river`/`asynq` job dedupe, `pgmq`; SQLite partial-index idiom is standard | **MEDIUM** | ✅ **RESOLVED — KEEP BESPOKE, three spec gaps FIXED in DDL** (`research/protocol_authority.md`): (a) `UNKNOWN_INTERRUPTED` moved INSIDE the partial-index predicate (double-bill hole closed); (b) retry-with-same-key specified as replay-of-stored-outcome + `payload_jcs_sha256` mismatch rejection; (c) lease renewal during streaming + expiry sweeper specified |
| 14 | Virtualization / pagination for trace views — `frontend.md` §1, §6.2 | Windowed fetch by HLC range, 2–3k node budget, density ribbons, lazy per-file hunks | `@tanstack/react-virtual` (**already chosen**), `@tanstack/query` `keepPreviousData` (**already chosen**), cursor pagination patterns, `react-window`, `virtua`; `react-flow` performance guidance | **MEDIUM** | ✅ **RESOLVED — COPY `@tanstack/react-query` 5.108.4 + `eventsource-parser` 4.1.3; KEEP BESPOKE the cursor** (`research/observability_ai.md`): SQLite row values turn keyset paging on `(hlc_wall_ms, hlc_counter, tx_seq)` into one index seek + N+1 `has_more`. SSE via `fetch` + `ReadableStream` — **never native `EventSource`** (cannot send the admin-token header, so no replay). RPC contract is keyset, not offset |
| 15 | `ast_programs` canonical JSON + `args_sha256` — `schema_and_contracts.md` §1.2, §3 | Deterministic canonicalization of ASTs and argument objects before hashing | **RFC 8785 JCS** (named), `cyberphone/json-canonicalization`, `go-jcs`, `canonicaljson`; JCS is correct for JSON but **not defined for the AST's own semantics** | **MEDIUM** | ✅ **RESOLVED — COPY `github.com/gowebpki/jcs` v1.0.2** (actively maintained Go JCS with test vectors, `research/protocol_authority.md`); bespoke AST canonical form with written normalization spec stands |
| 16 | `fs_*` path canonicalization & safety checks — `filesystem.md` §1, `workspace.md` §1 | Windows/NTFS-specific rejections (8.3 names, alternate streams, trailing dots/spaces, reserved names, junction/TOCTOU) and case-collision detection | stdlib **`os.Root`** (Go 1.24+); ~~`filepath-securejoin`~~ (safe API Linux-only, portable API self-declared unsafe); Windows: `GetFinalPathNameByHandle`; OWASP path-traversal guidance | **MEDIUM** | ✅ **RESOLVED — KEEP BESPOKE on stdlib `os.Root`** (`research/filesystem_tools.md`): `os.Root` is the race-free cross-platform boundary; our layer adds 8.3/ADS/trailing-dot/reserved-name/case-collision rejections (verified live on NTFS); handles out, never path strings |
| 17 | `Boxfile` sandbox / process containment — `workspace.md` §2, `authority.md` §1 | Windows Job Objects + Linux `bwrap` orchestration, slot leasing, process-death confirmation | `bwrap` (named), **`landlock`**, `seccomp`, `nsjail`, `firejail`, Docker/Podman, `gVisor`; Windows: Job Objects (correct), `AppContainer` (rejected — justified), `sandboxie`; cross-platform: `sandboxfs`, `codex`'s own sandbox crate | **MEDIUM** | ✅ **RESOLVED — KEEP BESPOKE (~200 LoC)** (`research/observability_ai.md`): `golang.org/x/sys/windows` Job Objects directly (skip `go-winjob`, dead since 2020); Linux = `go-landlock` + cgroup v2 `cgroup.kill` + subreaper — **skip `bwrap`** (LGPL-2.1, userns-only, increasingly AppArmor-blocked on Ubuntu 23.10+) and `nsjail`. Lease release = supervisor exited ∧ `ACTIVE_PROCESS_ZERO`/`populated 0`; containerd shim is a *pattern*, not a dependency |
| 18 | Quarantined `curl` / SSRF hardening — `workspace.md` §2 | Own HTTP client with IP pinning in `DialContext`, redirect policy, CIDR blocklists, 2 MiB cap, script strip | Go `net/http` + `Control` hook (standard idiom), `safeurl` (doyensec), `ssrf-protect`, `golang.org/x/net/publicsuffix`; `html/template` + `bluemonday`/DOMPurify for script strip; OWASP SSRF cheat sheet | **MEDIUM** | ✅ **RESOLVED — WRAP `code.dny.dev/ssrf` v0.3.0 as `Dialer.Control`** (`research/protocol_authority.md`): `doyensec/safeurl` is the wrong default (shipped a missing-IPv6-blocklist advisory; validates by enumeration) — `code.dny.dev/ssrf` is IANA-derived denylist + default-deny outside `2000::/3`. Quarantine destination + size cap bespoke |
| 19 | `.gitignore` discovery + `AGENTS.md` hierarchy — `workspace.md` §1 | `.gitignore` matching, negations, nested files, and hierarchical instruction-file discovery | `go-gitignore`, `ignore` (Rust crate, used by ripgrep), `sabhiram/go-gitignore`, `git check-ignore`; instruction files: no wheel — `AGENTS.md` is a convention, not a spec | **MEDIUM** | ✅ **RESOLVED — WRAP** `go-git` v6 `gitignore` (`ParsePattern`/`NewScope`/`Match` only, vendored) — the only Go port of git's own `wildmatch.c` with `git check-ignore` conformance tests (`research/filesystem_tools.md`). Case-folding layer is ours: **one folded form shared with snapshot path keys** (`filesystem.md` invariant); keep instruction discovery bespoke |
| 20 | `fs_mv` / `fs_cp` POSIX edge-case rewriting — `filesystem.md` §2 | `dst` dir → `dst/<base>`, `dst` file → rm+mv, atomic subtree move, cycle checks | Go `os.Rename` semantics differ per-OS; `mv` from `u-root`, `gocopy`, `cp` from `u-root`; `github.com/otiai10/copy`; `rsync` algorithm for cross-device | **MEDIUM** | ✅ **RESOLVED — KEEP BESPOKE** (`research/filesystem_tools.md`): exact-inverse requirement comes from op *shape* (compensation = path rebind over CAS blob), not implementation — any library that merges/truncates in place destroys it; all candidates also take `string` paths, bypassing `os.Root`. Compose over `os.Root` (`io.Copy` + `Root.Rename`), one `tx_log` record per primitive; table-test against POSIX |
| 21 | `/compact` summarization + memory-file rewrite — `session.md` §4 | A 6-phase compaction protocol, atomic memory-file overwrite, injection-hardening | `LLMLingua`, `llmlingua-2`, LangChain `ConversationSummaryMemory`, `mem0`, `letta`/MemGPT, `claude-code`-style compact; prompt-injection: `rebuff`, `lakera` (hosted), structured-framing literature | **MEDIUM** | ✅ **RESOLVED — KEEP BESPOKE; every candidate is stale, lossy, or a whole runtime** (`research/observability_ai.md`): LLMLingua deletes tokens (paths/code die); mem0 needs a vector store; LangChain summary memory deprecated for removal in 2.0; **rebuff archived**; Letta is a runtime. Steal only MemTX-style transactional commit + AgentDojo as eval harness. Reframe: `/compact` injection defense = **provenance + replayability under the already-enforcing authority gate**, not containment |
| 22 | `derived_views` causal adjustment / history rewriting — `concurrency.md` §2 | An opt-in "history-adjusting" mode with `base_snap_id` assertions and discard/adopt lifecycle | Git rebase/`refilter`/`git replace`, `jj` op-log rewrite, CRDT-based history rewriting, `Dolt` commit graph rewriting, event-sourcing projection rebuild | **MEDIUM** | ✅ **RESOLVED — KEEP BESPOKE but SHRINK** (`research/storage_history.md`): jj's op-log subsumes History-adjusting semantics with an actual correctness story → `derived_views` becomes a **read-time projection**; its DDL is **deferred out of Phase 1** (annotated in `schema_and_contracts.md`). No UB mode ships |
| 23 | Merkle tree `entries_json` encoding — `schema_and_contracts.md` §1.2 | Per-directory JSON map of segments → blob/tree refs, with a tree hash | Git tree objects (binary, sorted, no JSON), `IPLD` dag-pb/dag-cbor, `go-merkle`, `trillian` Merkle trees, `bmt` | **LOW** | **Wrap existing lib** or at minimum copy Git's tree encoding (sorted names, mode bits) instead of inventing JSON canonicalization rules |
| 24 | Blob compression (`zstd` deferred) — `schema_and_contracts.md` §1.2 | Deferred zstd compression of CAS blobs | `klauspost/compress/zstd` (Go), `zstd` CLI, `brotli`, `lz4`; `restic` chunker | **LOW** | **Copy outright** when needed; the deferral is correct |
| 25 | `history.replay` `state_scrub` / `reexec` — `execution_history.md` §2 | Deterministic playback of tx_log and best-effort re-execution into a fork | `rr`/`rr-debugger`, `Antithesis`, `FoundationDB` simulation, `wasmtime` deterministic mode, `replay.io`; agent-specific: `AgentRewind`/`OrcaReplay` (already cited) | **LOW** | **Keep bespoke** — `reexec` is inherently non-deterministic (LLM calls); `state_scrub` is just snapshot projection. Do not chase deterministic replay. |
| 26 | Wait-state machine (`Ready`/`WaitingTool`/`WaitingHuman`/`Stopped`) — `session.md` §4 | Four states with cascade and crash reconciliation | `temporalio` workflows, `xstate` (JS), `stateless` (Go), `ragel`; durable-execution literature | **LOW** | **Keep bespoke** — 4 states is below any library's overhead threshold; document the transition table and move on |
| 27 | `context.grep` safe regex scan — `session.md` §1 | Linear-time regex search over canonical payloads | Go `regexp` (**is** RE2), `rust regex`; no `hyperscan` or backtracking engine | **LOW** | **Copy outright** — Go `regexp` already gives RE2 semantics; nothing to build |
| 28 | `fs_sha256sum` / content hashing — `filesystem.md` §2 | SHA-256 of file content for CAS keys | `crypto/sha256`, `blake3` (faster, but breaks Git interop), `xxh3` for non-crypto | **LOW** | **Copy outright** — SHA-256 is correct for Git interop (`import_from_git`/`export_to_git`) |
| 29 | `meta_*` admin UI forms — `frontend.md` §3 | Minimal settings forms over `meta_workspaces`/`meta_presets`/`meta_endpoints` | `react-hook-form` + `zod`, `@tanstack/form`, JSON-Schema-driven forms (`react-jsonschema-form`) — and the `tools/list` manifest already generates JSON Schema | **LOW** | **Wrap existing lib** — the schema-derived form is a free win and keeps DDL as the single source of truth |
| 30 | SSE notification transport — `frontend.md` §2 | Ids+HLC-only notifications with reconnect replay from `maxKnownSeq` | SSE (native), `mercure`, `socket.io`, `nhooyr/websocket`; resumable-stream patterns (`Last-Event-ID` is built into SSE) | **LOW** | **Copy outright** — use SSE's `Last-Event-ID` instead of a bespoke `maxKnownSeq` replay protocol |
| 31 | `fs_diff` / `fs_cmp` / `fs_comm` — `filesystem.md` §2 Tier 2 | Line diff, byte compare, three-way comm | GNU diffutils algorithms, `go-diff` (Myers + patience), `sergi/go-diff`, `diff` crate | **LOW** | **Wrap existing lib** — Myers/patience is a solved problem; do not hand-roll LCS |
| 32 | `fs_find` bounded glob — `filesystem.md` §2 | Depth/cardinality-capped glob traversal | `doublestar` (Go, `**` support), `filepath.Glob` (no `**`), `ignore` walker, `fastwalk` | **LOW** | **Wrap existing lib** (`doublestar` + `ignore` walker) |

---

## Per-Item Detail (HIGH first)

### 1. CAS blob store + Merkle snapshot model — **HIGH**

**Specified in**: `schema_and_contracts.md` §1.2 (`file_blobs`, `file_trees`, `snapshots`), `execution_history.md` §1 ("On-Disk CAS + Merkle Trees"), `filesystem.md` §1.

**What we're inventing**: A content-addressed blob store at `<data_dir>/blobs/aa/bb/<sha>` plus a JSON-encoded Merkle directory tree (`entries_json`) and a mark-and-sweep GC across all reachable trees.

**Suspected wheel**: This is *precisely* Git's object database — blobs, trees, commits, and `git gc`'s reachability sweep. `go-git` (pure Go, MIT) and `libgit2` both expose object read/write, tree building, and packfile storage. `restic` and `borg` offer the same CAS+GC with content-defined chunking and better dedup on large files; `casync`/`desync` add a well-tested chunker.

**Risk (HIGH)**: Three independent failure modes. (a) *Correctness*: hash-collision handling, partial-write crash recovery, and GC races (sweep deleting a blob a concurrent reader just resolved) are exactly where hand-rolled CAS stores get corrupted. (b) *Maintenance*: tree encoding + canonical JSON + GC is a permanent tax with no product differentiation. (c) *Ecosystem lock-out*: `README.md` promises `import_from_git` / `export_to_git` and "zero lock-in to a custom repo format" — inventing a *non-Git* tree encoding means writing a lossy translation layer forever, and `model_patch` export must anyway be a Git-compatible diff.

**Recommendation**: **Wrap existing lib.** Use `go-git`'s object storage (or `libgit2` via cgo) as the CAS backing, keeping `file_blobs`/`file_trees` as *index views* over it rather than a parallel format. If bespoke is retained for the "one SQLite file holds everything" property, write an explicit spec of the delta vs. Git tree encoding (ordering, mode bits, symlink policy) and add a property test that round-trips `import_from_git → history.commit_batch → export_to_git` byte-identically. Note `entries_json` already diverges from Git's binary tree sort order — that divergence is the risk.

### 2. Declarative shell-subset grammar + allowlist filter — **HIGH**

**Specified in**: `filesystem.md` §3 (EBNF + allowlist), `../reference/instruction_catalog.md` §6.2 ("Per-Operator Rewriting, Closed Flag Allowlist"), `ROADMAP.md` Permanent Non-Goals.

**What we're inventing**: A declarative grammar over a shell parser's AST, a canonical AST form persisted in `ast_programs`, and "per-operator internal pattern-matching + template rewriting" rules.

**Suspected wheel**: The *parse* layer is already correctly delegated (`mvdan.cc/sh/v3/syntax`, Tree-sitter-bash). The unsolved part is the *semantic* layer — and there is no mature wheel for "safe shell subset with per-command flag allowlists". Adjacent prior art: `shellfirm` (command risk scoring), `bashlex` (Python AST), Google's `shelling`-style parsers, and the `shellcheck` AST. The "per-operator pattern/template rewriting" concept is close to a **term-rewriting system** or a **Datalog** rule set — and `ROADMAP.md` already flags it as an open design check ("per-operator pattern/template descriptor + flag allowlists").

**Risk (HIGH)**: Correctness *and* scope-creep. The grammar is small, but the rewriting DSL is unbounded — the moment a rule needs a guard, a negation, or a precedence order, you have built a policy language (and a second-system effect). Every vendor's shell semantics (quoting, globbing, `--` handling) differ, and the allowlist is the security boundary: a parser-differential between `mvdan/sh` and the real shell is an exploit.

**Recommendation**: **Wrap existing lib** for parsing (already done — keep it). **Keep bespoke** for the allowlist, but (a) forbid the rewriting layer from being Turing-complete by declaring it a *finite table* of `(command, flags) → fs_*` mappings, (b) add a differential fuzz test against real `bash` for every admitted construct, (c) evaluate whether the whole grammar earns its keep versus exposing `fs_*` tools directly to the model — `../reference/capability_inventory.md` already notes vendor tools are structured JSON, not shell text.

### 3. `fs_grep` / `fs_sed` / `fs_sed_r` semantics — **HIGH**

**Specified in**: `filesystem.md` §2 Tier 1, `../reference/instruction_catalog.md` §1.

**What we're inventing**: Own grep-family search (with `.gitignore` honoring, binary detection, encoding, context lines, `--json` output), own sed-family bounded line edit and line-range read, all cross-platform.

**Suspected wheel**: For search, `ripgrep` is consumable as *libraries*: the `grep-searcher`, `grep-regex`, `grep-printer`, and `ignore` crates are the actual engine, and `ignore` owns `.gitignore` semantics, parallel walking, and binary detection. Go alternatives: `sift`-style wrappers, or shelling to `rg` (forbidden by `backend.md` §2 — but the *crate* is not shelling out). For sed, there is **no** mature embeddable sed engine; `rsc.io/sed`-class implementations are toy-grade, and GNU sed's semantics (addresses, `s///` flags, hold space) are the reason.

**Risk (HIGH)**: `fs_grep` reimplementation will silently diverge on `.gitignore` negation, `.ignore`/`.rgignore` precedence, CRLF handling, UTF-16 detection, and max-column truncation — all of which change what the model sees, and thus change agent behavior. The design explicitly says `fs_grep` "honors `.gitignore`", which is a *hard* spec to hit by hand. For `fs_sed`, the risk is the opposite: `filesystem.md` correctly refuses "unconstrained Turing-complete sed scripts" but then must define *which* subset — an under-specified subset is a correctness hole.

**Recommendation**: **Wrap existing lib** for `fs_grep` — embed the ripgrep crates (or a Rust `grep` subprocess-free binding) and put the authority/taint hook at the *file-read* boundary. **Keep bespoke** for `fs_sed`, but define it as `line_range + literal_or_regex_replace + flags` (a declared substitution subset), *not* "bounded sed", and state explicitly that `s///` backreferences are unsupported.

### 4. Edit lowering / `apply_patch` / diff representation — **HIGH**

**Specified in**: `session.md` §2 (`edit_lowering_adapter`), `filesystem.md` §2 (Preset adapters), `schema_and_contracts.md` §4 (per-vendor edit adapters), `experiment.md` (`model_patch` export).

**What we're inventing**: A canonical internal patch/hunk representation, per-vendor lowering (`verbatim_replace`, `apply_patch_v1`, `str_replace_editor`, `kimi_stale_guarded`), and `history.diff` output format.

**Suspected wheel**: **Unified diff** (POSIX/GNU diffutils format) is the interchange format every benchmark grader already consumes (`SWE-bench` `model_patch` is literally a unified diff). Diff *computation* is solved by `go-diff` (Myers + patience), `sergi/go-diff`, Rust `similar`, Python `difflib` — and `@pierre/diffs` is already a locked frontend dependency. OpenAI publishes an `apply_patch` spec; Codex's implementation is open. Anchor validation is the only genuinely novel part.

**Risk (HIGH)**: `experiment.md` promises "export standard unified diffs (`model_patch`)" — if the internal representation is *not* unified diff, every export is a translation with edge cases (no-newline-at-EOF, whitespace-only hunks, binary files, CRLF). Meanwhile `history.diff` must be `O(changed paths)` and byte-exact for rollback verification. Getting hunk math wrong is a silent-corruption bug in the *reversibility* contract, which is the product's core claim.

**Recommendation**: **Wrap existing lib**: use a proven Myers/patience implementation for hunk computation, make **unified diff the canonical internal format** (not a bespoke JSON hunk schema), and keep only the anchor/staleness policy (`ErrEditAnchorMismatch`, `kimi_stale_guarded`) bespoke. Then `history.diff` → `model_patch` is identity, not translation.

### 5. OCC two-phase `(ReadSet ∪ WriteSet)` validation — **HIGH**

**Specified in**: `concurrency.md` §3 (typed predicates, Phase 1/2), `backend.md` §2 item 3, `schema_and_contracts.md` §1.4 (`staged_reads`).

**What we're inventing**: A typed read-set predicate language (`ContentRead`, `DirListing`, `GlobMatch`) over canonical OS paths, stored per-turn, plus commit-time intersection against `WritesSince`, inside a single-writer SQLite database.

**Suspected wheel**: SQLite's **session extension** (`sqlite3session`) records row-level change sets and can answer "did this range change since base?" — the canonical "changeset" primitive. Standard MVCC/SSI patterns (PostgreSQL SSI `SIREAD` locks, already cited in `verification.md`; FoundationDB conflict ranges) are the literature. `bbolt`/`badger` transactions show the same pattern. There is also direct prior art in build systems: Bazel's "action cache + input digest" and `redo`'s dependency tracking solve "did my inputs change".

**Risk (HIGH)**: This is the correctness heart of Reversible-first mode. The subtle problems — negative absence reads ("I stat'd and the file was *missing*"), `DirListing` vs. content-only edits (they explicitly narrow this to avoid livelock), glob-vs-create races, and expired `staged_reads` fail-closed behavior — are all classic OCC pitfalls. Writing this from scratch without a reference implementation invites Lost Update and Write Skew, which `ROADMAP.md` names as explicit exit-gate failures.

**Recommendation**: **Wrap existing lib** where the semantics match: use `sqlite3session` changesets for the *row-level* "WritesSince" computation instead of bespoke `WritesSince` queries, and keep the *path-typed predicate* layer (which SQLite cannot express) bespoke — but port its conflict matrix directly from PostgreSQL SSI's rw-antidependency rules rather than inventing one. Add the negative-read test cases first; they are where homegrown OCC breaks.

### 6. OTel `trace_span_*` tables — **HIGH**

**Specified in**: `traceability.md` §2, `schema_and_contracts.md` §1.5, `backend.md` §1 item 4 ("copy standard span semantics, nothing custom").

**What we're inventing**: Split start/end tables to avoid `UPDATE`, custom `attributes_json`, custom `reassay.*` attribute namespace, and (deferred) an OTLP exporter.

**Suspected wheel**: The **OpenTelemetry Go SDK** with a custom `SpanExporter` is exactly this shape — and `backend.md` already says "copy standard span semantics". There are existing SQLite span exporters and stores (`otel-sqlite`, `sqlitespanstore`, various `otelsql` drivers), plus Langfuse/Phoenix/Jaeger if a real backend is ever wanted. OTLP defines the wire format, attribute naming, and span-event structure; GenAI semantic conventions (already cited) define `gen_ai.*` attributes.

**Risk (HIGH)**: The spec's "strictly append-only, split starts/ends, no `UPDATE`" constraint is a *workaround* for SQLite, not an OTel requirement — and it forces every reader to join two tables. More importantly, inventing `reassay.*` attribute names when `gen_ai.*` conventions exist means no off-the-shelf dashboard, evaluator, or collector will ever understand the data, contradicting the stated goal of avoiding "external observability server lock-in" (you get lock-in *to your own schema* instead). Also: `status_code`, `kind`, `time_ns`, `trace_id`/`span_id` are all OTel-defined — partial adoption with bespoke storage is the worst of both.

**Recommendation**: **Wrap existing lib**: use the OTel SDK + a `SpanExporter` that writes SQLite rows whose columns match the OTLP data model (one `spans` table with a nullable `end_time_unix_nano` is closer to OTLP than split tables; append-only can be enforced by trigger on the *finalized* row or by an `INSERT`-only `span_ends` view). Keep the `reassay.tx_seq`/`snap_id` correlation attributes (genuinely novel) but adopt `gen_ai.*` for model/token attributes.

### 7. Restart snapshot diff / drift reconciliation — **HIGH**

**Specified in**: `workspace.md` §1 ("External host edits are isolated... on startup/restart, ReAssay runs a lightweight snapshot comparison"), `execution_history.md` §1, `backend.md` §2 item 4 ("no live inotify watching in v1").

**What we're inventing**: A full-tree comparison between the `last_synced_snap_id` projection and the actual OS tree, plus a reconcile policy.

**Suspected wheel**: The walk-and-compare pipeline is exactly `git status` / `git diff --stat` (and `go-git`'s worktree status), `restic check`/`borg diff`, or a manifest of `(path, size, mtime, hash)` compared with a fast hash (`blake3`, `xxh3`). For *change detection* the standard wheels are `fsnotify` (Go), `watchman`, `ReadDirectoryChangesW` (Windows), `inotify` (Linux) — all explicitly not used in v1, which pushes the burden onto the startup diff.

**Risk (HIGH)**: "Lightweight" is doing a lot of work here. A full hash of a 100k-file repo on Windows at startup is not lightweight; skipping hashes on `mtime`+size is *unsound* (mtime granularity, `git checkout` resets, DST/timezone). And the reconcile policy — do you overwrite host edits? fork them? halt? — is unspecified, yet it decides whether user work is destroyed on startup. This is a data-loss surface.

**Recommendation**: **Wrap existing lib** for the detection pipeline: reuse the `ignore`-crate walker (respects `.gitignore`, parallel) plus `blake3` for content hashing, and store the manifest as the `file_trees` projection. Treat `git status --porcelain` (via `go-git`, not the binary) as the reference semantics for "what changed". Keep the *reconcile* decision bespoke but specify it explicitly: default to `host_external` snapshot commit (the schema already has `writer_principal = 'host_external'`), never silent overwrite.

### 8. HLC implementation — **MEDIUM**

**Specified in**: `concurrency.md` §1, `schema_and_contracts.md` (every table's `hlc_wall_ms`/`hlc_counter`), `execution_history.md` §1.

**What we're inventing**: A 2-tuple hybrid logical clock with `UNIQUE (hlc_wall_ms, hlc_counter)` and cross-process propagation.

**Suspected wheel**: `cockroachdb/hlc` (Go, production-grade, exactly this 2-tuple), plus various HLC ports in Rust/Java. Kulkarni et al. is cited in `verification.md` — the algorithm is 30 lines; the *library* is 300 lines with clock-skew guards, monotonicity under OS clock jumps, and serialization.

**Risk (MEDIUM)**: The algorithm is simple enough that bespoke is tempting, but the failure modes (clock going backwards, counter overflow at the same ms, `UNIQUE` collision under concurrency) are exactly what the library handles. `UNIQUE` on `(wall, counter)` will *abort transactions* under contention if the counter logic is wrong.

**Recommendation**: **Copy outright** `cockroachdb/hlc` or an equivalent. Do not re-derive. The only bespoke piece is the SQLite `UNIQUE` mapping and the `BEGIN IMMEDIATE` bump loop, which should be specified as "retry on `SQLITE_CONSTRAINT` with counter+1".

### 9. JSON-RPC 2.0 envelope + CSRF hardening — **MEDIUM**

**Specified in**: `schema_and_contracts.md` §3, `backend.md` §2 item 5, `frontend.md` §2.

**What we're inventing**: Own envelope validation, `Host`/`Origin` allowlist, per-boot admin token, and an SSE notification channel.

**Suspected wheel**: **MCP SDK** — `backend.md` §4 item 7 already requires "MCP stdio transport for agent clients", and `meta_presets.tool_defs_json` is "Canonical MCP-compatible JSON". The MCP Go SDK provides JSON-RPC framing, method dispatch, and `tools/list`/`tools/call`. So the design has *two* JSON-RPC stacks: one from MCP (stdio) and one bespoke (loopback HTTP). Libraries: `sourcegraph/jsonrpc2`, `go-jsonrpc`, `gorilla/csrf`, `rs/cors`.

**Risk (MEDIUM)**: Duplicating JSON-RPC framing is small, but the two stacks will drift on error codes, id handling, and notification semantics. The security parts (`Host`/`Origin` allowlist, per-boot token) are well-trodden — Go's `net/http` plus a 10-line middleware — but DNS-rebinding defense has a specific correct answer (validate `Host` against `127.0.0.1:<port>`, reject `Origin` not in allowlist) that should be copied from a reference implementation, not invented.

**Recommendation**: **Wrap existing lib**: use the MCP Go SDK's JSON-RPC layer for *both* transports (stdio + a loopback HTTP transport), so `tools/list` and dispatch are shared. Keep the admin-token middleware bespoke (it is trivial) but copy the `Host`/`Origin` check from a known-good example (`gorilla/csrf`'s origin check or the MCP SDK's own HTTP transport).

### 10. Provider adapter layer — **MEDIUM**

**Specified in**: `session.md` §3, `backend.md` §1, `schema_and_contracts.md` §4.

**What we're inventing**: (Nothing, by declaration — Pi `packages/ai` and OpenCode are named copy sources.)

**Verification finding**: The declared copy covers canonical blocks, per-wire lowering, `thinking_effort`, and opaque-block handling. **Two things are added beyond Pi/OpenCode**:

1. **`opaque_origin_tag` replay gating** — the rule that `provider_opaque_blocks` replay only when `(endpoint_id, wire_protocol, model_id)` matches. This is ReAssay's own insight (motivated by DeepSeek/OpenAI-compatible cross-provider corruption) and is *correct and worth keeping bespoke*. It is a small `if` at projection time, not a subsystem.
2. **`context_send_reservations` anti-double-billing** — genuinely not in Pi/OpenCode (they do not have a durable reservation table). Also worth keeping.

Everything else — wire matrix, block IR, `reasoning_config` mapping — is a faithful copy. **No extra invention detected.**

**Risk (MEDIUM)**: The risk is not invention but *drift*: copying Pi/OpenCode at one commit and then evolving `canonical_blocks` locally means the copy source stops being a copy source. Also, `wire_protocol` enumerates `openai_chat`/`openai_responses`/`anthropic_messages`/`gemini_generate_content` — four adapters is 4× the surface of a Phase-1 DeepSeek-only MVP, and the matrix will rot before Phase 2.

**Recommendation**: **Copy outright**, with a pinned upstream commit recorded next to `meta_presets`. Keep the two additions bespoke and *document them as the only delta*. Do not generalize beyond the Phase-1 wire until Phase 2 actually starts.

### 11. Global Time Tree data model — **MEDIUM**

**Specified in**: `traceability.md` §1 (view 3), `frontend.md` §6 (node vocabulary, layout, collapsing), `schema_and_contracts.md` (`branches`, `snapshots`, `tx_log`, `workspace_copy_mounts`).

**What we're inventing**: A cross-object version graph with branch lanes, copy-mount fork edges, session bands, and HLC-based x-coordinates, plus a lane DAG.

**Suspected wheel**: Git's commit DAG + `libgit2` revwalk is the closest data model, and `git log --graph`'s lane assignment is the exact layout algorithm (`frontend.md` already cites it). **Jujutsu (`jj`)** models operations as a DAG with a separate op-log — structurally very close to ReAssay's `tx_log` + `derived_views`. **Sapling** has a similar model. Layout: `dagre`/ELK are already licensed and chosen — correctly not reinvented.

**Risk (MEDIUM)**: The data model genuinely differs from Git (irreversible tx nodes with no tree change, copy mounts, session overlays), so bespoke is justified — `frontend.md` says so explicitly and honestly. The risk is *schema churn*: `traceability.md` says the Global Time Tree is "complex / iterative" and "will evolve empirically", so freezing `branches`/`derived_views` DDL now (with 26 tables and triggers) before the view exists is the expensive part.

**Recommendation**: **Keep bespoke** for the graph model, but (a) study `jj`'s op-log design before finalizing `derived_views` — it may make "History-adjusting" unnecessary, and (b) keep layout copied (`dagre` in a worker) as already decided. Treat `trace_span_*` as the *only* source of session bands so the graph does not grow a second timeline.

### 12. `exec_tickets` / `principal_token` — **MEDIUM**

**Specified in**: `authority.md` §1, `schema_and_contracts.md` §1.4 (`turn_tokens`, `exec_tickets`), §3 (atomic consumption).

**What we're inventing**: Turn-scoped opaque tokens, single-use hashed execution tickets with `args_sha256`, and an immutable vertical grant lattice with attenuation rules.

**Suspected wheel**: **Macaroons** (Google) were invented for exactly this: bearer tokens with *monotonic attenuation*, caveats, and third-party discharge. **Biscuit** (Rust, with Go bindings) adds Datalog-expressible authorization policies and offline attenuation. `paseto`/JWT with scopes covers the simpler case. OAuth2 token exchange (RFC 8693) covers delegation/attenuation in a standards-track way. The capability literature (Miller, "Robust Composition") is the theory — and `authority.md` is already an honest "AI-drafted" attempt at re-deriving it.

**Risk (MEDIUM)**: The design has re-derived macaroon attenuation (`C_child = C_parent ⊓ C_req`, `max_depth - 1`) but with *database rows* instead of cryptographic tokens. That is valid (the DB is the authority) but means every attenuation check is bespoke code in Go, auditable only by reading it. `exec_tickets` as a single-use row with atomic `UPDATE ... WHERE consumed = 0` is a correct pattern — but it is also precisely what a one-time-token table does, and the TOCTOU reasoning (`revoked = 0`, `wait_state = 'Ready'` in the same `UPDATE`) is subtle enough that a library with a proven invariant would be safer.

**Recommendation**: **Wrap existing lib**: keep `session_grants` as the *policy store* (it is a fine relational encoding of a lattice), but evaluate **Biscuit** for the `principal_token`/`exec_ticket` *token format* — it gives signed attenuation, expiry, and revocation for free, and its Datalog policies would replace the bespoke attenuation validator. If the DB-only model is retained, port the attenuation rules from macaroon caveat semantics and write the negative tests from `ROADMAP.md`'s exit gate first.

### 13. `context_send_reservations` idempotency — **MEDIUM**

**Specified in**: `schema_and_contracts.md` §1.3, `concurrency.md` §3, `backend.md` §2 item 7.

**What we're inventing**: A pre-egress reservation with `IN_FLIGHT`/`COMMITTED`/`FAILED`/`UNKNOWN_INTERRUPTED` states, partial unique index, expiry, and startup recovery.

**Suspected wheel**: This is the **transactional outbox / idempotency-key** pattern (Stripe's idempotency keys; `pgmq`; `river`/`asynq` dedupe; Temporal's activity idempotency). The DDL is textbook-correct (partial unique index on active states is the standard trick), but the *state machine* — especially `UNKNOWN_INTERRUPTED` on crash — mirrors the outbox "in-doubt" state that several libraries already model.

**Risk (MEDIUM)**: The design is sound; the risk is the *recovery semantics* being under-specified (`session.md` says it moves orphans to `UNKNOWN_INTERRUPTED` + `WaitingHuman`, but not what happens to the reservation's `expected_seq` or whether the model's stream can continue). Getting this wrong means either double-billing or a permanently wedged context — both explicitly named as exit-gate failures.

**Recommendation**: **Keep bespoke** (it is 40 lines of DDL and tightly coupled to `context_events`), but write the recovery state machine down as an explicit transition table and borrow the "in-doubt transaction" resolution protocol from the outbox literature (e.g., how `pgmq` handles visibility timeouts).

### 14. Virtualization / pagination for trace views — **MEDIUM**

**Specified in**: `frontend.md` §1 (payload benchmark caveat), §6.2 (windowed fetch, 2–3k node budget), §5.2 (cache map).

**What we're inventing**: A windowed-fetch RPC contract (`history.query(time_range)`, `±20%` viewport, debounced refetch) and a density-ribbon collapsing scheme.

**Suspected wheel**: `@tanstack/react-virtual` and `@tanstack/query` `keepPreviousData` are already chosen (correct). Cursor/keyset pagination is standard. `react-flow` has documented performance guidance and node-virtualization patterns. The **density ribbon** is a bespoke idea but is essentially `git log --graph` collapsing — a display transform, not a data structure.

**Risk (MEDIUM)**: The risk is the *RPC pagination contract*, not the UI. `history.query(time_range)` with a moving viewport is offset-like and will skip/duplicate rows as new commits land (the classic unstable-pagination bug). The `maxKnownHlc` reconnect replay in `frontend.md` §2 is a bespoke resume protocol competing with SSE's built-in `Last-Event-ID`.

**Recommendation**: **Wrap existing lib** — specify `history.query` as **keyset pagination on `(hlc_wall_ms, hlc_counter)`** with an explicit `after` cursor and a stable `as_of_hlc` snapshot pin, and use SSE's `Last-Event-ID` for reconnect instead of `maxKnownSeq`.

### 15. Canonical JSON (JCS) + `args_sha256` — **MEDIUM**

**Specified in**: `schema_and_contracts.md` §1.2 (`ast_programs.canonical_ast_json` "Deterministic RFC 8785 JCS"), §3 (`args_sha256` "RFC 8785 JCS").

**What we're inventing**: Canonicalization of ASTs and argument objects before hashing.

**Suspected wheel**: **RFC 8785 JCS** is named and has implementations (`cyberphone/json-canonicalization`, `gowebpki/jcs`, `json-canonicalization` in Go). For the AST, JCS canonicalizes *JSON syntax* but says nothing about *semantic* normalization (e.g., whether `fs_sed 's/a/b/'` and `fs_sed "s/a/b/"` produce the same AST) — that part is bespoke by necessity.

**Risk (MEDIUM)**: Using JCS is correct and low-risk *for JSON*. The risk is assuming JCS gives stable AST hashes: if the parser's AST has map iteration or optional fields, JCS alone will not dedupe semantically identical invocations, and `ast_programs` will grow. That is a storage-efficiency bug, not a security bug — `args_sha256` on *rewritten concrete args* is the security-relevant one, and there the input must be a normalized struct, not free-form JSON.

**Recommendation**: **Copy outright** JCS (verify the Go library against the RFC test vectors). Add a bespoke, tested AST normalization pass (sorted keys, omitted defaults, normalized quoting) and a property test that `parse(x) == parse(y) ⇒ hash(x) == hash(y)` for equivalence classes.

### 16. Path canonicalization & safety checks — **MEDIUM**

**Specified in**: `filesystem.md` §1 (per-operator host safety: `O_NOFOLLOW`/`openat2`, `FILE_FLAG_OPEN_REPARSE_POINT`), `workspace.md` §1 (Canonical Path Guard: `..`, NTFS 8.3, streams, reserved names, case collisions).

**What we're inventing**: A cross-platform canonical path resolver with a long list of Windows-specific rejections and TOCTOU-safe traversal.

**Suspected wheel**: Go `github.com/cyphar/filepath-securejoin` (used by container runtimes), `openat2(RESOLVE_BENEATH)` (already cited), `golang.org/x/sys/windows` handle APIs (`GetFinalPathNameByHandleW`, `FileAttributeTagInfo` for reparse points). `pathvalidate` (Python) has the reserved-name/8.3 lists. OWASP path-traversal guidance enumerates the same cases.

**Risk (MEDIUM)**: This list is *security-critical* and is exactly where homegrown code fails — NTFS alternate data streams (`file.txt:stream`), trailing-dot truncation (`foo.` → `foo`), 8.3 short names (`PROGRA~1`), and junction TOCTOU are all platform quirks that only surface in adversarial tests. "Case-collision checked on Windows/macOS" requires opening the directory and comparing `ReadDir` entries, not string comparison.

**Recommendation (superseded by research verdict)**: ~~Wrap existing lib~~ → ✅ **RESOLVED — KEEP BESPOKE on stdlib `os.Root` (Go 1.24+)** — see [`research/filesystem_tools.md`](research/filesystem_tools.md) item 16. `securejoin` is disqualified (safe API Linux-only; portable API self-declared unsafe). All `fs_*` I/O confines to one `*os.Root` per mount via a single `securepath` package; our layer rejects 8.3 aliases, ADS (`:` in any component), trailing dots/spaces, reserved names, and case-colliding siblings — all probe-verified as live NTFS hazards. Keep the *policy* list sourced from OWASP + Go `os` documented Windows behavior; negative test per listed case remains an exit-gate item.

### 17. `Boxfile` sandbox / process containment — **MEDIUM**

**Specified in**: `workspace.md` §2, `authority.md` §1, `concurrency.md` §3 (`Boxfile` probes).

**What we're inventing**: Slot leasing with process-death confirmation, Windows Job Object setup, Linux `bwrap` orchestration, and `lstat` mirror diffing.

**Suspected wheel**: `bwrap` (named, correct), **Landlock** LSM (simpler than `bwrap` for FS-only confinement), `nsjail`, `seccomp`, Docker/Podman (explicitly deferred). Windows Job Objects are the right primitive (correct, and the rejection of AppContainer/WSL2 is justified for footprint). For supervision: `containerd` shim patterns, `hashicorp/go-plugin`, or `supervisord`-style reaping. For mirror diffing: `rsync`'s algorithm or `overlayfs` upper-dir inspection.

**Risk (MEDIUM)**: `bwrap` usage is correct. The bespoke part — "a slot is never re-leased until the prior Job Object / `bwrap` process group is confirmed dead" — is a process-supervision invariant that is famously hard on Windows (orphaned grandchildren, `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` only fires when the *last* handle closes). `mtime = max(now, prev_mtime + 1s)` is a known build-system hack for stale-binary detection (used by Bazel/Ninja) — correct, but should be documented as such. `lstat`-based diffing is correct but bypassed by hardlinks and by tools that preserve mtime.

**Recommendation**: **Wrap existing lib** for supervision; **copy outright** the `mtime` monotonicity trick (cite Ninja/Bazel). Keep `Boxfile` policy bespoke. Add the "zero Windows zombie processes" exit gate as an automated test with grandchild processes, since that is the actual risk.

### 18. Quarantined `curl` / SSRF hardening — **MEDIUM**

**Specified in**: `workspace.md` §2 (Quarantined `curl` row).

**What we're inventing**: An HTTP client with `DialContext` IP pinning, CIDR blocklists (including IPv4-mapped IPv6, NAT64, cloud metadata), redirect policy, size cap, and script stripping.

**Suspected wheel**: `doyensec/safeurl` (Go) implements exactly this: URL validation, IP allow/block lists, redirect re-validation, DNS-rebinding resistance. `ssrf-protect`, `golang.org/x/net/publicsuffix` for host parsing. For script stripping: `bluemonday` (Go HTML sanitizer) or DOMPurify (frontend, already implied). OWASP SSRF Prevention Cheat Sheet enumerates the CIDR list.

**Risk (MEDIUM)**: The CIDR list is a *moving target* (new cloud metadata endpoints, IPv6 transition mechanisms). Hand-maintained blocklists rot. The `DialContext` pinning pattern is correct but easy to get wrong (must pin the *resolved* IP, not re-resolve, and must handle redirects by re-validating each hop). `::ffff:127.0.0.0/104` is correctly identified — that is a real bypass.

**Recommendation**: **Wrap existing lib** (`safeurl` covers 80% of this). Keep the quarantine-inbox destination and the 2 MiB cap bespoke. Add a test corpus of known SSRF payloads (decimal IP, octal IP, IPv6-mapped, DNS rebinding via short TTL) — this is a security boundary and should be red-teamed, not just unit-tested.

### 19. `.gitignore` discovery + instruction hierarchy — **MEDIUM**

**Specified in**: `workspace.md` §1 (`.gitignore` != Permission, project instructions), `filesystem.md` §2 (`fs_grep` honors `.gitignore`).

**What we're inventing**: `.gitignore` matching (nested files, negations, `**` semantics) and hierarchical `AGENTS.md`/`CLAUDE.md`/`GEMINI.md`/`AGENTS.override.md` discovery.

**Suspected wheel**: `go-gitignore`, the Rust `ignore` crate (ripgrep's — best-in-class), `sabhiram/go-gitignore`. For instruction files there is **no wheel**: `AGENTS.md` is a convention without a formal spec, so hierarchical discovery is necessarily bespoke (but simple: walk up parents, collect, order root→leaf).

**Risk (MEDIUM)**: `.gitignore` semantics are deceptively hard (negation cannot re-include a file in an ignored directory; `**/foo` vs `foo/**`; trailing `/`; escaped `#`). Reimplementing them will diverge from what users see in `git status`, which erodes trust ("why can't the agent see my file?"). The instruction-file precedence (`AGENTS.override.md` wins over `AGENTS.md`) is documented by Codex but not formalized, so a wrong guess silently changes model behavior.

**Recommendation**: **Wrap existing lib** for ignore matching — use the `ignore` crate (already needed for `fs_grep`) so there is exactly one ignore implementation. Keep instruction discovery bespoke but pin the precedence rules in a test fixture mirroring the vendor docs cited in `../reference/instruction_catalog.md`.

### 20. `fs_mv` / `fs_cp` POSIX edge cases — **MEDIUM**

**Specified in**: `filesystem.md` §2 Tier 1 (`fs_mv` row) and Tier 2 (`fs_cp`).

**What we're inventing**: `dst` dir → `dst/<base>`, `dst` file → `[fs_rm(dst), fs_mv(src,dst)]`, atomic subtree move, cycle checks.

**Suspected wheel**: `github.com/otiai10/copy` (recursive copy with options), `u-root`'s `cp`/`mv` (Go, coreutils-compatible), `os.Rename` (atomic on same filesystem, `EXDEV` across). For cross-device: `rsync`-style copy+delete.

**Risk (MEDIUM)**: Low-severity but high-annoyance: POSIX `mv` has ~10 documented edge cases (dir into itself, `dst` existing dir, trailing slashes, `-T`, cross-device) and `cp -r` has symlink-following policy. The design's "internal rewrite" approach is reasonable, but each rewrite rule is a place to be subtly wrong, and errors here corrupt the *reversibility* record (the compensation `[comp.rebind_path(src, pre_src), comp.rebind_path(dst, pre_dst)]` must match the actual forward effect exactly).

**Recommendation**: **Wrap existing lib** for `fs_cp` (`otiai10/copy`), **keep bespoke** for `fs_mv` but table-test every POSIX edge case against real `mv` output. Critically: assert that `forward_ops` and `compensation_ops` are exact inverses under the test harness — that is the real contract.

### 21. `/compact` summarization + memory file — **MEDIUM**

**Specified in**: `session.md` §4, `frontend.md` §8.3.

**What we're inventing**: A 6-phase compaction transaction and an editable local memory file with taint provenance.

**Suspected wheel**: The *transaction* (append → send → read → overwrite → archive+create+rebind) is ReAssay-specific and should stay bespoke. The *summarization prompt* is well-trodden (`LLMLingua`/`LLMLingua-2`, LangChain `ConversationSummaryMemory`, `mem0`, MemGPT/Letta, Claude Code's compact). Prompt-injection detection: `rebuff`, `lakera-guard` (hosted), or structured delimiters + provenance framing (the design's own suggestion).

**Risk (MEDIUM)**: The transaction is sound. The stated open challenge — "prevent persisted prompt-injection or corrupted-memory execution across compaction boundaries" — is the actual risk, and it is *not* solved by a summarization prompt. The memory file is a *writable file the model reads back*, which is a persistence channel for injected instructions. No off-the-shelf wheel solves this either (it is an open research problem), so the mitigation is architectural: keep the memory file inside the same privacy tier, carry `tainted_private`, and never let it broaden grants.

**Recommendation**: **Keep bespoke** for the transaction and the taint plumbing. **Wrap existing lib** for summarization quality (borrow a proven compact prompt, do not invent one) and evaluate `LLMLingua-2` for token reduction. Do not pretend an injection detector is a boundary.

### 22. `derived_views` / History-adjusting mode — **MEDIUM**

**Specified in**: `concurrency.md` §2, `schema_and_contracts.md` §1.2 (`derived_views`), `frontend.md` §9 (no UI for it).

**What we're inventing**: An opt-in mode that computes a rewritten logical history with `base_snap_id` assertions, `ACTIVE`/`DISCARDED`/`ADOPTED` lifecycle, and `ErrStale` on branch movement.

**Suspected wheel**: Git rebase / `git replace` / `git refilter`; **Jujutsu's** op-log and rewrite model; `Dolt`'s commit graph rewriting; event-sourcing projection rebuild.

**Risk (MEDIUM)**: The design is honest that this is "not a correctness guarantee" and carries "possible UB". That honesty is good, but it also means the feature has *no* correctness contract — so it will be under-tested and will accumulate special cases. It is also explicitly out of scope for Phase 1 (`backend.md` §3), which is right. The schema, however, is already frozen with `derived_views` in the 26 tables.

**Recommendation**: **Keep bespoke** but consider *deferring the table*. If it stays, implement it as a **projection** (a read-only recomputation over immutable `tx_log`), never as a writer — which the design already says. Study `jj` first; if `jj`'s model subsumes it, the honest move is to drop the feature and the table.

### 23. Merkle `entries_json` encoding — **LOW**

**Specified in**: `schema_and_contracts.md` §1.2 (`file_trees.entries_json`).

**What we're inventing**: A JSON map of path segment → `{type, sha256, exec}` or `{type:"dir", tree_sha256}`.

**Suspected wheel**: Git tree objects (binary, name-sorted, mode-encoded). Also `IPLD` (`dag-cbor`/`dag-pb`), which is designed for exactly this and has canonical encoding rules.

**Risk (LOW)**: JSON per directory is ~2 KB/edit (as stated) and is inspectable — a legitimate tradeoff. The risk is only *ordering*: Merkle hashes require a defined child order, and JSON maps are unordered. If `tree_sha256` depends on `entries_json` byte order, two logically identical trees can hash differently.

**Recommendation**: **Wrap existing lib** or at minimum define `tree_sha256 = H(sorted(segment || child_hash))` independent of JSON serialization, and state it explicitly. Copying Git's `name-sorted` rule is the cheapest fix.

### 24–32. LOW-risk items

- **zstd blob compression** (`24`): copy `klauspost/compress/zstd` when measured need appears. The deferral in `execution_history.md` is correct.
- **`history.replay`** (`25`): keep bespoke; `reexec` is inherently non-deterministic (LLM calls), `state_scrub` is snapshot projection. Do not chase `rr`-style determinism.
- **Wait-state machine** (`26`): four states is below any workflow engine's threshold. Keep bespoke; write the transition table.
- **`context.grep`** (`27`): Go `regexp` *is* RE2. Nothing to build.
- **`fs_sha256sum`** (`28`): copy `crypto/sha256`; SHA-256 is required for Git interop.
- **`meta_*` forms** (`29`): derive from `tools/list` JSON Schema via `react-jsonschema-form`; keeps DDL as single source of truth.
- **SSE** (`30`): use native SSE with `Last-Event-ID`; drop the bespoke `maxKnownSeq` replay protocol.
- **`fs_diff`/`fs_cmp`/`fs_comm`** (`31`): wrap `go-diff`; never hand-roll LCS.
- **`fs_find` glob** (`32`): wrap `doublestar` + the `ignore` walker.

---

## Cross-Cutting Observation

Three of the HIGH items (CAS/Merkle, `fs_grep`, restart diff) converge on **one dependency decision**: whether to embed the `ignore`/`grep-*` Rust crates and `go-git`. If yes, items 1, 3, 7, 19, 32 all collapse into thin adapters and the remaining HIGH risk is concentrated in item 2 (grammar semantics), item 4 (diff format), item 5 (OCC), and item 6 (OTel). That is a materially smaller build than the current spec implies.

---

## Search Checklist (dispatch verbatim to parallel research agents)

**HIGH**
1. Find the mature embeddable CAS + Merkle-tree object store in Go (or a Git-compatible library such as `go-git`/`libgit2`) that supports blob/tree read-write, reachability GC, and byte-identical `import_from_git`/`export_to_git` round-trips — evaluate against the constraint that snapshot metadata must live in the same single-writer SQLite database.
2. Find the mature shell parser + AST library (confirm `mvdan.cc/sh/v3/syntax` and Tree-sitter-bash) that supports a *safe allowlist filter* over a zero-scripting subset with stable canonical AST hashing — evaluate against the constraint that no semantic allowlist or rewriting DSL exists off-the-shelf and the filter is the security boundary.
3. Find the mature embeddable grep engine (evaluate the Rust `grep-searcher`/`grep-regex`/`ignore` crates and any maintained Go binding) that matches ripgrep semantics for `.gitignore` precedence, binary detection, encoding, and parallel walking without shelling out — evaluate against the constraint that all file reads must pass through the ReAssay taint/authority boundary.
4. Find the mature diff/patch library and wire format (evaluate `go-diff`, Rust `similar`, unified-diff as canonical format, and the OpenAI `apply_patch` spec) that produces byte-exact hunks for `history.diff`, lowers vendor edit tools to line edits, and exports SWE-bench-compatible `model_patch` — evaluate against the constraint that the internal representation must not require translation on export.
5. Find the mature optimistic-concurrency validation mechanism (evaluate SQLite session extension changesets, PostgreSQL SSI conflict rules, FoundationDB conflict ranges, and build-system input-digest schemes) that detects read-write conflicts over *path-typed* predicates including negative absence reads — evaluate against the constraint that the store is single-writer SQLite and the predicate language is OS-path scoped, not row scoped.
6. Find the mature OpenTelemetry integration for a local embedded store (evaluate the OTel Go SDK with a custom SQLite `SpanExporter`, existing SQLite span stores, and OTLP/GenAI semantic conventions) that preserves append-only semantics and later exports to a real collector — evaluate against the constraint that no external observability server may be a runtime dependency and spans must correlate to `tx_seq`/`snap_id`.
7. Find the mature filesystem change-detection pipeline (evaluate `ignore`-crate walking + `blake3`, `go-git` worktree status, `restic`/`borg` manifests, and `fsnotify`/`watchman` as the alternative to polling) that reliably detects external host edits at startup on Windows NTFS and Linux — evaluate against the constraint of no live watcher in v1 and no silent overwrite of host edits.

**MEDIUM**
8. Find the mature HLC library in Go (evaluate `cockroachdb/hlc` and ports) that provides a monotonic `(wall_ms, counter)` clock with clock-skew guards and serialization — evaluate against the constraint that the clock must map onto a SQLite `UNIQUE` column pair with retry-on-constraint.
9. Find the mature JSON-RPC 2.0 + MCP server framework in Go (evaluate `modelcontextprotocol/go-sdk`, `sourcegraph/jsonrpc2`, and a reference loopback `Host`/`Origin` CSRF/DNS-rebinding middleware) that serves both stdio (agent) and loopback HTTP/SSE (UI) from one dispatch table — evaluate against the constraint that the UI needs a separate per-boot admin-token plane.
10. Verify that the Pi `packages/ai` and OpenCode adapter layers cover the full `canonical_blocks`/`provider_opaque_blocks`/`thinking_effort` matrix, and confirm the *only* ReAssay additions are the `opaque_origin_tag` replay gate and the `context_send_reservations` billing guard — evaluate against the constraint of pinning an upstream commit and avoiding drift.
11. Find the mature version-graph / operation-log data model (evaluate Git DAG via `libgit2` revwalk, Jujutsu's op-log, Sapling, and `Dolt`) that can represent irreversible no-op transaction nodes, fork/copy-mount edges, and session overlays — evaluate against the constraint that the Global Time Tree is still unspecified and the DDL should not over-freeze.
12. Find the mature capability-token scheme with monotonic attenuation and single-use execution (evaluate Biscuit, macaroons, PASETO/JWT scopes, and OAuth2 token exchange RFC 8693) that can replace the bespoke `principal_token`/`exec_tickets`/grant-lattice validator — evaluate against the constraint that grants also gate OS-path prefixes and network egress tiers.
13. Find the mature idempotency/reservation pattern (evaluate Stripe-style idempotency keys, transactional outbox, `pgmq` visibility timeouts, and Temporal activity idempotency) that specifies crash recovery for an in-doubt `IN_FLIGHT` LLM-send reservation — evaluate against the constraint that a failed send must never wedge the context stream.
14. Find the mature keyset-pagination and resumable-stream pattern (evaluate cursor pagination on a composite sort key, SSE `Last-Event-ID`, and `@tanstack/query` infinite queries) for windowed trace/`history.query` reads that never skip or duplicate rows as new commits land — evaluate against the constraint of a 2–3k visible-node budget and 50 MiB payload avoidance.
15. Find the mature RFC 8785 JCS implementation in Go plus a normalization strategy for hashing parsed ASTs (evaluate `cyberphone/json-canonicalization` Go ports and JCS test vectors) — evaluate against the constraint that semantically identical invocations must hash identically for `ast_programs` dedup.
16. Find the mature cross-platform safe-path resolver (evaluate `cyphar/filepath-securejoin`, `openat2(RESOLVE_BENEATH)`, Windows `GetFinalPathNameByHandleW` + reparse-point checks) covering NTFS 8.3 names, alternate data streams, trailing dots/spaces, reserved names, and case-collision detection — evaluate against the constraint that this is the security boundary for every `fs_*` operator.
17. Find the mature process-supervision and sandbox-orchestration library (evaluate Windows Job Objects best practice with `KILL_ON_JOB_CLOSE` for grandchild reaping, Linux `bwrap`/Landlock/`nsjail`, and shim patterns from `containerd`) that guarantees no orphaned processes before a staging slot is re-leased — evaluate against the constraint of zero Windows zombie processes and no WSL2/AppContainer overhead.
18. Find the mature SSRF-hardened HTTP client in Go (evaluate `doyensec/safeurl`, `ssrf-protect`, and the OWASP SSRF cheat-sheet CIDR list including IPv4-mapped IPv6, NAT64, and cloud metadata) with pinned-IP dialing and per-hop redirect re-validation — evaluate against the constraint that fetches land only in a quarantine workspace and are size-capped.
19. Find the mature `.gitignore` matching library usable in Go (evaluate the Rust `ignore` crate, `go-gitignore`, `sabhiram/go-gitignore`) that matches `git status` semantics for nested files, negations, and `**` — evaluate against the constraint that exactly one ignore implementation must serve both `fs_grep` and workspace discovery.
20. Find the mature coreutils-compatible `cp`/`mv` implementation in Go (evaluate `otiai10/copy`, `u-root` cp/mv, and POSIX `mv` edge-case specs) that can be wrapped so forward ops and CAS compensation ops are provably exact inverses — evaluate against the constraint that no shell-out is permitted.
21. Find the mature context-compaction and prompt-injection-mitigation prior art (evaluate `LLMLingua`/`LLMLingua-2`, MemGPT/Letta, `mem0`, LangChain summary memory, and `rebuff`) that improves a local-file `/compact` flow — evaluate against the constraint that compaction must stay fully automated and the memory file is a persistence channel for injected instructions.
22. Find the mature history-rewriting model (evaluate Jujutsu op-log, `git replace`/refilter, `Dolt` commit rewriting, and event-sourcing projection rebuild) that could subsume or invalidate the `derived_views` "History-adjusting" mode — evaluate against the constraint that the mode has no correctness guarantee and is explicitly out of Phase 1 scope.

---

**Counts**: HIGH **7** · MEDIUM **15** · LOW **10** (32 items total).
