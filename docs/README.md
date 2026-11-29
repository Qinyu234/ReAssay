# ReAssay: First-Principles Core Architecture

> **Status: FROZEN BASELINE (`docs/FROZEN.lock`)** — Enforced by `go run ./test/lint`.

ReAssay operates below the coding harness, hosted directly on the **native Operating System (Host OS)**. It separates **Kernel Space** (three engineering primitives) from **User Space** (three organizational objects and the three-page client).

---

## 1. Three Dual Axes (6 Objects = 3 Kernel/User Pairs = 3 Pages)

| Axis & Page | Kernel End (`internal/kernel/*`) | User End (`internal/user/*`) | Dominant Centerpiece (`web/`) |
|---|---|---|---|
| **1. `Edit`** | **`File(system)`** (`filesystem`)<br>Registered atoms + registered composition grammar ($\cong$ controlled Py/TS script) $\rightarrow$ 4 reversible atoms (`splice`, `unlink_quarantine`, `mkdir`/`rmdir`, `rename`). | **`Workspace`** (`workspace`)<br>`File(system)` as mandatory baseline; also wraps privilege-stripped Browser/Blender adapters. | **Three-Column HTML Reader**:<br>• **Left**: Folder tree + **Hard-Linked Files**;<br>• **Center**: **HTML-Rendered Reader** + per-file traceback;<br>• **Right**: **Comments** + **Compiler Function Analysis & References**. |
| **2. `Brief`** | **`Tape`** (`tape`)<br>Linear append-only model API `Message` & request tape (`create`, `append`, `send`, `archive`, `read`, `grep`) with fixed `BoundarySeq` (100% prefix-cache aligned, zero lineage fields). | **`Project`** (`project`)<br>Vibe-era container organizing user `Session`s and `0..N` optional, migratable `Workspace` references. | **`Session`- & Chat-Centric (Copied from Claude Code Agent Dialog)**:<br>Single-stream agent transcript with inline collapsible tool calls, inline diffs, `/compact`, `/rewind` (conversation vs. code), and status footer. Zero frequent mode switching; frontend weaves `Tape`s into `Session`s. |
| **3. `Assay`** | **`Configuration`** (`configuration`)<br>Immutable revisions spanning **0th-order knobs $\rightarrow$ 1st-order context projections $\rightarrow$ higher-order `async/await` workflow coroutines** + `SecretRef`. | **`Experiment`** (`experiment`)<br>Multi-arm evaluator over pure-`Session` or `Workspace` tasks (with reverse-order `Undo` between arms). | **Classic `Workflow` Workbench**:<br>Copies classic workflow UIs (n8n/GitHub Actions DAG, Temporal/LangSmith waterfall, Langfuse matrix) to **Observe, Operate, Evaluate, and Replace**. |

---

## 2. Five Global Invariants & Open Research Issue `[OPEN-01]`

1. **Kernel / User Isolation**: `internal/kernel/*` never imports `internal/user/*`, `web`, or `cmd`. User space never touches host resources except through mediated kernel calls.
2. **Permissions & `[OPEN-01]`**:
   - **Settled Boundaries**: `Read` (records Read-Set `SHA256`), `Write` (requires pre-mutation `InverseWitness`), `History & Kernel Guard` (closed to models; human break-glass via Typed Pledge), and `Compile & Exec` (strip privilege-escalation channels upfront $\rightarrow$ collaborate in registered grammar/script subset $\rightarrow$ lower to pre-registered atoms returning `Applied | Denied | PendingPledge | HaltedByConflict`).
   - **`[OPEN-01]` (Permission Binding without API Parameter Threading)**: Threading permission structs across API calls (`func(..., caller Access)`) is brittle and forbidden. Exact registration/compile-time authority binding is held open awaiting external search feedback.
3. **Break-Glass & Escape Window**:
   - Routine `rm` enters `.reassay/fs-quarantine/` (`64` ticks / `24h` escape window) and is 100% reversible via `Undo`.
   - Irreversible history purge or kernel unlock requires the **Bank-Exam Typed Pledge Ceremony** (human-only, paste disabled, exact byte match of dynamic `PledgePrompt`, `>= 3s` typing duration).
4. **K8s/n8n Secrets & SSI + Saga Pivot Concurrency**:
   - Secrets live in write-only `.reassay/secrets.enc` (AES-256-GCM + OS Keyring/DPAPI), referenced by `SecretRef{Name, Key}` + `AllowedHosts`, and resolve JIT in memory at provider egress.
   - Priority: **Security > Causal Order > Throughput**. Concurrent `async/await` branches track Read-Set Witnesses (`BoundarySeq` + `PathState.SHA256`); at any Irreversible Pivot (`irreversible_wait_limit = 5s`), read-set divergence halts the Pivot (`HaltedByConflict`) and unwinds reversible prefixes in reverse commit order.
5. **Anti-Exponential Complexity (`O(N)`) & `< 1 GB` Desktop Budget**:
   - All regexes use Go's linear-time RE2 Thompson NFA (`O(|pattern| × |input|)`, zero backtracking); globs use linear two-pointer segment matching; frontend JS never calls `new RegExp(untrustedInput)` or `innerHTML` on untrusted strings.
   - Desktop uses Tier 1 single Go binary + OS Browser `--app` mode (or Tier 2 Wails v3 native WebView), keeping total RSS `< 400 MiB` (`< 1 GB` cap).

---

## 3. 1:1 Code Package $\leftrightarrow$ Module Spec Index

1. [`docs/modules/01_kernel_base.md`](modules/01_kernel_base.md) $\leftrightarrow$ `internal/kernel/journal`, `access`, `secret`
2. [`docs/modules/02_kernel_filesystem.md`](modules/02_kernel_filesystem.md) $\leftrightarrow$ `internal/kernel/filesystem`
3. [`docs/modules/03_kernel_tape_config.md`](modules/03_kernel_tape_config.md) $\leftrightarrow$ `internal/kernel/tape`, `configuration`, `provider`
4. [`docs/modules/04_user_workspace_project_experiment.md`](modules/04_user_workspace_project_experiment.md) $\leftrightarrow$ `internal/user/workspace`, `project`, `experiment`
5. [`docs/modules/05_user_web_desktop_cli.md`](modules/05_user_web_desktop_cli.md) $\leftrightarrow$ `web/`, `internal/user/api`, `telemetry`, `cmd/reassay`
