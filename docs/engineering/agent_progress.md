# Agent progress & handoff ledger

> **Purpose**: Survive compaction / subagent handoffs. Each agent’s unfinished work, progress, and notes stay here until closed.
> **Process pin (owner 2026-12-02)**: implementation order separates **TEST → CODE → MUT** so tests and production code are not co-authored in one pass. Mutation volume is intentionally high on the MUT pass (`mutate.ps1` longer wall-clock + more packages than the nightly floor).

---

## Active queue (ordered)

| # | Slice | Phase | Status | Notes |
|---|---|---|---|---|
| Q0 | This ledger + reorder | — | **done** | Habit-compat pin already in `ui_design.md` |
| Q1 | UI EXTENSION RPCs (`branch.head`, `snapshot.get`, `tree.list`, `trace.query`, `fs.grep`) | **TEST** | **done** | `extension_contract_test.go` RED (manifest missing five methods) |
| Q1 | same | CODE | **done** | §1.7 + golden + ExtensionAPI + store loaders + `extension_backend.go`; packages green |
| Q1 | same | MUT | **done** | elevated: securepath 84/6 (6 BOUNDARY discharged in `MUTATION.md`); hlc 80/0; store 279/0 (cov 63%); reassayd 178/0 (cov 49%) |
| Q2 | SSE `Hub.Publish` on store mutations | TEST | **done** | `notify_publish_test.go` RED (append/decide/fork → empty hub) |
| Q2 | same | CODE | **done** | Append/Decide/Fork/Rollback → Hub; main SetHub |
| Q2 | same | MUT | **done** | reassayd 192/0 (cov 52%); store 279/0 (cov 63%) |
| Q3 | `context.send` provider adapter | TEST | pending | Blocked on DeepSeek/keychain path design |
| Q4 | Authorizer PDP | — | **blocked** | [`docs/authority.md`](../authority.md); current `docs/authority.md` has no §0.4 and no recorded "owner questions" section (missing, not invented); nearest real sections: §3 Hard Invariants + §4 Delegated Engineering |
| Q5 | JSON Schema–generated meta forms | — | deferred | polish; Settings minimal forms OK |
---

## Agent handoffs (preserve)

### A — Gap inventory (`composer-2.5` explore, 2026-12-02)

- **Done**: MUST_IMPLEMENT / DEFER lists; order of ≤10 steps.
- **Unfinished at handoff**: most `storeBackend` RPCs still NullBackend; SPA mock-only; no `/settings`; no SessionBand.
- **Carry-forward still open after later agents**: EXTENSION RPCs (Q1); SSE Publish (Q2); Authorizer (Q4); create RPCs for Suite B fixtures.

### B — Frontend settings + live gateway (`970d8233…`)

- **Done**: `/settings`, ActivityBar gear, WF/Exp NavLink placeholders, `VITE_REASSAY_RPC` → `HttpGateway`, SessionBand **stub**.
- **Deferred (explicit)**: full SessionBand; SSE reconnect + `last_seen`; JSON Schema meta forms.
- **Progress after parent pickup (2026-12-02)**: SessionBand + ApprovalMark on Time Tree; SSE reconnect/`last_seen`/Bearer auth; live RPC Bearer. **Still deferred**: Q5.

### C — Backend NullBackend wiring (parent + parallel)

- **Done**: store loaders + `storeBackend` for history.diff/reconstruct/fork/rollback_to, fs_cat/sed_r, session.*, context read/grep/append (send→`ErrInternal`), approval.*, meta.*.
- **Unfinished**: EXTENSION methods not in manifest/dispatch; Hub Publish unused; no `--data-dir` still NullBackend (by design); Authorizer TODOs in fork/fs paths.

### D — Authority survey (parent)

- **Done**: authority survey + OS-IPC. (Note: current `docs/authority.md` has no §0 survey and no §0.4 "owner questions" section; those sections are missing, not invented; see `docs/authority.md` §1/§3/§4.)
- **Blocked**: owner answers to §0.4 owner questions before Authorizer pin; §0.4 owner questions **missing** in current `docs/authority.md` (not invented).

### E — Game-craft UI (plan `d1544d9f`)

- **Done**: docs + tokens + CSS sweep + browser acceptance + habit-compat pin.
- **Unfinished**: none for that plan; optional further contrast if owner still sees “gray”.

### F — Zhihu extract subagent

- **Failed** (quota); parent WebFetch completed extract into game-craft plan. **Closed**.

---

## Discipline for each slice

1. **TEST pass**: failing/contract tests + fixtures only. Do not land handlers in the same pass.
2. **CODE pass**: make the red suite green. No “while we’re here” mutant-kill tests unless forced by a compile seam.
3. **MUT pass**: `pwsh -File backend/scripts/mutate.ps1 -Package <touched> -WallClock 45m` (and add non-security packages for this elevated run). Kill or discharge survivors in `MUTATION.md`.

---

## Changelog

- 2026-12-02: Ledger created; Q1 TEST opened; prior subagent debts folded in.
- 2026-12-02: Q1 TEST→CODE→MUT completed (UI EXTENSION RPCs §1.7); next = Q2 SSE Publish TEST.
- 2026-12-02: Q2 TEST→CODE→MUT completed (SSE Publish on append/decide/fork/rollback); next = Q3 `context.send` provider (blocked) or Q5 polish.
