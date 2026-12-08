# Compatibility data pipeline — plan and candidate inventory

**Status:** plan only. No code, schema, API, or grammar is selected by this document.

**Goal:** turn survey evidence into a traceable chain:

```text
survey habit → candidate capability → human/model route → six-object lowering
```

Every `Supported` row in a core object document should be explainable through that chain. A capability with no honest route is recorded as a gap; it is not silently emulated.

## Pipeline

### Stage 0 — Evidence

- Start from [`../research/`](../research/) and [`../../reference/upstream/`](../../reference/upstream/).
- Whole-harness / SDK evidence is tracked in [`../research/harness_research_inventory.md`](../research/harness_research_inventory.md).
- Record the source path, capture date, confidence, and the observable contract.
- Keep conflicts visible. A vendor name is not evidence that a behavior is portable.
- The older inventories under [`../../reference/`](../../reference/) still use an obsolete owner vocabulary. Treat them as evidence, not as the target architecture.

### Stage 1 — Candidate extraction

Normalize evidence into candidate capabilities, not vendor tool names. Each candidate gets:

- one observable intent;
- variants worth preserving;
- the conflict or ambiguity that prevents a naive merge;
- a source anchor.

### Stage 2 — Route allocation

Assign each candidate exactly one primary route:

| Route | Meaning |
|---|---|
| **H** | Human-only surface: a concrete place, view, or action in [`human_interface.md`](../../human_interface.md). |
| **M** | Model-facing accept set: a call that must lower through [`model_actuation.md`](../../model_actuation.md). |
| **H+M** | Both surfaces exist, but never with an unowned alias. |
| **A** | Approval boundary only: neither human nor model gets a direct mutation; a concrete operation is reviewed. |
| **Auto** | Recorded runtime behavior with no direct human/model command. |
| **Gap** | Evidence exists, but no honest route is defined yet. |
| **Refuse** | Deliberately not compatible; record the reason. |

A candidate may have secondary references, but only one primary route. No candidate is allowed to remain ownerless.

### Stage 3 — Lowering

- An `M` route must lower to a thin atom in one of the six objects, or be refused.
- An `H` route must point to a real place/view/action and must not become a de-facto model alias.
- An `A` route must preserve concrete arguments: irreversible operations get explicit matching authorization in `open` / `authorized` / `once` / `session` / `all`, reversible ones a scoped `allow` / `ask` / `deny` grant.
- Surface aliases and tool-local failures stay in the adapter that owns them.

### Stage 4 — Object normalization

Only after Stages 0–3:

1. write the object `Supported` row from the candidate;
2. write the minimum unit and usage form;
3. add the local failure behavior to the owning tool/adapter document;
4. check that the candidate does not create a second source of truth.

### Stage 5 — Verification

- Link check for every evidence and object reference.
- Method/atom counts match the frozen inventory.
- Golden checks for any generated schema/contract.
- A rejected capability has a recorded reason, not a deleted row.

**This pass stops after candidate search.** It does not implement Stages 3–5.

## Candidate inventory

Route codes: `H` human, `M` model, `A` approval only, `Auto` recorded/runtime, `Gap` unresolved.

### Filesystem candidates

