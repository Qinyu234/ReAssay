# Protocol & Authority — Wheel Evaluation (items 2, 9, 12, 13, 15, 18)

> **Scope**: verify/refute the suspected wheels for the shell-allowlist boundary, the MCP/JSON-RPC gateway, the capability plane, the send-reservation state machine, JSON canonicalization, and the quarantined fetcher. Every version, date, license and advisory below was read from `proxy.golang.org`, `pkg.go.dev`, the upstream repo at `HEAD`, or `api.osv.dev` on 2026-12-02.
> **Method**: primary sources only (module zips unpacked and read, source files fetched, OSV queried). No secondary blog claims are load-bearing.

---

## Executive Summary

1. **Copy the parse layer and the JSON canonicalizer, wrap the SSRF dialer, keep every security boundary bespoke**: `mvdan.cc/sh/v3/syntax` v3.15.0 and `github.com/gowebpki/jcs` v1.0.2 are correct and actively hardened; the allowlist filter and the AST normalization pass have no off-the-shelf equivalent and *are* the security boundary.
2. **The MCP Go SDK genuinely solves the one-dispatch-table requirement** (`mcp.AddReceivingCustomMethod` dispatches custom methods on stdio, Streamable HTTP *and* legacy SSE); but it cannot serve a non-MCP browser UI, so the UI plane stays a thin bespoke JSON-RPC/SSE handler sharing the same dispatch table behind `http.CrossOriginProtection` + the per-boot admin token.
3. **Reject every capability-token scheme**: Biscuit/macaroon/PASETO/JWT/RFC 8693 all buy *stateless offline* verification and *no* single-use enforcement — the exact two properties ReAssay does not need and cannot do without. `principal_token` + `exec_tickets` is a stateful reference-token design and is strictly safer here.
4. **The `context_send_reservations` DDL is sound but has three spec gaps that can double-bill**: `UNKNOWN_INTERRUPTED` must stay inside the partial-index predicate; retry-with-same-key must be specified as *replay of stored outcome* (the table-level `UNIQUE` forbids re-insert) and needs a JCS payload fingerprint; and the expiry sweeper/lease-renewal for long streams is unstated.
5. **`doyensec/safeurl` is the wrong default for this threat model** (it has already shipped a missing-IPv6-blocklist advisory and validates by enumeration); `code.dny.dev/ssrf` v0.3.0 is structurally better — IANA-derived denylist plus default-deny outside `2000::/3` — and should be wrapped as the `Dialer.Control`, with the quarantine destination and size cap bespoke.

---

## 2. Shell parser + AST library

**Specified in**: `filesystem.md` §3 (EBNF + "reuse a battle-tested parser strictly as an allowlist AST filter"), `backend.md` §1.3, `schema_and_contracts.md` §1.2 (`ast_programs`).

### `mvdan.cc/sh/v3` — **v3.15.0** (released 2026-12-01, BSD-3-Clause, 9,235 stars)

Verified from the module and repo:

- `syntax` package: `NewParser` with `Variant(LangBash|LangPOSIX|LangMirBSDKorn|LangBats|LangZsh)`, `Walk`/`Preorder`, `Simplify` (normalizes redundant syntax — `$( (stmts) )` → `$( stmts )`, `[[ "$var" == x ]]` → `[[ $var == x ]]`, single-quote shortening), `Quote`, and `NewPrinter` with `Minify`/`SingleLine`/`Indent`.
- **`syntax/typedjson`** encodes any `syntax.Node` as JSON with a published JSON Schema (`schema.json`, generated from `schema.cue`; importable as `github.com/mvdan/sh/syntax/typedjson@v3`). Emits a `"Type"` discriminator first, then **`Pos{Offset,Line,Col}` and `End` on every node**, and applies `omitempty` to zero values.
- Release cadence is weekly-to-monthly; v3.15.0 (yesterday) hardened the *interpreter* against untrusted scripts and added a JSON Schema for `typedjson`. The `syntax` layer is stable across 3.x.
- **Go 1.26.0 module directive** (`go 1.26.0` in `go.mod`); v3.12.0 declares `go 1.23.0`. Current stable toolchain is go1.27.4, so this is satisfiable — but it *pins the project floor*.
- OSV: no advisories for `mvdan.cc/sh/v3`.

