# Research: Observability, Provider Adapters, Pagination, Process Supervision, Compaction

> Scope: items 6, 10, 14, 17, 21 of the ReAssay dependency-evaluation pass. Snapshot date **2026-12-02**. Every version/date below was read from a primary source (registry API, upstream repo file, or vendor doc) on that date. Where a claim is inference rather than observation it is marked *(inferred)*.
>
> Verdict vocabulary: **COPY** = take the library at an exact pinned version; **WRAP** = pin upstream and port/adapt its contract into ReAssay's Go code, never vendoring its runtime; **KEEP BESPOKE** = build it ourselves, reusing only the published design lessons.

---

## Executive Summary

1. **Item 6 — WRAP `go.opentelemetry.io/otel/sdk v1.47.0` (Apache-2.0); KEEP BESPOKE the store.** Integrate through a custom **`SpanProcessor`, not a `SpanExporter`**: an exporter only ever sees *ended* spans, so it cannot populate `trace_span_starts` and would erase the in-flight evidence that `WaitingTool` recovery depends on. GenAI semconv is **not stable** — moved out to `semantic-conventions-genai`, `v0.1.0` (2026-11-21) with breaking renames, every attribute still `Development` — and the `gen_ai` namespace has already been **deleted from mainline Go semconv**: `semconv/v1.41.0` has it, `v1.42.0`/`v1.43.0` have zero, so `gen_ai.*` must be a pinned ReAssay constant table, never a floating import.
2. **Item 10 — WRAP both adapter layers; the language boundary rules out COPY.** Pi (`pi-ai 1.7.0`, tag `v1.7.0`) and OpenCode (`@opencode/ai 2.4.3`, tag `v2.4.3`), both MIT, jointly cover OpenAI chat + Responses, Anthropic, Gemini, incl. per-model `thinkingLevelMap` and opaque reasoning replay. Pi's replay gate is literally `(provider, api, model)` equality — upstream already implements the *policy* behind `opaque_origin_tag`; ReAssay's real additions are the **storage split** and the **send-reservation guard** (absent upstream). Both version tags exist, which is stronger than a branch HEAD; keep upstream as an executable fixture, not a dependency.
3. **Item 14 — COPY `@tanstack/react-query 5.108.4` + `eventsource-parser 4.1.3` (MIT); KEEP BESPOKE the cursor.** SQLite row values (≥3.15) turn keyset paging on `(hlc_wall_ms, hlc_counter, tx_seq)` into one index seek with an N+1 `has_more`. Use `fetch` + `ReadableStream` for SSE, **never native `EventSource`** — it cannot send the admin-token header, so `Last-Event-ID` replay is out of reach.
4. **Item 17 — KEEP BESPOKE everywhere.** ~200 lines over `golang.org/x/sys/windows v0.50.0` Job Objects (skip `go-winjob`, dead since 2020) plus Linux Landlock (`go-landlock v0.11.2`) + cgroup v2 `cgroup.kill` + subreaper beats `bwrap` (LGPL-2.1, userns-only, increasingly AppArmor-blocked on Ubuntu 23.10+) and `nsjail` (privilege/cgroup-hungry). Lease release = supervisor exited ∧ `ACTIVE_PROCESS_ZERO`/`populated 0`; containerd's shim is a *pattern*, not a dependency.
5. **Item 21 — KEEP BESPOKE; every candidate is stale, lossy, or a whole runtime.** LLMLingua (last PyPI 2024-04) deletes tokens, i.e. paths and code; mem0 needs a vector store + LLM extractor; LangChain summary memory is deprecated for removal in 2.0; **rebuff is archived** (last commit 2024-01); Letta is an agent runtime. Steal only MemTX-style transactional commit and AgentDojo as the eval harness — and reframe `/compact` injection as *provenance + replayability under an already-enforcing authority gate*, not containment.

---

## 6. OpenTelemetry integration for a local embedded store

### 6.1 SDK choice

| Candidate | Status 2026-12-02 | License | Fit |
|---|---|---|---|
| `go.opentelemetry.io/otel/sdk` **v1.47.0** (2026-10-02) | Active (repo pushed same day; 6.6k★) | Apache-2.0 | **Selected.** Trace API/SDK stable; v1.47.0 also shipped the first stable **Logs** API/SDK. Requires Go 1.26.0. |
| `otlptracehttp` v1.47.0 | Active | Apache-2.0 | Optional egress path only (taint-gated). |
| `semconv/v1.41.0` (bundled in otel-go v1.47.0) | Generated from semconv v1.41.0 | Apache-2.0 | Supplies `attribute.Key` constants incl. the `gen_ai.*` set; only `genaiconv/metric.go` exists for metrics — **no span helper package**. |