| ID | Candidate | Evidence | Human route | Model route | Lowering | Status |
|---|---|---|---|---|---|---|
| FS-01 | Locate paths and metadata | filesystem survey §cross-product | H: Read/IDE tree | M: `Glob`, `ls`, `stat` | `filesystem`: `stat` / `ls` / `glob` (read) | routed |
| FS-02 | Bounded file read | same | H: file viewer | M: `Read` | `filesystem`: `cat` / `sed_r` (read) | routed |
| FS-03 | Content search | same | H: search view | M: `Grep` | `filesystem`: `grep` (read) | routed |
| FS-04 | Whole-file write | same | A: diff/review card | M: `Write` | `filesystem`: `tee` (write) | routed |
| FS-05 | Exact literal edit | same | A: diff/review card | M: `Edit` / `StringReplace` | `filesystem`: bounded `sed` adapter lowering | routed |
| FS-06 | Structured patch | OpenAI `apply_patch`; DSH optional | A: diff/review card | M: `apply_patch` adapter | `model_actuation` adapter → `filesystem` write atoms | candidate |
| FS-07 | Tree mutation (`mkdir`/`mv`/`rm`) | filesystem survey §shell | A: approval card | M: thin mutations | `filesystem`: `mkdir` / `rmdir` / `mv` / `rm` | routed |
| FS-08 | Exec bit change | filesystem survey §candidate ISA | A: approval card | M: `chmod` | `filesystem`: `chmod --exec` | candidate |
| FS-09 | Media / notebook read | Claude `ReadMediaFile`, Qwen `notebook_edit` | H: source/view if supported | Gap | no core text ISA yet | gap |
| FS-10 | Irreversible egress through a command | filesystem survey §hard conflicts | A: modal + typed confirmation | M: `Command` classified irreversible | [`authority.md`](../../authority.md) | routed |
| FS-11 | Normalize path separators and line endings at the host boundary | five-language survey; repo `.gitattributes` already forces LF for tracked text | Auto | Auto | `filesystem` path unit; gitattributes covers tracked text at Git boundaries only, so the runtime still declares its byte policy | candidate |
| FS-12 | Declare one byte and host profile: EOL, BOM, case folding, Unicode normalization, reserved names, path limits, exec bit, symlink policy | five-language survey | H: profile view | Auto: applied at the host boundary | `filesystem` platform profile; keep raw bytes in the CAS and expose the policy | candidate |

### Workspace candidates

| ID | Candidate | Evidence | Human route | Model route | Lowering | Status |
|---|---|---|---|---|---|---|
| WS-01 | Open / bind roots | VS Code folders; Pi `cwd` | H: open-roots control | — | `workspace`: `bind_mount` / `list_roots` | routed |
| WS-02 | Resolve and confine a path | Gemini `rootDirectory`; Copilot path policy | H: tree navigation | M: path-relative calls | `workspace`: `resolve` | routed |
| WS-03 | Discover instruction files | `AGENTS.md`, `CLAUDE.md`, `GEMINI.md` | H: provenance view | Auto: read into preset/context | `workspace`: `discover_instructions` → `context` | candidate |
| WS-04 | Apply ignore/search scope | `.gitignore`, `.geminiignore`, ripgrep defaults | H: scope toggle | — | `workspace`: `apply_ignore`; scope ≠ permission | routed |
| WS-05 | Toolchain / probe run | VS Code tasks; harness Bash; Boxfile | H: run/inspect | M: `Command` / probe | `workspace`: `boxfile.run_probe` under exec rule | candidate |
| WS-06 | Quarantine inbound fetch | Gemini/Claude shell fetch; Copilot sandbox | A: inbound approval | M: bounded fetch candidate | `workspace`: `quarantine_fetch` | candidate |
| WS-07 | Multi-root workspace file | VS Code `.code-workspace` | H: root set | — | `workspace`: mount set import/export | candidate |
| WS-08 | Per-root toolchain slot | monorepo practice | H: root view | Auto: selected by step | `workspace` toolchain slot, one per root | candidate |
| WS-09 | Agent definitions as discovered files | `.cursor/agents`, `.gemini/agents`, `.codex/agents`, `AGENTS.md` | H: provenance view | Auto: read into preset | `workspace.discover_instructions`; discovery is not a context instruction | candidate |
| WS-10 | Semantic code search index | Cursor `codebase_search` | H: search view | M: search call | `workspace` or `experiment` candidate; not a kernel atom | candidate |
| WS-11 | Package graph and declared mutable state roots | pnpm/Yarn PnP; `go.work`; Gradle composite; Cargo workspace | H: root/graph view | Auto: discovered | `workspace` package graph; roots, build root, and toolchain slot per root | candidate |
| WS-12 | Process-tree run envelope | builds, tests, installs | H: run view | M: existing `boxfile.run_probe` | Extend `run_probe`: group kill, exit and signal capture, egress class, output spill; not a new object | candidate |

### Context candidates