**Why it fits**: it is the only Go shell parser with a *typed, non-error-tolerant* AST plus a printer, so the same AST can be (a) validated against a closed node-type allowlist, (b) re-printed for a differential test, and (c) serialized for `canonical_ast_json`. The grammar is the real Bash grammar (it is what `shfmt` is built on), not an approximation.

**The gap you must build**: `typedjson` output is **position-sensitive**. For `ast_programs` dedup you must strip `Pos`/`End` and normalize quoting (`'s/a/b/'` vs `"s/a/b/"` produce `SglQuoted` vs `DblQuoted`, which print differently). Neither `Simplify` nor `Minify` erases that distinction — verified in `simplify.go`, whose six rewrites are all structural, not lexical. So: JCS-canonicalize a **bespoke, position-free, type-tagged projection** of the AST; keep `typedjson` for debugging only.

### `tree-sitter/tree-sitter-bash` — **v0.25.1** (MIT, 335 stars) — **reject**

- The Go binding is **cgo**: `bindings/go/binding.go` is `#cgo CFLAGS: -std=c11 -fPIC` + `#include "../../src/parser.c"` + `"../../src/scanner.c"`. It drags in `github.com/tree-sitter/go-tree-sitter` (v0.24.0/v0.25.0) and needs a working C toolchain on Windows (MinGW or MSVC).
- You get **generic tree-sitter nodes with string node-types**, not a typed Go AST; no printer; no `Simplify`. Any canonical form is written from scratch over an untyped tree.
- Error tolerance is a **liability** at a security boundary: tree-sitter produces partial trees with `ERROR` nodes for input a real shell would reject outright. A grammar that accepts more than Bash is exactly the parser-differential exploit surface.

**Verdict**: **COPY** `mvdan.cc/sh/v3` **v3.15.0**, `syntax` (and `syntax/typedjson` for diagnostics only) — **never enable `RecoverErrors` in the security path**. **KEEP BESPOKE** the allowlist + canonical form; it has no off-the-shelf equivalent. Implementation constraint: make the filter a **default-deny node-type allowlist** (`File, Stmt, CallExpr, Word, Lit, SglQuoted, DblQuoted`-without-`ParamExp`, `Redirect` terminal-`Lit`-target only, `BinaryCmd`-`OpPipe` only, `Comment`) — ~10 types — walked with `Preorder`; anything else is `FORBIDDEN_CONSTRUCT`. A denylist here is a bug generator. Add a differential fuzz corpus against real `bash` for every admitted construct.

---

## 9. JSON-RPC 2.0 + MCP server framework in Go

**Specified in**: `schema_and_contracts.md` §3 (Gateway envelope), `backend.md` §2.5 (stdio for agents, loopback HTTP for UI, `Host`/`Origin` allowlist, per-boot admin token), `frontend.md` §1 (`fetch` + SSE at `/rpc/events`, admin-token human plane vs `principal_token` agent plane).

### `github.com/modelcontextprotocol/go-sdk` — **v1.9.0** (2026-11-17, Apache-2.0 with MIT legacy, 5,422 stars)

Verified by unpacking the v1.9.0 module:

- One `mcp.Server` serves **all three transports simultaneously**: `Server.Run(ctx, &mcp.StdioTransport{})`, `Server.Connect(ctx, transport)` (multiple sessions per server — `s.sessions` slice), `NewStreamableHTTPHandler(getServer, *StreamableHTTPOptions)`, and legacy `NewSSEHandler`.
- **`AddReceivingCustomMethod[P,R](s, method, handler)`** registers non-standard JSON-RPC methods, and the docs *and code* show it is honoured by Streamable HTTP **and** legacy SSE (`server.receivingMethodInfos()`). It errors if the name shadows a standard MCP method. This is precisely the "one dispatch table across transports" primitive.
- Built-in hardening: `StreamableHTTPOptions.DisableLocalhostProtection` defaults **false** and rejects `http.LocalAddrContextKey`-loopback requests with a non-loopback `Host` (403) — i.e. DNS-rebinding protection is on by default and enforced on the `Host` header, not `Origin`. `MaxRequestBodyBytes`, `CrossOriginProtection *http.CrossOriginProtection`, `SessionTimeout`.
- `mcp/auth`: `RequireBearerToken(TokenVerifier)` middleware with `ErrInvalidToken`/`ErrForbidden`/`ErrOAuth` taxonomy and RFC 9728 `WWW-Authenticate` challenges — useful for the *agent* plane if it ever moves off stdio; not for the UI.
- `RequestExtra{TokenInfo, Header http.Header}` gives handlers access to the originating HTTP headers → the admin token can be verified per-request.
- Supports MCP spec `2026-07-28` plus four older revisions; `Stateless: true` mode is POST-only (GET/DELETE → 405).
- **`mcp/jsonrpc` is intentionally minimal**: `ID`, `Message`, `Request`, `Response`, `Error`, `EncodeMessage`, `DecodeMessage`, and the six standard codes. **No `Connection`, no dispatch loop, no batch.**
- OSV history is real and relevant: `GHSA-xw59-hvm2-8pj6` *"DNS Rebinding Protection Disabled by Default … for Servers Running on Localhost"* (fixed **1.4.0**), `GHSA-89xv-2j6f-qhc8` *"Cross-Site Tool Execution for HTTP Servers without Authorization"* (fixed **1.4.1**, CVSS 3.1 `I:H`), plus null-Unicode and case-sensitivity issues. **Pin ≥ v1.9.0 and never set `DisableLocalhostProtection: true`.**

**Architectural mismatch to resolve now**: the UI is *not* an MCP client — it never sends `initialize`, has no `Mcp-Session-Id`, and `Stateless` mode cannot push notifications. So Streamable HTTP cannot be the UI transport. `frontend.md` already specifies `fetch` + a plain SSE endpoint, which is the right call.

### `github.com/sourcegraph/jsonrpc2` — **v0.2.3** (2026-09-10, MIT, 258 stars)

Genuinely maintained (commits through 2026-11-11) and correctly implements a `Conn` with handler + async callbacks. But its own README states **"Batch requests and responses are not yet supported"**, it knows nothing about MCP, and its `Conn` model wants a bidirectional `ReadWriteCloser` — which SSE is not. Adopting it means a third RPC stack (SDK + jsonrpc2 + bespoke SSE bridge).

### CSRF / DNS-rebinding middleware — **use the stdlib**

Go 1.25 added `net/http.CrossOriginProtection` (`NewCrossOriginProtection`, `AddTrustedOrigin`, `AddInsecureBypassPattern`, `Check`, `Handler`, `SetDenyHandler`), built on Sec-Fetch metadata and needing **no tokens or cookies**. This is the modern, correct Origin gate and it is already a first-class option on `StreamableHTTPOptions`.

**Verdict**: **WRAP** `github.com/modelcontextprotocol/go-sdk` **v1.9.0** for the MCP agent plane (stdio + future Streamable HTTP), driving tools through `mcp.AddTool` and internal verbs through `mcp.AddReceivingCustomMethod`. **KEEP BESPOKE** (~150 LOC) the UI plane: one `http.ServeMux` behind `http.NewCrossOriginProtection()` (trusted origin `http://127.0.0.1:<bound-port>`), a strict `Host` check against the *actually bound* addrand, the per-boot admin token for `meta_*`/`approval.*`, and a plain `/rpc/events` SSE endpoint — all fed from the **same** `Dispatch(ctx, method, json.RawMessage)` table the MCP handlers call. **Do not adopt** `sourcegraph/jsonrpc2`.

---

## 12. Capability-token scheme with monotonic attenuation + single-use execution

**Specified in**: `authority.md` §1 (immutable `session_grants`, lattice meet over 8 typed dimensions, `principal_token` + single-use `exec_tickets`), `schema_and_contracts.md` §2.2 and §3.

### `github.com/biscuit-auth/biscuit-go/v2` — **v2.2.2** (2026-10-14, Apache-2.0, 90 stars)

