# ROADMAP

Updated 2026-11-19. **Feature ordering in [`02-priority.md`](docs/02-priority.md)**; progress here, history in [`roadmap-history`](docs/detail/roadmap-history.md). Rules in [`requirements/`](docs/requirements/README.md) ([P01] [P15] [R20]).

## Current

- **All docs FRETish** (2026-11-19): rules in the [P table](docs/requirements/project.md) (P01–P17); active docs hold descriptions + `[P##]` pointers only ([P13]); acceptance `tests/doc_code.rs`, `tests/scope.rs`.
- **Desktop delivered, alpha channel packaged** (2026-11-16): `desktop/` Tauri shell, Edit / Assay / Brief per [`views.md`](docs/views.md); `pwsh -File scripts/dist.ps1` → `dist/<channel>/reassay.cmd` (GUI + kernel CLI + manifest, gitignored); NSIS bundle from `desktop/`.
- **Three-block seam table (design)**: [`seam-three-blocks.md`](docs/detail/seam-three-blocks.md) — four-segment `emits/records` + falsifiable "no continuity break"; A/B **still frozen** (design ≠ acceptance).
- **Minimal work scenario**: 5×2 single-language (one home cell per language + agent four tools) plus a dev session (break → no output → fix → output → `undo`); `fixtures/lang-tasks/`, `tests/cli_development.rs`. Mixed/C ABI, model streaming/truncation deferred.
- **F06 / F07**: projection slices + recoverable/incomparable; design in [`features-build-reuse`](docs/detail/features-build-reuse.md) §2.5.
- **F19 first cut** (2026-11-18): `user_id` → `u64`, one `acl/<u64>` per user, kernel-issued ids, revoke = `undo`, zeroing/elevation, actor and HLC into the chain; acceptance `tests/permission_table.rs`. **Not done**: SQL side `user_id`, interface auto-registration, `denial` carrying the actor.
- **FRET pipeline into the agent** (2026-11-19): controlled vocabulary, semantic export, 10 monitors; `req formalize|record|status|check --record`, requirements and verdicts into the chain ([F20](docs/features/F20-requirement-ledger.md)), self-check [R20]; [`research/fret-pipeline`](docs/research/fret-pipeline.md).
- **Features wiki** (2026-11-18): 31 entries one page each → [`docs/features/`](docs/features/README.md); BUILD/REUSE/STOP split in `features-build-reuse`, `doc_code` checks the graph.

## Scheduled

Empty—F09 mount delivered; open items: [`open-questions`](docs/detail/open-questions.md).

## Frozen

| Item | Status |
|---|---|
| Fork / backtest (S10/F12) | projection cold-start acceptance **passed**; unscheduled, waiting on seam rhythm |
| A/B two arms (T1) | strategically frozen; needs seam covering `emits/records` with no continuity break |
| Render layer | old layer deleted by 0038, not restored; 2026-11-16 goal unfroze, delivered three-view desktop |
| Warp compatibility | not pulled, not connected; only "return `(chain, first-difference, verify matched)`, never a score" |
| model sidecar · pricing/greedy · SQL subset · Euler6/account/session_ops | stay frozen |
| Multi-device/carried cloud (class 4) | unscheduled, no reserved interface (ADR-0049) |

## Shelved / design only

- `vacuum`: not doing (sole true delete, no inverse).
- Swapping the underlying language: unscheduled; better to learn compiler components and hardware.
- Memory system: research + decide only (ADR-0040), no expansion.

## Quality

`pwsh -File ./scripts/check.ps1` (`TEMP`/`TMP`→`target\_tmp`). Default: fmt → build → lib → 19 integration/fixture groups (incl. 5×2, FRET, CLI loop, scope); `-Full` adds coverage and CRAP; `-Mutants` mutation. **The gate is serial**: two cargo tests contend for the lock and hang.