| ID | Candidate | Evidence | Human route | Model route | Lowering | Status |
|---|---|---|---|---|---|---|
| CTX-01 | Append user/assistant turns | Pi messages/session format | H: composer | Auto: provider output | `context`: `context.append` | routed |
| CTX-02 | Store tool call/result events | Pi tool calls; OpenAI function calling | H: tool cards | M: call event (not a context op) | `context.append` + `model_actuation` | routed |
| CTX-03 | Send / stream a model turn | Pi prompt/stream | H: send/cancel | Auto: runtime `send` | `context.send` | routed |
| CTX-04 | Compact context | Pi `/compact`, auto-compaction | H: `/compact` action only at `Ready` | — | `context` `compact` instruction; result + source refs → memory; `session.create` with preset auto-appends previous compact result; no separate pipeline | routed |
| CTX-05 | Bind preset/model/tools | Pi SDK; provider profiles | H: model/preset selector | — | `session.bind_preset` (session state, not a context instruction) | routed |
| CTX-06 | Steer / interrupt | Pi `steer` / `followUp` / abort | H: steer action | — | `context.append`; wait-state transition | candidate |
| CTX-07 | Spawn child session | Pi subagents; delegation products | H: inspect only | M: `runtime.spawn_child` candidate | `runtime.spawn_child`; scope attenuates | candidate |
| CTX-08 | Replay opaque provider blocks | Pi signatures | — | Auto: provider-tagged replay | `context` event payload | candidate |
| CTX-09 | Unbounded inter-agent chat mesh | product multi-agent surfaces | — | — | none | refuse: no hidden IPC or broadcast mesh |
| CTX-10 | Inter-agent discovery and handoff | multi-agent products | H: roster view | M: candidate | lookup by `brief` + `keywords`, a roster, and `sub` lineage; delivery as a recorded `context.append`; scope bounded by `authority` | candidate (heuristic) |
| CTX-11 | Per-turn working summary | compaction practice | H: inspect | Auto: model output | `context.append` of a short state summary; feeds `compact` | candidate (heuristic) |
| CTX-12 | Reference long process output as an artifact | capped git/build output | H: log viewer | Auto: spilled | `context.append --ref` over a CAS blob; window keeps a summary and a pointer | candidate |

### History candidates

| ID | Candidate | Evidence | Human route | Model route | Lowering | Status |
|---|---|---|---|---|---|---|
| H-01 | Append committed effect | Temporal event history; git revisions | H: timeline | Auto: mutation commit | `history`: `history.commit_batch` | routed |
| H-02 | Read time / query | OTel time-window query | H: bottom scrubber | M: `history.query` read if exposed | `history.read_time` / `history.query` | candidate |
| H-03 | Reconstruct a past state | Git revisions; Temporal replay | H: scrub to point | M: `history.reconstruct` read candidate | `history.reconstruct` | candidate |
| H-04 | Diff two points | git diff / IDE compare | H: diff view | M: `history.diff` read candidate | `history.diff` | candidate |
| H-05 | Fork a branch | git branch/worktree; Pi `/fork` | H: fork control | M: candidate | `history.fork` | candidate |
| H-06 | Roll back to a point | git restore; IDE restore | A: explicit restore action | — | `history.rewind`; snapshot default | routed |
| H-07 | Replay / re-execute | Temporal replay | H: inspect | — | `history.replay`; state scrub vs isolated reexec | candidate |
| H-08 | Mark irreversible effect | Temporal activities analogy | A: honesty marker in UI | Auto: classified effect | `history.record_irreversible` | routed |
| H-09 | Attribute an effect to model, human, tool, or drift | IDE review; git blame | H: diff attribution | Auto: row attribute | `history` actor/source attribute | gap |
| H-10 | Observe external human edits on a live mount | Cursor/Claude/OpenCode warnings | H/Auto: drift card | Auto: observed | `workspace` mount policy + `history` drift row | gap |
| H-11 | Say that a rewind did not restore caches or installed environments | builds and package managers | H: restore preview | — | `history` restore report + `human_interface` copy | gap |
| H-12 | Classify snapshot scope: authored source, generated, vendored, cache, ambient | polyglot builds | H: scope view | Auto: classified | `history` inclusion policy and manifest; generated paths name their generator | candidate |

### Workflow candidates

