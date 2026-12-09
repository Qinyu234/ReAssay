# Frontend

The previous prototype was removed. This tree now holds the redesign specification and one interactive prototype; no application implementation is committed.

## Deliverables

| Artifact | Purpose |
|---|---|
| [`design/00-reference-analysis.md`](design/00-reference-analysis.md) | Reference products, observed patterns, reuse decisions |
| [`design/01-information-architecture.md`](design/01-information-architecture.md) | Objects, actions, states, and the instruction each action lowers to |
| [`design/02-wireframes.md`](design/02-wireframes.md) | Shell layers, dimensions, surface tab sets, and what the prototype does not implement |
| [`design/03-interaction-spec.md`](design/03-interaction-spec.md) | Spatial behaviours, transitions, cards, flows, keyboard map, and acceptance |
| [`design/04-visual-design.md`](design/04-visual-design.md) | Typography, spacing, colour, components, density |
| [`prototype/index.html`](prototype/index.html) | Single-file interactive prototype, sample data only |

The prototype is self-contained and opens directly in a browser. It demonstrates the global shell, the three workspaces, the four spatial behaviours, the multi-track trace timeline with cross-workspace navigation, and the Assay graph and source switch. It is not wired to the backend.

## Implementing from this tree

Read in order: [01](design/01-information-architecture.md) for objects, actions, and instructions; [02](design/02-wireframes.md) for composition, dimensions, and surface tab sets; [03](design/03-interaction-spec.md) for behavior, flows, and acceptance; [04](design/04-visual-design.md) for tokens and components; [00](design/00-reference-analysis.md) for the reasoning behind a reuse decision.

Two rules keep an implementation honest:

- Every dimension and capability in [02](design/02-wireframes.md) is marked prototype or specified. A specified item is binding and is not demonstrated by the prototype.
- Acceptance is defined in [03](design/03-interaction-spec.md) section 10. A change that fails a listed check does not land.

## Owned elsewhere

- Human-facing command surface and the three pages (Edit / Brief / Assay) are defined in [`../docs/human_interface.md`](../docs/human_interface.md). This tree implements no page yet.
- Core state, persistence, authority, and replay live in the Rust core. The UI is a projection client: it never computes history or holds a store handle.

## Design method

Design starts from the interface questions, not from a prototype or a generic principle. For every surface, answer in order:

| Question | Ask |
|---|---|
| **What** | What object is the user operating on? |
| **Why** | Why does the user need this interface? |
| **Where** | What information must be visible together? |
| **How** | How does the action happen, and how does state change? |
| **Priority** | What deserves the primary space first? |

The three pages raise the abstraction level stepwise; a lower level must remain reachable at any time.

## Render-layer constraints

Design goals such as long reading, eye care, and game-like dynamism reach the render layer. The constraint categories are: color and luminance bands, contrast, motion and transition limits, refresh assumptions, and where the theme must resolve on first paint.

The research behind these constraints has landed in the Emergence knowledge base under `Emergence/large-models/post-model/`: `render-layer-luminance-bands.md`, `render-layer-motion-refresh-first-paint.md`, and `game-engine-render-layer-implications.md`. No value is pinned in this tree yet; a later revision must turn them into tokens in [04](design/04-visual-design.md).

## Reference material

Reference detail from VS Code Workbench, Claude Code, n8n, and Temporal is merged into [00](design/00-reference-analysis.md), including the patterns that were inspected and deliberately not adopted. No separate note library is kept in this tree.
