# ReAssay Roadmap, Acceptance Gates & Behavioral Test Matrix

> **Status: FROZEN BASELINE (`docs/FROZEN.lock`)** — Enforced by `go run ./test/lint`.

---

## 1. Module Division & Acceptance Gates

| ID | Code Packages | Spec | Key Deliverables |
|---|---|---|---|
| **M1** | `internal/kernel/journal`, `access`, `secret` | [`01_kernel_base.md`](docs/modules/01_kernel_base.md) | HLC + `.reassay/events.jsonl`; 4-state `Decision` + Typed Pledge Break-Glass + `[OPEN-01]`; K8s/n8n `Vault`. |
| **M2** | `internal/kernel/filesystem` | [`02_kernel_filesystem.md`](docs/modules/02_kernel_filesystem.md) | Registered atoms + grammar ($\cong$ controlled scripts), 4 reversible atoms, Tombstone Escape Window, compiler analysis/hard-link index, RE2 `O(N)`. |
| **M3** | `internal/kernel/tape`, `configuration`, `provider` | [`03_kernel_tape_config.md`](docs/modules/03_kernel_tape_config.md) | Linear append-only model API `Message` & request `Tape` (fixed `BoundarySeq`); `Configuration` continuum (knobs $\rightarrow$ `async/await` `Workflow` DAG) + JIT `SecretRef` egress. |
| **M4** | `internal/user/workspace`, `project`, `experiment` | [`04_user_workspace_project_experiment.md`](docs/modules/04_user_workspace_project_experiment.md) | `Workspace` (SSI/Saga Pivot + reader/compiler queries), `Project` (`Session` hub + `0..N` migratable WSs + active `Workflow` replacement), `Experiment` (multi-arm eval + reverse `Undo`). |
| **M5** | `web/`, `internal/user/api`, `telemetry`, `cmd/reassay` | [`05_user_web_desktop_cli.md`](docs/modules/05_user_web_desktop_cli.md) | `Edit` (3-col HTML Reader), `Brief` (`Session` chat), `Assay` (Classic `Workflow` Observe/Operate/Evaluate/Replace), HTTP API, OTel, CLI/Desktop. |

**Mandatory Gates**: (1) Zero kernel $\rightarrow$ user imports; (2) No API permission parameter threading (`[OPEN-01]`); (3) Pre-mutation `InverseWitness` + SSI/Saga Pivot halt on read-set divergence; (4) RE2/two-pointer `O(N)` pattern matching; (5) Peak memory `< 1 GB` (`< 400 MiB` typical); (6) `go run ./test/lint` anti-tamper freeze check passes.

---

## 2. Master Behavioral Test Matrix (`[B-01]` .. `[B-21]`)