| ID | Candidate | Evidence | Human route | Model route | Lowering | Status |
|---|---|---|---|---|---|---|
| WF-01 | Ordered sequence | Temporal activities; plan/todo | H: run view | M: `series` | `workflow`: `series` | candidate |
| WF-02 | Bounded retry loop | fix-until-green; Temporal loop shape | H: inspect/stop | M: `loop` | `workflow`: `loop` | candidate |
| WF-03 | Parallel try / race | subagent fan-out; Temporal parallel shape | H: lane view | M: `fanout` | `workflow`: `fanout` | candidate |
| WF-04 | Human gate | plan-exit confirm; Magentic action guard | H: approval gate | — | `workflow`: `gate` | routed |
| WF-05 | Resume after crash | Temporal event replay; kill-9 recovery | H: resume control | — | `workflow.resume` from recorded events | candidate |
| WF-06 | Budgets | max iterations/fan-out/wall/tokens | H: inspect budgets | — | `workflow.budgets` | candidate |
| WF-07 | Free-form DAG canvas | n8n-style orchestration | — | — | none | refuse: no visual DAG constitution |
| WF-08 | Typed step outcome taxonomy | build/test/infra/timeout/port-conflict/cached-pass | H: outcome view | Auto: classified | Map typed outcomes into `workflow.loop`; oracle is not exit-code only | candidate |

### Experiment candidates

| ID | Candidate | Evidence | Human route | Model route | Lowering | Status |
|---|---|---|---|---|---|---|
| EXP-01 | Pin a task | benchmark and golden practice | H: configure case | — | `experiment.define` | candidate |
| EXP-02 | Vary one cluster | A/B and ablation practice | H: configure cluster | — | `experiment.define` | candidate |
| EXP-03 | Repeat `k` trials | pass@k | H: run view | — | `experiment.run_cell` | candidate |
| EXP-04 | Read-only oracle | tests; golden diff; billed judge | H: configure/inspect | Auto: grader call | `experiment.oracle` | candidate |
| EXP-05 | Compare results | small-matrix compare | H: compare lanes | — | `experiment.compare` from recorded OTel rows | candidate |
| EXP-06 | Promote winner | gated save-winner | A: explicit authorization | — | `experiment.promote`; optional, not a guarantee | routed (optional) |
| EXP-07 | Accumulate reproducible data | benchmark practice | H: inspect | Auto: recorded cells | `experiment` spec/cell/oracle rows keep spec, assignment, traces, scores | routed |
| EXP-08 | Record lock hashes and toolchain versions | lockfile practice | Auto: cell attribute | Auto | `experiment` spec attributes + `trace` | candidate |
| EXP-09 | Silent memory write as promotion | vendor memory features | — | — | none | refuse: no silent promotion |
| EXP-10 | Trajectory replay as proof | recorded runs | — | — | none | refuse: replay the task, not the trajectory |
| EXP-11 | Environment fingerprint pinned at cell start | reproducible builds | Auto: cell attribute | Auto | `experiment` cell records toolchain versions, lock hashes, interpreter/JDK/image digest, env vars, bootstrap command; immutable per cell | candidate |

## Cross-cutting candidates

| ID | Candidate | Evidence | Route | Lowering / owner | Status |
|---|---|---|---|---|---|
| AUTH-01 | Host human as `root` | OS root; single-user tooling | A | `authority`: root principal and attenuation tree | routed |
| AUTH-02 | Monotonic non-increasing read scope | secret isolation; child agents | A | `authority`: child = parent ∩ request | routed |
| AUTH-03 | Scoped reversible-work grants | OpenCode, Copilot, Claude Code, Cline | A/H | `authority`: scoped revocable `allow` / `ask` / `deny`; irreversible uses `open` / `authorized` / `once` / `session` / `all` | candidate |
| AUTH-04 | Concrete single-use authorization for irreversible work | VS Code approvals; ReAssay rule | A | `authority`: rewritten argv + typed confirmation | routed |
| AUTH-05 | No model classifier as irreversible authorizer | Claude/Copilot/Cursor auto-review | A | `authority` | refused |
| AUTH-06 | Plan gate is not batch authorization | Claude plan mode; Magentic | A | `workflow.gate` + `authority` | routed |
| AUTH-07 | Child read scope is provably parent ∩ request | vendor configs only approximate it | A | `authority`: assertion test across spawn, fork, compact | gap |
| AUTH-08 | Exec envelope covers the whole process tree and its egress | lifecycle scripts, build.rs, annotation processors | A | `authority`: trust and egress class for a toolchain slot | candidate |
| AUTH-09 | Map remote and container principals back to host `root` | uid/gid mapping; remote hosts | A | `authority` + `workspace` mount records | candidate |
| CONC-01 | Execution order equals `history` commit order | append-only logs | Auto | `concurrency`: commit order | routed |
| CONC-02 | Expiring TTL claims | lease patterns; crash tolerance | Auto | `concurrency`: `ttl_ms` claim | routed |
| CONC-03 | Idempotency key + dedup + `max_wait` before irreversible execution | Temporal idempotency; payment APIs | Auto/A | `concurrency` + `authority` | routed |
| CONC-04 | External human edits invalidate stale claims, never overwrite | Cursor/Claude/OpenCode warnings | Auto | `workspace` + `history` + `concurrency` | gap |
| CONC-05 | Human presence lease | Windsurf race warning | A | `concurrency` extension | candidate |
| CONC-06 | Port and process leases released on stop or exit | test servers; containers | Auto | `concurrency` TTL claim | candidate |
| CONC-07 | Host-resource lease with fencing: port, cache dir, DB file, container name, build dir | Cargo target lock; Gradle daemon; SQLite WAL | Auto | `concurrency` lease; TTL expiry is not liveness | candidate |
| TRC-01 | One OTel schema for `trace`, `history`, and `experiment` | OTel traces/spans; GenAI semconv | Auto | `trace` | routed |
| TRC-02 | Span links for forks, retries, and child sessions | OTel links | Auto | `trace` | candidate |
| TRC-03 | Evaluation events and metrics on experiment cells | OTel evaluation conventions | Auto | `trace` + `experiment` | candidate |
| TRC-04 | Actor/source attributes | git blame; IDE review | Auto | `trace` + `history` | gap |
| TRC-05 | Process and resource span attributes | builds, servers, containers | Auto | `trace`: exit code, signal, truncation, port and build-dir keys, image digest, parent/child process links | candidate |

