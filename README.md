# ReAssay

Local-first agentic + workflow orchestration and evaluation.

## Stack

- **Core**: Rust
- **Workflow source**: restricted Python subset, compiled to immutable graph IR
- **Script source**: restricted Python subset, executed from validated AST/IR
- **Shims**: Rust, Python 3, Java, TypeScript, Go

The Rust core owns filesystem, workspace, HLC, snapshots, authority, concurrency, workflow IR, and experiment records. Python is an authoring and scripting surface only. The frontend has been reset and is pending a from-scratch rewrite under [`frontend/`](frontend/); the human-facing command surface is defined in [`docs/human_interface.md`](docs/human_interface.md).

## Core tensions

Three forces pull against each other; the design stance below names the conflict and what is kept in each trade.

| Pair | Conflict | Stance |
|---|---|---|
| Fast-changing base ↔ compatibility | Model generations, provider SDKs, and toolchains move fast; history, replay, and recorded contracts must stay valid across upgrades. | Keep the core contract stable; isolate the evolving base behind an adapter boundary. A provider swap must not invalidate past records or replay. |
| Compatibility ↔ personalized extensibility | Per-user and per-scenario tools, agents, and workflows must be pluggable, but personal drift cannot rewrite the shared contract. | Extensions live at the boundary, are registered, and stay reversible; the core never depends on a personal extension. |
| Fast-changing base ↔ extensibility | Onboarding new models and tools quickly must not grow an unbounded, unreviewable extension surface. | New capability enters through registration with recorded history; anything not reversible is refused by default. |

**Goal:** replaceable fast periphery, a stable and replayable core, pluggable and reversible extensions.

**Anti-goals:** do not pin a vendor interface into the core; do not break an existing contract for personal customization; do not keep an extension that cannot be rolled back.

## Design principles

Three related dimensions for thinking about the system, not a pipeline or separate module:

| Group | Terms | What it covers |
|---|---|---|
| Taste + Model + Scaffold | Taste · Model · Scaffold | Capability, direction, and acting on reality: human judgment; model capability; the external structure (Context, Tools, Permissions, Runtime, Interfaces) that lets the model act on reality. |
| Goal + Eval + Policy | Goal · Eval · Policy | Direction, evaluation, and bounded optimization: the objective and start; a multi-dimensional, independent evaluation; the bounded object being optimized. |
| Change + Diversity + Compatibility | Change · Diversity · Compatibility | External change, requirement variation, and ecosystem fit: a fast-evolving base; heterogeneous users and tasks; interoperability with existing tools, protocols, standards, and ways of working. |

Relations: Model growth shifts what Taste and Scaffold must carry. Goal may change but stays simple; Eval stays independent and reliable; Policy is optimized but bounded. Change, Diversity, and Compatibility balance each other — none is maximized alone.

Full note: [`Emergence/large-models/post-model/design-principles.md`](Emergence/large-models/post-model/design-principles.md) (external knowledge base, not committed).

## Docs

- [docs/README.md](docs/README.md) — object set, cross-cutting docs, and pages
- [ROADMAP.md](ROADMAP.md) — executable work items for the Rust core and repository tooling
- [docs/engineering/style.md](docs/engineering/style.md) — pinned code style and quality gates, with enforcement status per rule
- [frontend/README.md](frontend/README.md) — redesign specification and prototype
- [docs/reference/README.md](docs/reference/README.md) — reference index: vendor tools, Bash surface, workflow cases, practice-to-rule mapping
- [docs/workflow.md](docs/workflow.md) — codeized, versioned workflows
- [docs/experiment.md](docs/experiment.md) — experiment instance, run, collection, and analysis
- [docs/reference/workflow_cases.md](docs/reference/workflow_cases.md) — LangGraph, n8n, and Temporal cases