Unpacked and read the whole module. Findings:

- **Datalog schema v3.0 only** — `const MinSchemaVersion uint32 = 3; const MaxSchemaVersion uint32 = 3`. Upstream Biscuit spec v3.x already spans datalog `v3.0`–`v3.3`, so the Go port is *behind the format*.
- **No third-party blocks**: a full-text scan of every `.go` file for `ThirdParty` returns **zero hits**. Third-party blocks are where delegated attenuation actually lives.
- **Sealed tokens unimplemented**: `biscuit.go` contains `return nil, errors.New("biscuit: sealed token verification not implemented")`. Sealing is the mechanism that makes attenuation *monotonic-by-construction* (no un-attenuating after the fact).
- `RevocationIds() [][]byte` exists, but revocation is only a set of facts the *authorizer* supplies — there is no revocation store, no TTL, no single-use.
- Datalog runtime caps are hardcoded and low: `maxFacts: 1000`, `maxIterations: 100` — a grant lattice with per-path prefixes could brush that.
- No OSV advisories. Actively maintained (commits 2026-10-25), small contributor base (29 forks, 25 open issues).

**The categorical problem**: Biscuit, macaroons, PASETO, JWT and RFC 8693 are all **stateless bearer** schemes. Attenuation is free; **single-use is impossible without state**. ReAssay's `exec_tickets` is a stateful consumed-set consumed atomically inside one SQLite `UPDATE` — the token cannot replace it, so you would keep `exec_tickets` *and* add a signed token, i.e. two authorities.

### Macaroons — `gopkg.in/macaroon-bakery.v3` **v3.0.2** (2024-07, BSD-3), `github.com/go-macaroon/macaroon` **v1.0.0** (2019-06)

Bakery v3 is a *service* (needs a storage backend and an HTTP discharge endpoint); the bare library is unmaintained since 2019. Caveat semantics are additive-only and untyped: you cannot express "`allowed_ops ⊆ parent` AND `max_depth - 1` AND `wp_scopes` segment-safe prefix" as a caveat check without writing the checker — at which point the caveats add nothing but a signature.

### PASETO / JWT — `aidanwoods.dev/go-paseto` v1.6.0 (module path per its `go.mod`; tag 2025-12), `github.com/golang-jwt/jwt/v5` **v5.4.0** (2026-11-30)

Both fine libraries, both irrelevant: PASETO v4 and JWT give **signed claims, not attenuation**. Scope claims are a flat list; the lattice meet still has to be computed and enforced in SQL.

### RFC 8693 token exchange / RFC 9396 RAR

`RFC 8693` (PS) and `RFC 9396` (PS) define *how a client asks an STS for a narrowed token*. They presuppose an STS. For a single-process, single-writer, loopback-only app, standing up an STS to mint tokens you then re-validate against the same SQLite row is pure overhead — and it re-introduces a network boundary that `authority.md` deliberately eliminates.

### The decisive argument

`principal_token` is an **opaque high-entropy secret stored hashed in `turn_tokens`**, resolved by DB lookup per call. That is a *reference token*: there is **no forgery surface at all**, because the token is not self-describing. Capability tokens buy exactly one thing — verification without a DB read — and ReAssay has the DB in-process on every path, and *requires* the DB read anyway (grant attenuation is DB-trigger-enforced, taint is a DB column, `wait_state` is a DB column). Offline verification would be a security *regression*: it would let a token outlive the grant row it was attenuated from.

**Verdict**: **KEEP BESPOKE** `principal_token` + `exec_tickets` + the SQLite-enforced grant lattice. Do **not** wrap Biscuit (schema-lagging Go port, no third-party blocks, no sealing, low Datalog caps), macaroons (additive-only, untyped, unmaintained bare lib), PASETO/JWT (no attenuation), or RFC 8693 (requires an STS). Adopt exactly three *ideas*, not code: (a) hash the JCS-canonicalized grant tuple into `session_grants` so a grant snapshot is tamper-evident (§15 supplies the canonicalizer); (b) borrow Biscuit's `revocation_id` concept — store `block_sha256` per attenuating grant step so an audit can prove the chain; (c) borrow the "sealed" notion as a `sealed = 1` flag that forbids further child grants.