## Human interface candidates

Condensed from the human workbench survey; full evidence stays in the survey report.

| ID | Candidate | Route | Lowering / owner | Status |
|---|---|---|---|---|
| HI-01 | Observe external human edits on a live mount | H/Auto | `workspace` mount policy + `history` drift row | gap |
| HI-02 | Restore scope selector: files, conversation, or both | H/A | `history.rewind --scope` + `context` rebind | candidate |
| HI-03 | Turn-to-snapshot correlation (`turn_ref`) | Auto | `context` turn + `history` tx + `trace` projection | gap |
| HI-04 | Preserve untracked human files on rewind | A | `history.rewind --paths`; prompt before deletion | gap |
| HI-05 | Approval tiers: auto, one-click, typed | A/H | `authority` grant and authorization | candidate |
| HI-06 | Review is acceptance, not authorization | H/A | `history` + `authority` | routed |
| HI-07 | Steer, queue, stop, and fork-from-turn as distinct verbs | H | `context.append` + session state | candidate |
| HI-08 | Pinned context chips (`@file`, `@symbol`, diagnostics) | H | `context.append --ref/--snap-ref` + `workspace.resolve` | candidate |
| HI-09 | Turn-level diff review with hunk acceptance | H/A | `history.diff` + a path/hunk apply atom | gap |
| HI-10 | Snapshot-unavailable honesty | Auto/H | `history` surface | candidate |

## Heuristic backups

These are not core law. They are kept as candidates until measurement or a lab need justifies them.

- `resume (brief + keywords)` plus a roster and `sub` lineage, for inter-agent discovery and long-term recall. It also doubles as a per-turn working summary and as the seed for `compact`.
- A model classifier to **sort** reversible prompts. It may advise; it never authorizes.
- Per-turn summaries as compact seeds. If long-context models make them unnecessary, drop them without changing `compact` or the other `context` instructions.

## Toolchain realities (five-language subset)

Curated from the five-language survey; the raw report is evidence, not law. Only claims that survive a second read are listed.

