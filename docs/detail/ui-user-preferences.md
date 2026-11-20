# UI User Preferences (this repo)

Updated 2026-11-16. **Repo-wide** visual / interaction facts (they apply to any UI / WebView / interface sketch in the docs; not limited to `desktop/`). Mechanism truth still lives only in the chain ([`contract.md`](../contract.md)); this draft is **not** an automatic scorer and must not be turned into an optimizer ([`0017`](../adr/0017-ab-target.md) three prohibitions).

View shapes and fold consumption see [`views.md`](../views.md). How to write the platform see [`ui-modern-web.md`](ui-modern-web.md). On conflict: **this repo's preferences > general modern front-end guidance > model default aesthetics**.

## 1. Front-end basic principles (hard rules)

| Principle | Meaning |
|---|---|
| **Restrained layout** | Fewer sections, fewer columns, fewer decorative frames; one thing per screen; no dashboard-style fragments piled up |
| **Soft pages** | Gentle overall temperament: natural transitions, contrast not blown out, surfaces not harsh |
| **Colour on demand, added sparingly** | Near-neutral by default; add colour only when something needs distinguishing / emphasising, and for each addition you must be able to say why |
| **Hierarchy highlights very few things** | Within one viewport there is usually one single "primary focus"; secondary information recedes; no bolding everywhere / highlighting everywhere |
| **Cursor emphasises selection** | Focus and selection state must be clearly perceptible (keyboard / pointer); selection is one of the main feedback channels |
| **Motion draws attention** | Motion is used on **changes that need to be seen** (entering focus, blocking, selection switching); do not animate in decorative loops |

### 1.1 Landing check (ask yourself before writing UI)

1. What is the **single primary focus** of this screen? Is everything else de-emphasised?  
2. For any new colour / motion / border: does removing it make understanding worse? Keep it only if it does.  
3. Is selection / focus more prominent than "the decoration next to it"?  
4. Is the motion pointing the way, or stealing the show?

## 2. Alignment with the three views (excerpted from views, no separate style invented)

| View | Preference landing |
|---|---|
| **Edit** | Three columns (path tree / body / margin) + **logical line** anchoring; the main area is clean (no stacked borders, no toolbar noise); annotations in the edge rail |
| **Assay** | Evidence stream centred, icon + text; `incomparable` is one line in the stream, not a pop-up scare; which blocks are borrowed is owned by [`views-design.md`](views-design.md) §2.1 |
| **Brief** | Central canvas + left and right periphery; the two states stay one canvas with a toggle (states defined in [`views.md`](../views.md) §2, details in [`views-design.md`](views-design.md) §4.1) |

Common: **UI zero local truth** — diagrams and panels are all `fold(chain)`; do not restore `40ea10b`, do not reuse the 0035/0036/0037 visual language.

## 3. Explicitly not wanted

- Purple / indigo gradients by default, cream background + terracotta accent, newspaper-dense setting, glow everywhere / multiple shadow layers / stacks of rounded pills — unless a product view explicitly needs it and still obeys §1.  
- Statistics bars, schedules, address blocks, promo chips, floating badges crammed into the first screen.  
- Card-ifying everything: if a border / shadow / background can be removed without harming understanding, remove it.  
- Turning this file, or any "design principle", into automatic scoring / automatic arm selection.

## 4. Revision

Preference changes modify only this document; [`views.md`](../views.md) keeps only view mechanisms and reference sources; [`contract-grammar.md`](contract-grammar.md) §3 points back here.