---

## 13. Idempotency / reservation pattern

**Specified in**: `schema_and_contracts.md` §1.3 (`context_send_reservations`, partial unique index, `IN_FLIGHT`/`COMMITTED`/`FAILED`/`UNKNOWN_INTERRUPTED`), `backend.md` §2.7, `concurrency.md`.

### Prior art, verified

- **Stripe**: `Idempotency-Key` up to 255 chars; keys pruned after ≥24 h; retry with the same key **replays the stored response, including errors**; **`409` if a request with the same key is concurrently in flight**; parameter mismatch under the same key fails rather than replaying.
- **IETF `draft-ietf-httpapi-idempotency-key-header-09`** (2026-11-21, Standards Track, expires 2027-05-25): defines key uniqueness, validity/expiry, and **§2.4 "Idempotency Fingerprint"** — "If the fingerprint matches, the request is a duplicate… If the fingerprint does not match, the resource fails the request and does not return the result of the original request." This is the missing vocabulary in our DDL.
- **`pgmq`** (PostgreSQL/MPL-2.0): "guarantees **exactly once** delivery *within* a visibility timeout… if the message is NOT deleted or archived within the visibility timeout, it will become visible again." Plus `read_ct`, `vt` renewal, and archive-not-delete for replay. This is the direct analogue of `expires_at_ms` + a sweeper.
- **Temporal**: activities are **at-least-once** and must be idempotent; workflow-ID dedupe is governed by an explicit *Reuse Policy* (allow-duplicate / reject-duplicate / terminate-if-running) and *Conflict Policy*. Heartbeats detect in-doubt executions — the analogue of the `UNKNOWN_INTERRUPTED` promotion.
- **Transactional outbox** (microservices.io): message written in the same transaction as business state, relayed at-least-once; requires an idempotent consumer. Reinforces "write the intent in the same tx as the state change" — which the reservation already does.
- **River** (`github.com/riverqueue/river` v-MPL-2.0, 5,965 stars): unique jobs by `ByArgs`/`ByPeriod`/`ByQueue`/`ByState` via a unique index, and it *does* support SQLite. Good corroboration that the unique-index idiom is the right mechanism, but it is a Postgres-shaped job runner — not adoptable for a 40-line table.

### Fit against the actual DDL (the load-bearing part)

```278:293:docs/engineering/schema_and_contracts.md
CREATE TABLE context_send_reservations (
  reservation_id   TEXT PRIMARY KEY,
  ...
  UNIQUE (context_id, idempotency_key)
);

CREATE UNIQUE INDEX uq_ctx_send_active
  ON context_send_reservations(context_id, expected_seq)
  WHERE status IN ('IN_FLIGHT', 'COMMITTED');
```

Three concrete defects:

1. **`UNKNOWN_INTERRUPTED` escapes the partial index.** After crash recovery promotes an orphaned `IN_FLIGHT` → `UNKNOWN_INTERRUPTED` (an `UPDATE`, legal — this table is *not* in the append-only trigger list), `expected_seq = N` becomes free. A new send can therefore reserve `(context_id, N)` and bill a second time while the human has not yet decided whether the first send actually landed. **Fix**: `WHERE status IN ('IN_FLIGHT','COMMITTED','UNKNOWN_INTERRUPTED')` — the row holds the slot until resolved. `FAILED` stays out, which is exactly what preserves "a FAILED send must never wedge the stream".
2. **Retry-with-same-key is under-specified against the table-level `UNIQUE (context_id, idempotency_key)`.** A duplicate key cannot `INSERT`; it must read the existing row. The spec never says so, and never says whether the prior outcome is replayed (Stripe) or errored (IETF §2.7 with fingerprint mismatch). Add `request_fingerprint BLOB` = JCS-SHA-256 of the outbound payload, and specify: same key + same fingerprint ⇒ replay stored outcome (including `FAILED`); same key + different fingerprint ⇒ `ErrIdempotencyKeyReuse`.
3. **No sweeper / lease-renewal story.** `expires_at_ms` exists but nothing renews it for a long streaming completion and nothing reclaims expired `IN_FLIGHT` rows on the happy path (only at startup). Specify a pgmq-style `vt` renewal (`context.send.heartbeat` extending `expires_at_ms`) and an expiry sweep that promotes expired `IN_FLIGHT` → `UNKNOWN_INTERRUPTED` **only when no in-process writer holds the reservation**. Add `attempt INTEGER NOT NULL DEFAULT 1` for bounded retries (pgmq's `read_ct`).

**Verdict**: **KEEP BESPOKE** the DDL and state machine (correct shape, right mechanism, ~40 lines; no library provides this) — but import the *recovery semantics* verbatim from the IETF draft (§2.3/§2.4/§2.7) and pgmq's visibility-timeout rules, and land the three fixes above before writing `context.send`. Do not adopt Temporal/River/pgmq as dependencies; they are documentation, not wheels, for a single-writer SQLite app.

---

## 15. RFC 8785 JCS in Go + AST normalization hashing

**Specified in**: `schema_and_contracts.md` §1.2 (`canonical_ast_json TEXT NOT NULL -- Deterministic RFC 8785 JCS`, `ast_sha256` PK) and §3 (`args_sha256` over rewritten concrete arguments).

### `github.com/gowebpki/jcs` — **v1.0.2** (2026-09-21, Apache-2.0, 29 stars) — **copy**

Read `jcs.go` end-to-end. It is RFC 8785-complete *and* hardened the ways that matter for hashing untrusted-derived data:

- `maxNestingDepth = 10000` (matches `encoding/json`), rejecting rather than `fatal: stack overflow`.
- Rejects **duplicate keys** (post-sort adjacent scan), **invalid UTF-8**, and **non-high/low surrogate pairs** — all three are JCS conformance requirements that naive ports skip.
- Enforces the RFC 8259 number grammar via `numberPattern` *before* `strconv.ParseFloat`, closing the "Go accepts hex floats / `+1` / `_` separators" divergence from ECMAScript.
- Performance was rewritten in 2026 against attacker-chosen shapes: O(n log n) `sort.Slice` instead of O(n²) linked-list insertion, single-pass serialization instead of O(n·depth) buffering, doubling growth past 256 elements, bounded error strings (`maxErrorTokenLength = 32`).
- Ships the **RFC test vectors** in `testdata/{input,output,outhex}` (the outhex form is the normative byte-level check) plus `fuzz_test.go`, `es6numfmt_test.go`, and a 100M-value ES6 number corpus reference.
- Has a real `go.mod` (`go 1.21`). OSV: none.

### `github.com/cyberphone/json-canonicalization` (upstream original) — **do not import directly**

Verified from the module zip: **the module has no `go.mod`**, so `go get` synthesizes one and the package lands at the unlovely import path `github.com/cyberphone/json-canonicalization/go/src/webpki.org/jsoncanonicalizer` on a **pseudo-version** (`v0.0.0-20261011152517-32a48195b9b2`). The algorithm is the same, but the code lacks the nesting limit, uses the O(n²) sorted-insert and O(n·depth) buffering, and has no fuzz harness. `gowebpki/jcs` is the cleaned-up fork *with the author's permission* and is the one to pin.

### The AST normalization layer (bespoke, unavoidable)

JCS canonicalizes **JSON syntax**, and says nothing about shell semantics. `ast_programs` dedup requires:

- **Strip `Pos`/`End`** from every node (they are offsets — ` fs_cat` with one extra leading space hashes differently).
- **Normalize quoting** to one canonical lexical form (re-print the word with `syntax.NewPrinter(Minify)` and then re-parse, or tag `SglQuoted`/`DblQuoted`-without-expansions as a single `Lit` in the projection).
- **Type-tag every node** and emit a fixed field order; omit absent optional fields entirely (never emit `null`).
- **Preserve argv order** (it is semantic) — sort only *object* keys, which JCS does anyway.

**Two concrete bugs to avoid, both verified in source**:

- Go's `encoding/json` escapes HTML by default (`<` → `\u003c`), while JCS mandates ECMAScript escaping. Marshal with `enc.SetEscapeHTML(false)` (as `typedjson` already does) **or**, better, never round-trip through `encoding/json` for the hashed form — build the canonical JSON bytes directly from the projection.
- Hashing `canonical_ast_json` alone is **version-unsafe**: a parser upgrade can change semantics while producing a structurally identical AST, and the `ast_sha256` PRIMARY KEY would then collide across grammar versions. Hash a domain-separated object instead:
  `ast_sha256 = SHA256(JCS({"grammar_version":"reassay-sh-v1","compiler_version":"<mvdan v3.15.0>","ast":<projection>}))`.
  Keep the two version columns for queryability, but let the hash carry them.

**Verdict**: **COPY** `github.com/gowebpki/jcs` **v1.0.2** verbatim for the JSON layer, and validate at build time against the shipped `testdata/outhex` vectors. **KEEP BESPOKE** the AST→canonical-projection pass and the domain-separated hash preimage; add the property test `parse(x) ≡ parse(y) ⇒ hash(x) == hash(y)` over an explicit equivalence corpus (quoting style, whitespace, redundant quoting, `--` placement, glob vs literal), and the converse test that semantically *different* invocations never collide (`fs_rm a b` vs `fs_rm b a` is the same op with different argv order — argv order must be in the hash).

---

## 18. SSRF-hardened HTTP client in Go

**Specified in**: `workspace.md` §2 (Quarantined `curl`), `wheel_inventory.md` item 18. Constraints: fetches land **only** in the quarantine workspace; **2 MiB** cap; per-hop redirect re-validation; pinned-IP dialing; IPv4-mapped IPv6 / NAT64 / cloud-metadata coverage.

### `github.com/doyensec/safeurl` — **v0.2.6** (2026-11-30, Apache-2.0, 116 stars)

Read `client.go`, `config.go`, `ip.go`, `cidr_utils.go`. The good part is real: it validates inside `net.Dialer.Control`, i.e. against **the resolved IP of the socket actually being opened**, which is the correct anti-TOCTOU construction (no re-resolution between check and connect). Because `Control` runs per connection, redirects are re-validated **at dial time** on every hop for free — better than URL-level checks.

The problems:

- **It already shipped a blocklist miss**: `GHSA-xgch-x3mx-cm3c` / `GO-2026-5997`, *"safeurl is Missing IPv6 CIDR Ranges in Blocklist"*, fixed in **0.2.4** (2026-07-15). That is direct evidence that an enumeration-based denylist in a 116-star library lags the registry.
- Its posture is **deny-by-enumeration**: `privateNetworks` is a ~41-entry hand-curated list. Unknown/future special-purpose space is allowed by default.
- `SetTransport` **panics** if the transport defines `Dial`/`DialTLS`/`DialTLSContext`, and `GetIPsInCIRDRange` calls `log.Fatal` — awkward for a library you intend to harden further.
- `IsIPv6Enabled` defaults **false**, blocking `tcp6` wholesale — safe but crude if the user's network is v6-only.

### `code.dny.dev/ssrf` — **v0.3.0** (2026-07-07, MIT, module `github.com/daenney/ssrf`) — **better fit**

Read the full module. Structurally stronger for exactly this threat model:

- **Default-deny for IPv6**: `IPv6GlobalUnicast = 2000::/3`; anything outside it is refused outright, then the IANA special-purpose IPv6 entries are denied *within* it. You cannot forget an IPv6 transition mechanism — it is denied by not being global unicast.
- **Denylist is generated from the IANA CSVs** (`iana-ipv4-special-registry-1.csv`, `…-ipv6-…csv`) by a checked-in `ssrfgen` tool, with a committed generated file (`WARNING: This file is generated by ssrfgen. DO NOT EDIT.`). The list cannot silently rot the way `safeurl`'s did.
- `netip`-based (`SafeAddr(netip.Addr)`, `SafeAddrPort`), networks default to `tcp4`/`tcp6` only, ports default to `80,443`, and `Safe` is designed to be the `net.Dialer.Control` func.
- Covers `64:ff9b::/96` + `64:ff9b:1::/48` (NAT64, **denied**, with an explicit `IPv6NAT64Prefix` opt-in constant and a documented warning that allowing it re-admits `64:ff9b::7f00:1` = 127.0.0.1), `::ffff:0:0:0/96`, `100.64.0.0/10`, `169.254.0.0/16`, `2002::/16`, `fc00::/7`.
- OSV: none.

**What neither library does, and you must add bespoke**:

- **Azure `168.63.129.16`** is *public* address space, so an IANA-derived denylist will not contain it (`safeurl` hardcodes it — copy that). Add it explicitly, plus `fd00:ec2::254` (AWS IMDSv6; already non-global → covered, but assert it in tests).
- **`metadata.google.internal`** resolves to `169.254.169.254` → covered by link-local; assert in tests rather than by name lookup.
- **`Proxy: nil`** on the `http.Transport`. A user's `HTTP_PROXY`/`HTTPS_PROXY` would otherwise route the fetch through a proxy that resolves the name, defeating `Control` entirely.
- **2 MiB cap** = `http.MaxBytesReader` equivalent on the response body (`io.LimitReader`) **plus** a `Content-Length` pre-check and a `ResponseHeaderTimeout`, and the bytes must be *streamed into the quarantine workspace* (temp file inside the quarantine root, `O_EXCL`, then rename) — never buffered in memory then written.
- **`CheckRedirect`**: cap at ~5 hops, strip `Authorization`/`Cookie` on cross-origin hops, and refuse `Location` schemes other than `http`/`https`.
- **`tls.Config{MinVersion: tls.VersionTLS12}`**; no `InsecureSkipVerify` path, ever.
- **Test corpus of known bypass payloads** (red-team, not unit test): decimal/IPv4-short (`2130706433`), octal (`0177.0.0.1`), IPv6-mapped (`::ffff:127.0.0.1`), NAT64-encoded (`64:ff9b::7f00:1`), 6to4 (`2002:7f00:1::`), trailing-dot FQDN, `@`-userinfo confusion, DNS rebinding via short-TTL, redirect-to-metadata.

**Verdict**: **WRAP** `code.dny.dev/ssrf` **v0.3.0** as the single `net.Dialer.Control` validator (default-deny, IANA-derived, `netip`), superseding the `doyensec/safeurl` plan in `wheel_inventory.md` item 18 — `safeurl`'s 2026 blocklist advisory is the reason. **KEEP BESPOKE**: the Azure `168.63.129.16` pin, `Proxy: nil`, the 2 MiB streamed cap, redirect policy/header stripping, the quarantine-only destination, and the SSRF bypass corpus. Never validate a URL up front and dial later — validate **only** at dial time, and never resolve-and-rebind yourself.

---

## Appendix — Pinned set

| Item | Pin | License | Verdict |
|---|---|---|---|
| 2 | `mvdan.cc/sh/v3` `v3.15.0` (`syntax`, `syntax/typedjson`) | BSD-3-Clause | COPY parse / KEEP BESPOKE filter |
| 2 | — `tree-sitter-bash` rejected (cgo, untyped, error-tolerant) | — | reject |
| 9 | `github.com/modelcontextprotocol/go-sdk` `v1.9.0` (≥1.4.1 mandatory) | Apache-2.0 | WRAP (agent plane) |
| 9 | `net/http.CrossOriginProtection` (Go ≥1.25) | BSD-3-Clause (Go) | COPY (Origin gate) |
| 9 | `github.com/sourcegraph/jsonrpc2` `v0.2.3` | MIT | reject |
| 12 | none | — | KEEP BESPOKE |
| 13 | none (IETF draft-09 + pgmq semantics as docs) | — | KEEP BESPOKE + 3 fixes |
| 15 | `github.com/gowebpki/jcs` `v1.0.2` | Apache-2.0 | COPY JCS / KEEP BESPOKE AST form |
| 18 | `code.dny.dev/ssrf` `v0.3.0` | MIT | WRAP (`Dialer.Control`) |
| 18 | `github.com/doyensec/safeurl` `v0.2.6` | Apache-2.0 | superseded (see §18) |
