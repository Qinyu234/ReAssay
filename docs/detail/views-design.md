# Three-View Design Details (split out from views)

Split out from [`../views.md`](../views.md) §2.1 (the old §2.1–§4 material). The three-view table and the boundaries are still in the views main document; this document holds the reference sources, the full "record everything" contract, and the task / port-graph shape.

### 2.1 UI reference sources (given by the user on 2026-11-15, page contents verified)

The user gave two URLs as design references. The following is registered per **each page's own account**, with no speculation; this draft is still an unscheduled design draft, both sites are only **shape references**, not dependencies, not sources of truth, and do not enter features ([`features/`](../features/README.md)).

| Source | What the page actually is | Corresponds to | Borrowed | Not borrowed |
|---|---|---|---|---|
| [shadcn.io](https://www.shadcn.io/) | An **independent** project, self-described as *built on shadcn/ui*, **not the official shadcn/ui site**; 6,231 blocks / 14 templates / 175 components, covering React / Vue / Svelte / Solid, Tailwind CSS v4; React can run Base UI / Radix / React Aria / Ark UI, the rest run Ark UI; 500 brand `DESIGN.md` files; self-described *code lives in your repo* (component source is copied into the repo and is yours, not an npm dependency); ships an MCP server so AI agents can install components; components are free, blocks/templates are Pro | **Assay**'s evidence-panel blocks (tables / dialogs / command menus / settings pages), and the landing form of an external design asset | the form of **component source going into the repo** (rendered assets ≠ state truth, no conflict with "UI zero local truth"); `DESIGN.md` as an **external fact with a swappable version** (the version can be swapped and can serve directly as an A/B arm, but must still not become an automatic scorer) | Pro paid blocks/templates; the MCP server and agent auto-install chain (an external runtime, not this repo's mechanism); introducing four frameworks at once (breaks the "second runtime / multi-language ports" STOP); treating it as a UI source of truth or as decisive aesthetics |
| [automatio.ai / Marginalia](https://automatio.ai/templates/marginalia) | A long-form writing app template: two-layer layout (body manuscript + a separate margin rail); **sentence-level anchoring** (sentence-level anchoring: dynamic scroll repositioning, active-line highlighting, context-note visibility, sentence-aware markup); a hidden-annotations toggle, focus mode, cream-paper aesthetic; a smart export engine (PDF / Markdown / plain text with annotations / **metadata exclusion toggle**); the page explicitly states **local-device save by default**, cross-device sync is a paid feature; «When to skip» explicitly says it is unsuitable for real-time multi-person collaboration, short content, **data-heavy dashboarding and kanban-style project management** | **Edit**'s body/margin split and anchoring shape | the body + margin rail pair and its anchoring, a hidden-annotations toggle, metadata excludable on export (**what is exported is the derived surface, not the truth**); the third column (the path tree) is this repo's own addition, not from this source | **local save by default** (a head-on conflict with "record everything / UI zero local truth"); paid cross-device sync (category 4, not scheduled, no interface reserved); treating export as a truth outlet; applying it to Assay / Brief (the source itself rules out dashboards and project-management canvases) |

**One granularity difference must be remembered**: the views §2 table describes Edit as three columns with **logical line anchoring**, whereas the source template uses **sentence-level anchoring**. The two granularities differ; this repo taking "logical line" is a **deliberate deviation**, not a faithful restatement of the source template, and the two must not be conflated when citing. The anchoring coordinate is ultimately given by line-level records on the chain (§3 "record everything"), not by the template's DOM structure.

## 3. The "record everything" contract

Every observable state transition inside the pipeline domain enters the chain, leaving no UI-local state: adding, removing and changing nodes, trigger conditions and end conditions, condition edges (upstream ends ⇒ triggers downstream), task definition versions, block start and end, every retry (with the previous attempt's id and reason), execution evidence, Marginalia annotations.

- The canvas is not editor state but a projection of `fold(chain)`; **the graph is never written to disk, only the records that produce the graph are**.
- Annotations entering the chain is the Edit→Assay data contract; otherwise "why these lines were changed" is Category C irreproducible information (the decision-point example in `ADR-0039`, "which lines `sed -i` hit"), and Assay cannot review it.
- A retry is a **new record**, not an overwrite; without the previous id, Assay cannot distinguish "the same task run twice" from "two tasks".
- Consistent with the `ADR-0045` growth law: a new record shape must first answer "does it write protected contents? what is the inverse?"

## 4. Brief's two states and the task definition shape

### 4.1 Build state vs run state (user, 2026-11-16)

| State | What you do | UI |
|---|---|---|
| **Build** | like bottling / module / architecture / hardware design: place modules, define ports and condition edges | draw on n8n's **dot grid**; left and right columns for tuning parameters and inspection |
| **Run** | see the **blocking position** (which module / which edge it is stuck on) | the same canvas highlights the blocker; no second truth relied on |

### 4.2 Task / plan = port graph

A task = **a pipeline with entry point(s) and endpoint(s)**, analogous to HDL. Port meaning see [`contract-grammar.md`](contract-grammar.md) §1 (trigger / end conditions, owns no data; a connection = a control-flow condition edge).

**Ruled (2026-11-16)**: **a plan is essentially a port graph**. The existing `plan::compile` linear ordinal is only a transitional implementation and **must not** be treated as the final shape any more; new work evolves toward the port graph. The linear table and the port graph once conflicted — the ruling is that the port graph wins. Type landing: [`src/plan.rs`](../../src/plan.rs) `PortGraph` / `compile_port_graph` (no disk writes; Brief D1 still open).

**Ready-made parts**: the `session_ops` state machine (blocking / retry candidates); `order()` performs the commutativity / order-preservation decision on the dependency edges the condition graph provides — still the input source for the port-graph execution layer.


## 5. UI canon (English, finished draft)

The three views' **design reasoning** is kept in a separate finished English draft, to carry over to the next project: [`shared/UI/`](../../shared/UI/README.md) (principles / layout / interaction / visual and motion / review checklist). It is only reasoning, **not a requirement source**: behaviour is governed by [`requirements/`](../requirements/README.md) and the chain, and on conflict those win. The hard rules for colour and motion (guarding against photosensitive epilepsy: colour-change fade, no auto-playing animation, keep the fade when reducing motion) land in [R29](../requirements/features.md) and [`F29`](../features/F29-colour-fades.md), watched by `tests/ui_motion.rs`.
