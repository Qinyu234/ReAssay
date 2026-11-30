# ReAssay Documentation Index

- [`../README.md`](../README.md) — Top-level overview, core premises, modular architecture summary, and repository entry points.

## Backend Modules (`docs/backend/`)
- [`backend/filesystem.md`](backend/filesystem.md) — Dedicated `Filesystem` region, 5-stage `zstd` hot-to-year lifecycle, curated model Bash base instructions, combinator grammar, and local 5-language `reassay_shim`.
- [`backend/environment_and_exemptions.md`](backend/environment_and_exemptions.md) — Dockerfile-style `Boxfile` (`reassay.box.toml`), local sandboxed toolchain exemptions (`git`, compilers, registry-proxied package managers), and Two-Room Quarantine rules for `curl`.
- [`backend/tape.md`](backend/tape.md) — Pure autoregressive `Tape` backend, `Preset` (`system + tool_defs`), MCP-shaped JSON tool contracts, and 6 minimal `Tape` primitives (`forward/backward` stream).

## Frontend & Three Pages (`docs/frontend/`)
- [`frontend/interaction_and_session.md`](frontend/interaction_and_session.md) — Human Reader-First interaction (Logical vs. Visual lines, cursor, selection, delete, copy-paste), frontend `Session` (`mental_flow`), per-session chat switches (`compact`, `Preset`, `provider * model * thinking_effort`), and strict **vertical subagent tree**.
- [`frontend/three_pages.md`](frontend/three_pages.md) — Eye-friendly **Nord** theme (**Nord Dark** primary, **Nord Light** optional), Page 1 (`Workplace`), Page 2 (`Session` Tree & Triage $\to$ Stream), Page 3 (`Workgraph / Trace`), and MIT component bindings.

## Three Cross-Cutting Systems (`docs/systems/`)
- [`systems/authority.md`](systems/authority.md) — **Authority System**: Universal instruction-adapted permission gate, deterministic `principal_token` resolution, PostgreSQL `ROLE`/`RLS` vertical subagent grant lattice, Two-Room `curl` taint guard, Use-Only `Secret` broker, and post-proof roadmap for destructive operations.
- [`systems/concurrency.md`](systems/concurrency.md) — **Concurrency System**: Local bounded execution, two-phase short SQL transactions (`ReadSet`/`WriteSet`), HLC + Three-Tier Time Barrier + Hiccup Meter, single-writer `Tape` leases, `FOR SHARE` / `SKIP LOCKED` tier locks, and `YieldedTool` async detach.
- [`systems/backtracking.md`](systems/backtracking.md) — **Backtracking System**: Append-only + Copy-on-Branch law, `Filesystem` `forward/backward` inverse ledger + snapshots, `Tape` lightweight `forward/backward` prefix slicing, full-line halt restore, and per-page decoupled rewind.
- [`systems/verification_and_research.md`](systems/verification_and_research.md) — Formal TLA+ mapping (`../spec/`) and verified primary-source literature.

## Open Architecture Explorations (`docs/open/`)
- [`open/workflow_and_experiment.md`](open/workflow_and_experiment.md) — Open design explorations: `Workflow` choreography (Signal-Processing Feedback FSM, ECS hypotheses, horizontal composite nodes), `Experiment` metrics/statistical grading, future Cloud remote execution, and post-proof destructive op registration.
