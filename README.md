# ReAssay

Dissatisfaction with **architecture that grows complex by default**, against the bet that a **minimal architecture** is what lets capability grow without bound. This rewrite is **restrained**: cut to what is necessary, then rebuild — not another layer of ceremony on the old law.

**Task face:** real coding work in **TypeScript**, **Rust**, **Go**, **Python 3**, and **Java**.

## Requirements (live)

1. Prefer the **smallest** substrate that still does the five-language work honestly. Core shape is **`6+3+2`**: six objects, three cross-cutting documents, two interaction surfaces.
2. Complexity that does not buy capability is rejected; expansion happens by composing few primitives, not by accumulating harness surface.
3. Compatibility pipeline:
   - surveyed tool habits in [`docs/engineering/research/`](docs/engineering/research/)
   - candidate capabilities routed through [`docs/human_interface.md`](docs/human_interface.md) or [`docs/model_actuation.md`](docs/model_actuation.md)
   - the six kernel objects below (`filesystem`, `workspace`, `context`, `history`, `workflow`, `experiment`)
   - plan and candidate inventory: [`docs/engineering/proposals/data_pipeline.md`](docs/engineering/proposals/data_pipeline.md) — plan only
4. The two interaction surfaces stay separate:
   - [`docs/human_interface.md`](docs/human_interface.md) — human workbench
   - [`docs/model_actuation.md`](docs/model_actuation.md) — accepted model utterances that may actuate the runtime
5. Six objects use **Definition → Necessity → Supported → Basic / minimum units & syntax**.
6. Three cross-cutting documents stay separate because each has independent room to grow:
   - [`docs/authority.md`](docs/authority.md) — host `root` sovereignty, read/write/exec permission, ownership, standing grants, and irreversible authorization;
   - [`docs/concurrency.md`](docs/concurrency.md) — history-order commits, expiring claims, idempotency + max-wait before irreversible execution, and fail-closed conflict;
   - [`docs/trace.md`](docs/trace.md) — OTel-shaped projection aligned with `history` and `experiment`, never canonical storage.
7. Implementation-heavy mechanics belong in engineering plans, not core law:
   - concurrency extensions: HLC, leases/fencing, OCC read/write sets, scoped branch halt;
   - rollback and `read_time`: owned by [`docs/history.md`](docs/history.md), with mechanics deferred;
   - history storage: append-only events + content-addressed snapshots + forward/backward ops; adaptive zstd is a proposal.
   See [`docs/engineering/proposals/data_pipeline.md`](docs/engineering/proposals/data_pipeline.md).
8. The current three-surface workbench is the UI baseline. Copy supported capabilities from existing tools; do not invent a new UI language.
9. Do not resurrect old Preferences / thesis / Owns keyword salad as live law.
10. Upstream originals for mechanical checks: [`docs/reference/upstream/`](docs/reference/upstream/).
11. **Scale direction, not extra current permission:** multiplayer + multiagent + multiplatform expansion, including web, reuses `principal → scope → capability → grant → authorization`, attenuation, revocation, conflict + provenance + recheck; simplify `authority`, no parallel kernel. Whether web needs a separate permission type remains a focused open question; no web-specific type is assumed.

## Entry

| Doc | Role |
|---|---|
| [`docs/human_interface.md`](docs/human_interface.md) | Human workbench |
| [`docs/model_actuation.md`](docs/model_actuation.md) | Model → actuation |
| [`docs/filesystem.md`](docs/filesystem.md) | First of the six |
| [`docs/authority.md`](docs/authority.md) | Permission / ownership / authorization |
| [`docs/concurrency.md`](docs/concurrency.md) | Ordering and conflict |
| [`docs/trace.md`](docs/trace.md) | OTel-shaped projection |
| [`docs/README.md`](docs/README.md) | Docs index |
| [`docs/engineering/proposals/data_pipeline.md`](docs/engineering/proposals/data_pipeline.md) | Compatibility pipeline plan |