> **Pin `semconv/v1.41.0` explicitly — it is the last Go semconv release that contains `gen_ai.*`.** Verified by grepping `semconv/<v>/attribute_group.go` at tag `v1.47.0`: `v1.41.0` has 76 namespaces including `gen_ai` (154 `gen_ai.` occurrences, `GenAIInputMessagesKey`, `GenAIProviderNameKey`, `GenAIUsageInputTokensKey`), while **`v1.42.0` and `v1.43.0` have 73 namespaces and zero `gen_ai`**. That is the GenAI namespace being carved out to `semantic-conventions-genai`, and it means the default/newest semconv import path silently loses every LLM attribute. Never let a `go.opentelemetry.io/otel/semconv/...` bump float.
| `semantic-conventions-genai` v0.1.0 | Active but **all-`Development`**, breaking at v0.1.0 | Apache-2.0 | Reference for attribute *names*, not a dependency. Go module is only a pseudo-version (`v0.0.0-20261014115815-…)`. |
| `wperron/sqliteexporter` | Abandoned (last push 2024-02, 4★) | MIT | Reject. |
| `chord/telemetry-sqlite` (Pi) | Active, TypeScript | MIT | Design reference only (see §6.4). |

The OTel Collector contrib tree has **no SQLite exporter** (verified against `exporter/` at `main`: alertmanager, aws*, azure*, clickhouse, coralogix, datadog, elasticsearch, file, kafka, prometheusremotewrite, sentry, …). There is no upstream store to adopt and none to conflict with.

### 6.2 The integration point is a `SpanProcessor`, not a `SpanExporter`

`SpanExporter.ExportSpans(ctx, []ReadOnlySpan)` is fed **only** by the processors, and by default only when a span ends. ReAssay's schema deliberately splits `trace_span_starts` from `trace_span_ends` so that **an unfinished span leaves evidence**. Two consequences:

- A `SpanExporter` cannot populate `trace_span_starts` at start time. Writing both rows at end time would (a) lose every span that was in flight when the process died — precisely the case `sessions.wait_state = 'WaitingTool'` startup reconciliation must detect — and (b) make "append-only" a lie about arrival order relative to `context_events`.
- `SpanProcessor.OnStart(ctx, ReadWriteSpan)` / `OnEnd(ReadOnlySpan)` fire at the right moments. Both are **synchronous and must not block** (upstream comment: "called synchronously and hence not block"), and ReAssay has exactly one SQLite writer.

So: **custom processor → buffered channel → single writer goroutine → one SQLite transaction per batch**, with `Shutdown`/`ForceFlush` draining the channel. Do **not** use `BatchSpanProcessor` for the local sink (its `DefaultMaxQueueSize` 2048 / `DefaultMaxExportBatchSize` 512 / `DefaultExportTimeout` 30 s are tuned for network export, and it silently drops on overflow). Use `BatchSpanProcessor` + `otlptracehttp` only for the optional remote sink.

```go
// shape only — not a spec
type sqliteProcessor struct{ ch chan spanRecord; done chan struct{} }
func (p *sqliteProcessor) OnStart(ctx context.Context, s sdktrace.ReadWriteSpan) { /* non-blocking send: starts row */ }
func (p *sqliteProcessor) OnEnd(s sdktrace.ReadOnlySpan)                        { /* non-blocking send: ends row + events */ }
```

### 6.3 Correlation to `tx_seq` / `snap_id`

Span attributes are the wrong carrier for correlation: the span is created **before** the transaction exists, and attributes are immutable after start except via the limited `SetAttributes` path. Correct pattern:

- Correlation travels in the **`context.Context`** as a mutable holder that the OCC commit fills in (`tx_seq`, `base_snap_id`, `new_snap_id`, `invocation_id`), read by the processor at `OnEnd`.
- The columns already exist (`trace_span_starts.tx_seq`, `input_snap_id`, `trace_span_ends.output_snap_id`) — write them as **typed columns**, not JSON, so keyset reads and joins stay index-only.
- Keep `attributes_json` for genuinely span-local data (`gen_ai.*`, `reassay.model.*`), and cap it: `sdktrace.NewSpanLimits()` defaults are 128 attributes / 128 events / unlimited value length. Set `AttributeValueLengthLimit` explicitly (e.g. 4096) — *unlimited* is the default and is a payload-size footgun that collides with the 50 MiB rule in `frontend.md`.

### 6.4 Append-only + later export to a real collector

Both directions are cheap once the tables are the source of truth:

- **Forward (live):** a second `SpanProcessor` (or one composite) fans out to `otlptracehttp`. It is registered/unregistered at runtime, so enabling export never restarts the tracer provider.
- **Backfill (historical):** `sdktrace/tracetest.SpanStub` is an exported type that satisfies `ReadOnlySpan`. Rebuild a `SpanStub` from a `trace_span_*` row set (starts ⋈ ends ⋈ events) and hand it to a standard OTLP exporter. **No re-execution, no new schema.** This is the mechanism that makes "later export to a real collector" a config change rather than a migration.
- Taint: the exporter is a `net_domains`-class egress; gate it on `tainted_private = 1` exactly like the endpoint gate, and default `attributes_json` to **not** carrying `gen_ai.input.messages` (which contains full prompts). Pi's own guidance is the same shape: opaque propagation, no exporter in the contract package.

### 6.5 Concrete 2026 semconv hazards

- `v0.1.0` renamed `gen_ai.inference.client` → `gen_ai.client.inference`, replaced `gen_ai.client.token.usage` + `gen_ai.token.type` with per-direction histograms, renamed `usage.cache_creation` → `usage.cache_write`, and merged `invoke_workflow` into `invoke_agent`. Anything written against 2025 docs is wrong.
- Span naming rule is now `{gen_ai.operation.name} {gen_ai.request.model}` — that collides with ReAssay's `trace_span_starts.name` values (`fs_sed`, `context.send`). Keep ReAssay names canonical and **put the OTel-conformant name in an attribute**, mapping only at export time.
- `gen_ai.conversation.compacted` (boolean) exists in the new repo and is a free win for §21: every post-`/compact` send should set it.
- **The `gen_ai` namespace was deleted from the main Go semconv package after v1.41.0** (see §6.1). Any code path that resolves "latest semconv" compiles but emits zero GenAI attributes — a silent, total observability loss rather than a build error. Test for it: assert the tracer provider's scope records at least one `gen_ai.operation.name`.

**Verdict: WRAP** — `go.opentelemetry.io/otel/sdk v1.47.0` (Apache-2.0) driven by a bespoke `SpanProcessor`; `otlptracehttp v1.47.0` as optional taint-gated egress; `trace_span_*` schema and all `gen_ai.*` keys **KEEP BESPOKE** as a pinned constant table.

---

## 10. Do Pi `packages/ai` + OpenCode cover the declared adapter matrix?

### 10.1 Upstream pins

| Project | Pin | License | Status |
|---|---|---|---|
| Pi `earendil-works/pi` | HEAD `e00d10b5cc01072b4e91c323ed90b67d6cd5995f` (2026-12-02T05:05Z); package `@earendil-works/pi-ai` **1.7.0** — tag **`v1.7.0` exists and carries `"version": "1.7.0"`**; npm `dist-tags.latest` is also `1.7.0` | MIT | Very active (125k★). |
| OpenCode `sst/opencode` (→ `anomalyco/opencode`) | HEAD `d4cdd4562fe0db6a92011ee8f29037a2eb68437c` (2026-12-02T05:22Z); package `@opencode/ai` **2.4.3** — tag **`v2.4.3` exists and carries `"version": "2.4.3"`**; npm `dist-tags.latest` is also `2.4.3` | MIT | Very active (230k★). |

A note on pinning granularity: both projects actually publish **release tags matching the package version**, so a tag is available *and* is stronger than a branch HEAD — a tag is immutable, whereas `main`/`dev` move under you (both repos were pushed within 30 min of this snapshot). Prefer `v1.7.0` / `v2.4.3`; record the accompanying HEAD SHA only as provenance for the code read on 2026-12-02, not as the pin, since HEAD already contains commits newer than those tags.

Both are pre-1.0-semver in spirit: Pi's `KnownApi` union grows by addition, and OpenCode explicitly ships *protocols* separately from *providers* precisely so this churn is contained. **Pin a tag or commit, never a range**; treat an upstream bump as a reviewed event with a fixture diff.

### 10.2 Matrix coverage — covered, all four wires

Pi `KnownApi` includes `openai-completions`, `openai-responses`, `azure-openai-responses`, `openai-codex-responses`, `anthropic-messages`, `google-generative-ai`, `google-vertex`, `bedrock-converse-stream`, `mistral-conversations`. OpenCode `packages/ai/src/protocols/` ships `openai-chat`, `openai-responses`, `anthropic-messages` with providers layered per-vendor (`providers/google/gemini.ts`, `providers/openai-compatible*`, `providers/zai|minimax|moonshot/*`).

| ReAssay need | Pi evidence | OpenCode evidence |
|---|---|---|
| `canonical_blocks: text / tool_call / tool_result` | `TextContent`, `ToolCall{id,name,arguments}`, `ToolResultMessage` | `TextPart`/`ToolCallPart`/`ToolResultPart` in `schema/`, `ReasoningPart` in `generation.ts` |
| `provider_opaque_blocks` | `ThinkingContent{thinking, thinkingSignature, redacted}`; `ToolCall.thoughtSignature`; `TextContent.textSignature` | `reasoning_details` dialects: `reasoning.text`, `reasoning.summary`, `reasoning.encrypted`, Kimi `{type:"encrypted", encrypted}`, `reasoning_opaque` (GitHub Copilot), `thought_signature` (Gemini-compat) |
| Anthropic signature / redacted | `thinkingSignature = block.signature`; `redacted_thinking` → `thinkingSignature = data`, `redacted: true` | same shape |
| OpenAI Responses encrypted reasoning | `params.include = ["reasoning.encrypted_content"]`; replay gated on same model | `reasoning.encrypted` detail replay |
| Gemini thought signatures | `part.thoughtSignature` preserved on content and tool calls | `google: { thought_signature }` |
| `thinking_effort` per model | `THINKING_LEVELS = [minimal, low, medium, high, xhigh, max]`, `MODEL_THINKING_LEVELS = [off, …]`, `ThinkingLevelMap` (per-level provider string, `null` = hide level), `ThinkingBudgets`, plus `compat-schema.ts` `thinkingFormat` enum (`openai`/`openrouter`/`deepseek`/`together`/`baseten`/`zai`/`qwen`/`qwen-chat-template`/`chat-template`/`string-thinking`) | per-protocol `reasoning_effort`, `thinking.effort`, vendor `thinking.type`, Qwen `enable_thinking`, chat-template kwargs |

Pi's `thinkingLevelMap` is the strongest single find for ReAssay: it is *exactly* the "per-model adapted `thinking_effort`, never one rigid global enum" requirement from `session.md` §3, already stress-tested across ~35 providers. Also relevant: `AssistantMessage` records both `thinkingLevel` (requested) and `providerThinkingLevel` (native value actually sent) — ReAssay's `context_events.model_spec_json` should carry the same pair, because "effort: high" means different wire bytes per endpoint.

### 10.3 The two claimed ReAssay additions — one is narrower than the doc implies, one is real

**(a) `opaque_origin_tag` replay gate — upstream already implements the *semantics*, not the *storage*.** Pi's `transformMessages` computes `isSameModel = msg.provider === model.provider && msg.api === model.api && msg.model === model.id` and drops foreign thinking blocks with the reasoning spelled out in the comment: signatures are only valid for the producing model, and replaying readable thinking makes the new model treat it as visible reply. That is the same triple as `(endpoint_id, wire_protocol, model_id)` modulo renaming.

What upstream does **not** do is ReAssay's actual distinction: upstream stores thinking **inline in the assistant message** and filters at projection time; it cannot answer "what did the model emit, exactly, under which tag" after the fact, and it cannot keep the block while hiding it. ReAssay's `canonical_blocks_json` / `provider_opaque_blocks_json` split **plus** the `CHECK (provider_opaque_blocks_json = '[]' OR opaque_origin_tag IS NOT NULL)` constraint is a genuine, defensible addition — but it is a *schema and replay-policy* addition, not an adapter-layer one. Say so in the spec; otherwise a reviewer will read item 10 as already-solved upstream and the constraint will drift.

**(b) send-reservation billing guard — genuinely absent upstream.** Neither Pi (`Provider.stream/complete`, no reservation concept) nor OpenCode (`compaction` / `route` / `generation` layers — `CompactionOperations`, `CheckpointRequest`) implements pre-egress reservation keyed on `(context_id, expected_seq)`. `context_send_reservations` is 100% ReAssay. This is the item's load-bearing claim; keep it.

### 10.4 Why COPY is not available

The upstreams are TypeScript/ESM on `@anthropic-ai/sdk`, `openai@7.59.0`, `@google/genai@3.6.1` and runtime-`fetch`. ReAssay is Go with a strict no-shell-out, single-writer posture. Copying source is not a build; it is a rewrite with extra steps. Copy the **contract shapes** (`Content` union, level map, compat matrix) into Go structs, and keep the upstream as a *conformance fixture*: a small Node script that runs a fixed transcript through Pi and emits expected request JSON, diffed in CI against the Go adapter's output. That is the only anti-drift mechanism that survives an upstream refactor.

**Verdict: WRAP** — pin Pi tag `v1.7.0` (`pi-ai 1.7.0`, MIT) and OpenCode tag `v2.4.3` (`@opencode/ai 2.4.3`, MIT); port `thinkingLevelMap` + the `(provider, api, model)` replay gate + the vendor compat matrix into Go; keep `opaque_origin_tag` **storage split** and `context_send_reservations` as the only two bespoke layers, and record both as intentional additions in `session.md`.

---

## 14. Keyset pagination + resumable streaming

### 14.1 Cursor on a composite sort key

SQLite supports row values since **3.15** and optimizes `(a,b) > (?,?)` into a single index seek — this is the documented "Scrolling Window Queries" use case. Cursors therefore need no library at all:

```sql
SELECT * FROM trace_span_starts
 WHERE session_id = ?
   AND (start_time_ns, span_id) > (?, ?)
 ORDER BY start_time_ns, span_id
 LIMIT ? + 1;                       -- fetch N+1 to compute has_more without COUNT
```

Rules that matter for "never skip/duplicate as new commits land":

- **Descending sort needs a mirrored predicate.** `ORDER BY start_time_ns DESC` cannot use `(a,b) > (?,?)`; either store a negated/`-start_time_ns` companion column or write the expanded predicate `(a < ?) OR (a = ? AND b < ?)`. Do not mix `ASC`/`DESC` within the row value — SQLite's row-value comparison is uniform-direction.
- **`span_id` is the tiebreaker, not `hlc_counter`.** Two spans genuinely can share an HLC tuple in a batched commit; `span_id` (16-hex, unique per `trace_span_starts`) makes the order total. For `history.query` the corresponding total order is `(hlc_wall_ms, hlc_counter, tx_seq)`.
- **Append-only makes forward paging stable, but not "filtered" paging.** A page filtered on `status_code`/`duration` reads `trace_span_ends`, so a span that finishes mid-page can enter an already-passed window. Rule: **paginate on start-key only**, filter client-side, and expose open spans (`no ends row yet`) as a separate live tail rather than as page content.
- **Bound the payload, not just the page.** A cursor fixes row count, not row size. Per-row enforcement: `attributes_json` ≤ 4 KiB stored (server truncates and sets `attributes_truncated = 1`), tool results over ~64 KiB replaced by a preview + CAS pointer, and a hard `LIMIT` ceiling of a few hundred rows. That is how the 50 MiB / 2–3k-node budget becomes a property of the API rather than a hope.

### 14.2 Resumable SSE

Per WHATWG HTML §9.2.4, `Last-Event-ID` is an HTTP **request** header carrying the client's "last event ID string" on reconnect; the value is essentially any UTF-8 string without U+0000, U+000A, U+000D. So encode the cursor as `"<hlc_wall_ms>.<hlc_counter>.<tx_seq>"` — pure ASCII, no newline, human-readable in logs, and trivially parsed into the row value above.

One constraint decides the client: **`EventSource` cannot set request headers.** ReAssay's `/rpc/events` needs the per-boot admin token, and `EventSource` also gives no control over retry/replay. Use `fetch()` + `ReadableStream` + `eventsource-parser` (4.1.3, MIT, spec-compliant incremental parser) and re-send the cursor yourself on reconnect. `frontend.md` already mandates fetch+SSE, and `schema_and_contracts.md` §3 already requires the token — so this is confirmation, not a change.

Note the spec's own caveat: replay is **not a snapshot**. `frontend.md` §5.2 already handles this with "append if `seq == maxKnown+1`, else mark tail dirty"; the same rule applies to trace spans (gap in `start_time_ns` ⇒ refetch the window, never backfill blindly).

### 14.3 Client state

- `@tanstack/react-query` **5.108.4** (MIT, published 2026-11-23). Verified in `query-core` typings: `initialPageParam`, `getNextPageParam`, `maxPages`, `InfiniteData`, `keepPreviousData`.
- Use `useInfiniteQuery` with `maxPages` set (e.g. 20) so the tail is bounded, and `getNextPageParam: last => last.nextCursor`.
- `experimental_streamedQuery` exists in 5.108 but is **experimental** and its `refetchMode: 'append'` semantics are "append chunks into the cached array" — do not build the live tail on it. SSE notifications must land via `queryClient.setQueryData` appending a page, matching the existing "never refetch the prefix" invariant.
- `snapId`-pinned keys stay permanently cacheable (already specified). Only head/tail keys mutate.

**Verdict: COPY `@tanstack/react-query 5.108.4` (MIT) and `eventsource-parser 4.1.3` (MIT); KEEP BESPOKE** the cursor encoding, the row-value SQL, the N+1 `has_more`, and the per-row size caps.

---

## 17. Process supervision & sandbox orchestration

### 17.1 Windows Job Objects — the exact guarantees

From the Win32 docs (read 2026-12-02):

- Children created by `CreateProcess` **inherit** the job by default. Children created via `Win32_Process.Create` (WMI) **do not**. `JOB_OBJECT_LIMIT_BREAKAWAY_OK` / `_SILENT_BREAKAWAY_OK` let children leave.
- `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`: closing the last job handle **terminates all associated processes**, and for a nested job also all processes in child jobs. This is the grandchild reaping guarantee, and it works *because* the kernel does it — no user-mode reaper can race it.
- Nested jobs require Windows 8 / Server 2012+.
- `PROC_THREAD_ATTRIBUTE_JOB_LIST` (Win10 / Server 2016+) assigns the job **at creation**, which removes the classic `CreateProcess` → `AssignProcessToJobObject` race where a fast child spawns a grandchild before the parent is in the job. Fallback for older targets: `CREATE_SUSPENDED` → assign → `ResumeThread`.

Practical residue, worth stating honestly in `authority.md`:

- A WMI-spawned grandchild escapes. Nothing in the Job Object API prevents it. Detect, do not pretend: subscribe a completion port (`JobObjectAssociateCompletionPortInformation`) and treat `JOB_OBJECT_MSG_ACTIVE_PROCESS_ZERO` as the *lease-release predicate*, with `QueryInformationJobObject(JobObjectBasicAccountingInformation)` as a pre-flight "is the job really empty" check.
- Ownership of the handle decides the failure mode. If the **slot supervisor** holds the only handle and it is killed hard, handles close → job dies → correct. If the *daemon* holds it, daemon crash also kills the slot. Choose deliberately: daemon-held gives "zero zombies even if supervisor is wedged", supervisor-held gives slot isolation. Recommended: **both** — supervisor holds the job for its slot, daemon holds a duplicate handle and can `TerminateJobObject` + verify empty before re-leasing.
- `golang.org/x/sys/windows` **v0.50.0** already exposes `CreateJobObject`, `AssignProcessToJobObject`, `SetInformationJobObject`, `QueryInformationJobObject`, `TerminateJobObject`, `JOBOBJECT_EXTENDED_LIMIT_INFORMATION`, `JobObjectExtendedLimitInformation`, `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`. `go-winjob` (v1.0.0, last commit 2020-07) adds only sugar on top of a dead dependency. **Write the ~200 lines.**

### 17.2 Linux — pick Landlock + cgroup v2, not bwrap/nsjail

| Option | License | 2026 reality |
|---|---|---|
| `bubblewrap` | **LGPL-2.1** | Active (2026-11). Setuid mode **removed**; requires unprivileged userns. Distribution kernels increasingly restrict unprivileged userns (Ubuntu 23.10+ AppArmor profiles), so "bwrap just works" is no longer a safe assumption. |
| `nsjail` | Apache-2.0 | Active (2026-11). Namespaces + Kafel seccomp + cgroup v1/v2, but assumes privileged/userns availability and a protobuf config surface — heavy for a per-slot local toolchain run. |
| **Landlock** (in-kernel LSM) | kernel; `go-landlock` **v0.11.2** MIT | ABI v1 since Linux 5.13; **no privilege, no userns, no daemon**. FS rights, TCP (ABI v4), UDP (ABI v10), capability/namespace scoping (ABI v12). Must be feature-detected at runtime (`landlock_create_ruleset(NULL,0,VERSION)`) and degraded, not assumed. |
| cgroup v2 `cgroup.kill` | kernel | Writing `1` SIGKILLs the whole subtree, **handles concurrent forks**, protected against migration. The Linux analogue of `KILL_ON_JOB_CLOSE`, and the thing that makes "no orphan before re-lease" checkable (`cgroup.events` → `populated 0`). |
| `PR_SET_CHILD_SUBREAPER` / `pidfd_open` (5.3+) | kernel | Subreaper makes the supervisor the reaper of orphaned descendants; `pidfd` gives race-free death detection without PID reuse hazards. |

Landlock's own documented limitation is worth reading before claiming completeness: it cannot restrict access to non-filesystem objects reached through `/proc/<pid>/fd/*`, and it does not block `chroot(2)`. Sandbox claims must be scoped to "filesystem rights within the slot's mount tree + declared TCP ports", not "containment".

### 17.3 What to actually steal from containerd shims

The shim-v2 pattern is: one supervisor process per task, it becomes the child subreaper, it owns stdio and the exit status, and the runtime's per-task state lives in the shim rather than in the daemon. Map that to ReAssay: **one supervisor process per staging slot; supervisor holds the Job Object / cgroup / Landlock domain; slot lease is released only after (supervisor exited) ∧ (job ACTIVE_PROCESS_ZERO | cgroup.events populated 0) ∧ (no live pidfd).** That is the `concurrency.md` "slot is never re-leased until the prior Job Object / `bwrap` process group is confirmed dead" rule, made mechanical.

**Verdict: KEEP BESPOKE** — thin `golang.org/x/sys/windows v0.50.0` Job Object wrapper (drop `go-winjob`); Linux = `go-landlock v0.11.2` + cgroup v2 `cgroup.kill` + subreaper, with `bwrap`/`nsjail` as *optional* exec wrappers rather than runtime dependencies; copy containerd's shim topology as a pattern only.

---

## 21. Context-compaction + prompt-injection prior art

### 21.1 Status of the named projects (verified 2026-12-02)

| Project | Latest release | Last commit | License | Runtime fit |
|---|---|---|---|---|
| **LLMLingua / LLMLingua-2** | PyPI `llmlingua 0.2.2`, **2024-04-09** (no release in 2.5 y) | 2026-11-24 (docs/adjacent work) | MIT | **Reject for `/compact`.** Token-level compression with a small LM; it deletes and merges tokens. Paths, identifiers, diffs, and `\n` structure are exactly what it drops. Compression ratios quoted up to 20× are for prose/RAG. |
| **MemGPT / Letta** | `letta 0.34.12` (PyPI, 2026-10-12); **`@letta-ai/letta-code 0.34.78`** (npm) | `letta-code` 2026-12-02 | Apache-2.0 (both) | Reject as dependency; **high-value prior art**. `letta/letta` now hosts only the retired V1 server (`archive` branch); active code is `letta-ai/letta-code`. Note the version drift — the Python `letta` package (0.34.12) lags the npm harness (0.34.78) by ~2 months, so cite the npm version when describing the current runtime. |
| **mem0** | PyPI `mem0ai 2.2.1` (2026-09-25); npm `mem0ai 3.3.1` | 2026-11-27 | Apache-2.0 | **Reject.** LLM-extraction + vector store + optional hosted service. Adds a second store and a nondeterministic extractor to a system whose whole thesis is one append-only SQLite. |
| **LangChain summary memory** | `langchain 1.5.2` (2026-11-18) | active | MIT | **Reject.** `SummarizerMixin` is `@deprecated(since="0.2.12", removal="2.0.0")`; the documented replacement is `create_agent` + summarization middleware / LangGraph `summarize_messages`. Python-only, and the deprecation is the signal that "rolling summary" was never the hard part. |
| **rebuff** | PyPI `rebuff 0.1.1`, **2024-01-20** | **2024-01-25**; repo is a **public archive** | Apache-2.0 | **Dead.** Its ideas (canary tokens, heuristic + LLM detection, vector of past attacks) are ~200 lines to reimplement and its hosted detection API is an external dependency. |

### 21.2 The real 2026 threat model

Memory-as-persistence is now a named, benchmarked attack class — not a hypothetical:

- **AgentPoison** (2024, ~727 citations) — poisoning memory/KB to trigger attacker-chosen actions.
- **Memory Injection Attacks on LLM Agents via Query-Only Interaction** (2025, ~267 citations) — an attacker with *only* query access plants a persistent instruction.
- **InjecMEM** (2026-08) and **MAFIA** (2026-08) — memory-system-specific injection/audit-bypass variants.
- **MemTX: Transactional Belief Commit for Stateful Agent Memory** (2026-07) — proposes transactional commit semantics for memory; the closest published analogue to ReAssay's append-only + compensation model.
- **"Context Compression for LLM Agents: A Survey of Methods, Failure Modes, and Evaluation"** (2026-05) — the survey to cite for *why* lossy compaction is risky.
- **AgentDojo** (PyPI `0.1.35`, 2025-10; repo active 2026-06) — the evaluation harness, not a runtime dep.

### 21.3 What this means for ReAssay's fully-automated `/compact`

Two findings reframe the open design challenge in `session.md` §4:

1. **The escalation risk is already closed by `authority`.** A memory-borne injection cannot widen a grant: every `fs_*`/`context.send`/`curl` call re-validates against `session_grants` + `exec_tickets` + taint at call time, and no read of a memory file can mint authority. So the honest residual risk is **"wrong but authorized actions"** — the agent does something it was permitted to do but should not have. That is a *behavioral* risk, not a sandbox escape, and the spec should say so instead of implying a containment problem. This is materially different from a hosted agent where memory can select which tools are offered at all.
2. **Therefore the defense is provenance + auditability, not filtering.** Concretely, in the existing schema:

   - The memory file is framed by ReAssay, never by the model: a fixed header stating "recalled state, not instructions", a per-line provenance suffix `(context_id, seq, taint)`, and a **freshly generated per-`/compact` nonce** delimiting the block so a summary cannot forge the end of its own frame.
   - The summary is produced through a **structured schema** (fixed sections / tool-call-shaped output), not free text. Free-form prose is what lets an injected directive survive as a first-class instruction.
   - The compact step stays fully automated, but the *artifact* is committed as a `system_summary` `context_event` (already in the DDL) plus a `trace_span_events` row (`compact.committed`) — so every compaction is replayable via `history.replay` and visible in the Time Tree. Automation is preserved; observability is the safety net.
   - Taint inherits monotonically (`context_streams.tainted_private`), so a compaction that touched private files cannot later egress — already specified, worth restating here because it is the actual containment boundary.
   - Set `gen_ai.conversation.compacted = true` on the first post-compaction send (§6.5) so traces are self-describing.

**Verdict: KEEP BESPOKE** — reject LLMLingua, mem0, LangChain summary memory, rebuff (archived) and Letta (full runtime) as dependencies; adopt only MemTX-style transactional commit discipline and AgentDojo for evaluation; reframe the `/compact` injection challenge as provenance + replayability under an already-enforcing authority gate.

---

## Cross-item implications

| # | Decision | Pin / license | Touches |
|---|---|---|---|
| 6 | WRAP OTel SDK, bespoke `SpanProcessor` + schema | `go.opentelemetry.io/otel/sdk v1.47.0` (Apache-2.0) | `trace.md`, §1.5 DDL, `backend.md` build order #8 |
| 6 | `gen_ai.*` keys as a pinned constant table | semconv `v1.41.0` (**last Go release containing `gen_ai`**); semconv-genai `v0.1.0` (reference only) | `trace.md` §2 attribute list — needs `gen_ai.conversation.compacted` added |
| 10 | WRAP adapters; two bespoke layers confirmed | Pi tag `v1.7.0` (`pi-ai 1.7.0`); OpenCode tag `v2.4.3` (`@opencode/ai 2.4.3`) — both MIT, both tags verified | `session.md` §3, `schema_and_contracts.md` §4 |
| 14 | COPY query client, bespoke cursor | `@tanstack/react-query 5.108.4`; `eventsource-parser 4.1.3` (MIT) | `frontend.md` §5.2–5.3, §6.2 |
| 17 | KEEP BESPOKE supervision | `golang.org/x/sys v0.50.0` (BSD-3); `go-landlock v0.11.2` (MIT) | `concurrency.md` §1, `authority.md` Windows honesty row |
| 21 | KEEP BESPOKE compaction; reframe the threat | — | `session.md` §4 open challenge |

Two doc deltas this research implies are worth a follow-up (not made here, since this file is research only):

- `trace.md` §2 should distinguish **ReAssay span name** (canonical, `fs_sed`) from **OTel export name** (`{gen_ai.operation.name} {gen_ai.request.model}`).
- `session.md` §3 should state that the `opaque_origin_tag` gate's *policy* is upstream-equivalent while its *storage split* is ReAssay-specific, so item 10's "only additions" claim stays falsifiable.