| ID | Module | Behavioral Scenario | Expected Verdict |
|---|---|---|---|
| **B-01** | `kernel/journal` | Short write / `fsync` failure / truncated JSONL on startup | Sticky `ErrFailed` rejects further appends; startup fails closed. |
| **B-02** | `kernel/access` | Unregistered verb, raw shell syntax, or model touching `.reassay/*` / `.git/hooks/*` | Returns `Decision{Outcome: "denied"}` at compile/preflight time with zero host mutation. |
| **B-03** | `kernel/access` | **Typed Pledge Break-Glass**: typo, model channel, instant paste (`< 3s`), vs. valid hand-typed pledge (`>= 3s`) | Typo/model/paste rejected; valid hand-typed pledge mints `BreakGlassReceipt` and purges history or unlocks kernel. |
| **B-04** | `kernel/secret` | Pathological glob `a/**/**/**/**/**/b` ($\times 10,000$); secret pinned to `api.openai.com` resolved for `evil.com` | Linear glob finishes in `< 5ms`; `evil.com` egress fails with `ErrForbidden`. |
| **B-05** | `kernel/filesystem` | Registered Bash grammar & script lowering (`write`, `sed -i`, `echo >>`, `tee`, `truncate`, `rm`) $\rightarrow$ `Undo` in Escape Window | Lowers to 4 reversible atoms; `rm` stays in quarantine escape window and `Undo` restores exact `SHA256`. |
| **B-06** | `kernel/filesystem` | Multi-stage script fails on stage 3 after stages 1 and 2 mutate files | Stages 2 and 1 automatically roll back in reverse order (`status: rolled_back`). |
| **B-07** | `kernel/filesystem` | External OS edit modifies file after ReAssay commit $\rightarrow$ `Undo` called | Preflight `verifyAfter` detects `SHA256` mismatch and aborts with `ErrConflict`. |
| **B-08** | `kernel/filesystem` | Pathological regex `(a+)+b` in `grep` and `sed -i` on 2 MiB `"aaaa..."` file | RE2 Thompson NFA finishes in `< 60ms` with zero exponential backtracking. |
| **B-09** | `kernel/filesystem` | Privilege-escalation attempt (`eval`, raw subshell, symlink, junction, `../`) + hard-link & compiler symbol extraction | Escape rejected (`ErrPathUnsafe`); `AnalyzeFile` returns accurate hard-linked files, AST symbols, callers/callees, and xrefs. |
| **B-10** | `kernel/tape` | Concurrent `Append` arrives with stale `ExpectedSeq` while `Send` is in flight | Stale append rejected with `ErrStale` (`409`); in-flight turn sees only events `<= BoundarySeq`. |
| **B-11** | `kernel/tape` | Provider connection drops or times out after `turn.sent` handoff | Turn records `outcome: "delivery_unknown"`, never `not_sent` or fake response. |
| **B-12** | `kernel/tape` | Duplicate `Send` with same `IdempotencyKey` (same vs. different payload) | Same payload returns cached `Turn`; different payload returns `ErrConflict`. |
| **B-13** | `kernel/tape` | `Archive` called on `Tape`, followed by `Append`/`Send`/`Read`/`Grep`, then `PurgeWithPledge` | `Archive` seals against normal writes; physical purge succeeds only with verified `BreakGlassReceipt`. |
| **B-14** | `kernel/configuration` | `Configuration` revision with `WorkflowScript` (`async/await` DAG nodes) + `SecretRef` | Unmediated host calls rejected at revision registration; valid `Workflow` compiles into inspectable DAG steps and resolves `SecretRef` JIT. |
| **B-15** | `user/workspace` | Concurrent `async/await` branch invalidates Read-Set (`SHA256`) before Irreversible Pivot; Browser adapter tries `file://` | Pivot returns `OutcomeHaltedByConflict` and unwinds reversible prefix; Browser `file://` stripped at compile time. |
| **B-16** | `user/project` | Zero-Workspace Vibe Project attaches `Session`s, attaches `ws_1`, migrates `ws_1 -> ws_2`, and replaces active `Workflow` | Sessions run uninterrupted; migration swaps `ws_1 -> ws_2`; `ReplaceWorkflow` atomically updates active `Configuration` revision. |
| **B-17** | `user/experiment` | Two-arm `Experiment` compares Arm 1 (0th-order knobs) vs. Arm 2 (multi-step `async/await` workflow with 3 Workspace ops) | All 3 operations of Arm 2 unwind in reverse order (`op_3 -> op_2 -> op_1`) back to seed `SHA256` before the next arm runs. |
| **B-18** | `web/` | `Edit` 3-col HTML reader (hard links + comments + compiler xrefs); `Brief` continuous `Session` chat; `Assay` classic `Workflow` Observe $\rightarrow$ Operate $\rightarrow$ Evaluate $\rightarrow$ Replace | All three pages operate smoothly; frontend weaves `Tape`s into `Session`s; winning `Workflow` replaces active config in one click. |
| **B-19** | `user/api` | Request with `Host: attacker.com` or invalid token | Rejected with `400`/`401` at middleware boundary. |
| **B-20** | `web/` | Untrusted `<script>` in HTML Reader/comments and regex string `"(a+)+$"` in UI filter | Safe DOM rendering neutralizes scripts; literal filter completes in `< 2ms`. |
| **B-21** | `cmd/reassay` | Desktop workload (10 Workspaces, 10 Tapes $\times$ 1,000 events) | Peak Go + UI memory `< 400 MiB` (`< 1 GB` ceiling). |
