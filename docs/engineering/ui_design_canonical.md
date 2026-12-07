# UI Design (Canonical, Non-Core)

Single canonical non-core source for UI design in this repository. Concise English.

## Precedence

1. Core 6+3 frozen docs (`docs/FROZEN.lock`; incl. `docs/traceability.md`) always win. Never edit.
2. Pinned interface contracts: `app/src/gateway/{types,client,errors,pagination,sseSubscribe}.ts`, `docs/engineering/api_contract.md`, `docs/engineering/schema_and_contracts.md`. Never silently change.
3. User-directed current version: `docs/engineering/ui_design.v2_current.md`.
4. Pinned baseline version: `docs/engineering/ui_design.v1_pinned.md` (existing protected docs).
5. Pinned information architecture is preserved; pixel styling is not copied.

On conflict, preserve both as explicit versions; do not silently resolve. No fake references; no created anti-flash requirement; no flash/glare added.

## Pinned information architecture

1. IDE/Read (`/w/files`)
2. Agent/Session (`/s/:id`)
3. Workflow/Experiment (`/workflow`, `/experiment`)
Shared bottom time scrubber on every surface. Secondary `/tree`. Routes: `/w/files`, `/s/:id`, `/workflow`, `/experiment`, `/tree`, `/approvals`.

UI lives in `app/` + `docs/engineering/`, not `docs/traceability.md`. Mock mode at `http://localhost:5173`.

## References (link, do not copy)

- Frozen core: `docs/traceability.md`, `docs/workspace.md`, `docs/session.md`, `docs/history.md`, `docs/workflow.md`, `docs/experiment.md`, `docs/filesystem.md`, `docs/authority.md`, `docs/concurrency.md`.
- Pinned baseline: `docs/engineering/ui_design.md`, `docs/engineering/frontend.md`.
- Interfaces: `docs/engineering/api_contract.md`, `docs/engineering/schema_and_contracts.md`.
- Versions: `docs/engineering/ui_design.v1_pinned.md`, `docs/engineering/ui_design.v2_current.md`.