| Finding | Consequence | Owner |
|---|---|---|
| Build, test, and install run as external processes and write outside the worktree (`target/`, `node_modules/`, `vendor/`, `~/.cargo`, `~/.m2`, `~/.gradle`, site-packages, container layers) | A worktree rewind does not restore caches or installed environments; `history` must say so instead of implying full restoration | `history`, `human_interface` |
| Format-on-save and watchers rewrite files right after an agent write | External drift, claim invalidation, possible watcher loops; no lock may be held across saves | `workspace`, `concurrency`, `filesystem` |
| Monorepos expose several roots and several toolchains at once | A monorepo is one repository holding several packages or services, each with its own build root and toolchain; use a root set plus per-root toolchain slots, never one global toolchain | `workspace` |
| Generated trees, vendored deps, and caches are large and often ignored | Default discovery excludes them; snapshots are size-capped; lockfiles are the reproducibility anchor | `filesystem`, `history`, `experiment` |
| Package-manager lifecycle scripts (`postinstall`, `prepare`, `build.rs`, annotation processors) execute code | They are `exec`, sometimes network egress; classify them, never treat install as a pure file write | `authority`, `model_actuation` |
| Remote and container execution die independently of the session | Claims expire with the process; toolchain slots are leased, not owned | `workspace`, `concurrency` |
| Test servers bind ports and outlive a step | Ports are leased claims; stop must release them | `concurrency`, `workflow` |
| CRLF/LF and path separators differ per host | Path atoms normalize at the host boundary; diffs must not drown in line-ending noise | `filesystem` |
| Reproducibility is anchored on lockfiles plus recorded toolchain versions, not on OS state | `experiment` records lock hashes and environment descriptors; it does not pretend full determinism | `experiment`, `trace` |

**On the report's "atomic gap" list:** most items are composition or semantics, not new model-facing atoms. A cross-engine snapshot is N commits; path normalization belongs to `filesystem` atoms; snapshot scope is a `history` policy plus manifest; drift coalescing is a watcher plus `commit_batch`; output spill is `context.append --ref` over a CAS blob; oracle taxonomy maps into `workflow.loop`. Three runtime operations do need atomicity, none of them a new instruction: a host-resource lease with fencing, a process-tree run envelope (extending `run_probe`), and an environment pin captured before the first build side effect. The survey justifies no seventh object and no seventh context instruction.

## Search result

The candidate search found:

- **Filesystem:** 12 candidates; 7 routed, 4 candidate, 1 gap.
- **Workspace:** 12 candidates; 3 routed, 9 candidate.
- **Context:** 12 candidates; 5 routed, 6 candidate, 1 refused.
- **History:** 12 candidates; 3 routed, 6 candidate, 3 gap.
- **Workflow:** 8 candidates; 1 routed, 6 candidate, 1 refused.
- **Experiment:** 11 candidates; 2 routed, 7 candidate, 2 refused.
- **Cross-cutting (authority, concurrency, trace):** 21 candidates; 8 routed, 9 candidate, 1 refused, 3 gap.
- **Human interface:** 10 candidates; 1 routed, 5 candidate, 4 gap.

These counts are a search snapshot, not an implementation status. `routed` means a core document already contains a route; it does not mean the route is implemented or tested.

The model-habit survey confirms that no vendor ships a durable, crash-resumable workflow record or a reproducible experiment object. Both stay as ReAssay white space rather than copied features. The five-language survey adds that a source snapshot is not a runnable environment, so `history` must state that rewind is source-only and `experiment` must pin the environment.

## Open decisions before implementation

1. Human save: record every save as a `tx`, or observe it as drift and record only on request? The frontend edit itself is settled; the recording policy is not (HI-01).
2. Media and notebook operations: do they belong in the five-language task face?
3. Model-facing `workflow` and `experiment` calls: kept as candidates; `workflow` is the primary agent object, `experiment` remains evaluation.
4. History reads (`history.query`, `history.diff`, `history.reconstruct`): model-facing read class is a candidate.
5. `runtime.spawn_child`: model call or runtime action? Scope attenuation is fixed either way.
6. Approval defaults per tool class: reversible work uses scoped `allow` / `ask` / `deny`; irreversible work uses explicit `open` / `authorized` / `once` / `session` / `all`; surveys show low-friction market defaults; choose per-tool-class defaults without dropping tiers.
7. Inter-agent discovery (`brief` + `keywords` + roster): keep as a heuristic backup unless a lab workload requires it.
8. Turn-to-snapshot correlation and path-scoped rewind: candidate atoms, not core law.
9. Whether `history.rewind` should refuse or warn when the target depends on a missing cache or installed environment (H-11, H-12).
10. Which GLM/Codex schemas are still missing; do not infer parity from product pages.

## Non-goals

- No new kernel object.
- No vendor-alias layer in the kernel.
- No implementation of concurrency, rollback, or storage in this pass.
- No promise that every surveyed vendor capability is supported.
