# Three-view design (Edit / Assay / Brief)

Updated 2026-11-19. **Design draft + delivery basis** (user goal: desktop GUI). Split from [`0046`](adr/0046-three-views.md). [`0038`](adr/0038-delete-render-layer.md) STOP lifted for this goal; implementation in `desktop/`. Mechanism in [`contract.md`](contract.md). Rule sentences in [`requirements/`](requirements/README.md): this page points to [R18] (Brief draws the projection others read).

## 1. Old UI design dropped

`ADR-0015` once retracted Assay/Edit/Brief+Session and the desktop Tauri scaffold; `ADR-0038` deleted `web/` + `desktop/` + 41 design-snapshot files (`style.css` 1059 lines, static mock 885 lines, the three served faces 187 lines, demo screenshots from the mock not the app), voiding 0035/0036/0037. **No restore** of `40ea10b`, **no keeping** 0037's "Claude Code surface language" look. The three views are a fresh design, not an old-draft evolution.

The reason is architecture, not style: the old layer's truth lived in CSS and mockups (separate state, could disagree with the app); the new views' truth lives in the chain.

**Design/dev docs (2026-11-16)**: user preferences → [`ui-user-preferences.md`](detail/ui-user-preferences.md); modern frontend (Modern Web Guidance) → [`ui-modern-web.md`](detail/ui-modern-web.md). Still human-decided fact (versionable, an A/B arm), **not an automatic scorer** ([`0017`](adr/0017-ab-target.md)). See [`contract.md`](contract.md) §1.

## 2. Three views = three fold_ids

`V = fold(chain, fold_id)`: purely derived, disposable, recomputable, **no state of its own** ([R05]). UI holds zero local truth.

| View | Role | UI reference | fold consumes | Allowed ops |
|---|---|---|---|---|
| **Edit** | immersive production, human-run | [`shared/UI`](../shared/UI/README.md) layout/interaction | protected path bytes, `can(op,V)`, inverse list, line coordinates, annotation facts | write protected content (sole command entry) |
| **Assay** | audit, experiments, direction debate | [`shared/UI`](../shared/UI/README.md) visual language | same-name fold of two chains, `first_difference`, `Incomparable(Missing[])`, denial, tip | read-only + judgment, no protected writes |
| **Brief** | **build mode**: module/architecture design + spec/source judgment; **run mode**: click a blocker, open card | [`shared/UI`](../shared/UI/README.md) layout | task/module port graph, conditional edges, blockers and retries, plan/call/τ (plan = port graph) | build: draw structure, judge source ([R25]/[R26]); run: click blocker, open card; tuning writes no chain; advance-to-disk: open-questions D1 |

The difference is **the recoverable-info subset consumed + allowed ops**, not "who is looking".

Desktop reproducible launch: `REASSAY_ROOT` / `REASSAY_VIEW` / `REASSAY_PATH` open workspace and view directly, no state outside the chain ([`desktop/README.md`](../desktop/README.md)). UI mechanics live there; taste in [`shared/UI`](../shared/UI/README.md).

### 2.1 Design details

UI references (shadcn.io / Marginalia), the "all records" contract, task=port-graph shape, dual mode and ports: **see [`views-design.md`](detail/views-design.md)**.

## 5. Boundary unchanged

- `ADR-0017` three bans held: no scoring, no winner, no auto-selection. Assay's evidence stream satisfies them; `incomparable` is a first-class status row in the stream, not an error dialog.
- `ADR-0038` clause 2 STOP **not lifted**: the render layer enters mainline after two-arm records matching 0017; its consequence clause allows reopening "premised on two-arm evidence". Unfreeze precondition remains `ADR-0045`'s projection cold-start continuation acceptance.
- `ADR-0029`'s three pipeline compilers stay in the frozen group; this draft does not unfreeze them.

Open items (whether Brief advancing writes protected content, arm-sequence references, line-level `Edit` name disambiguation, `Incomparable` + four-field projection merge) moved out of this draft: see [`open-questions.md`](detail/open-questions.md).
