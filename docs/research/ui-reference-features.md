# Feature list and audit of UI reference sites

Updated 2026-11-17. **External research archive; not a decision, not scheduled, introduces no dependency.** The user asked to expand the two reference-site features registered in [`../detail/views-design.md`](../detail/views-design.md) §2.1 item by item and check them against the preferences. Screenshots (headless Chrome 1440×900): `.tmp/shadcn.png`, `.tmp/marginalia.png` (local, not committed). **The only concrete design baseline is `views.md`**; this document is reference material only.

## 1. shadcn.io (page self-description, a primary self-report page)

| Item | Number / self-report |
|---|---|
| Independence | built on shadcn/ui, **not an official site** |
| blocks | 6,231, 56 categories; hero 150 / features 170 / pricing 108 / testimonials 100 / login 100 / settings 100 / command menu 100 / tables 100 |
| templates | 14 (full Next.js sites) |
| components | 175 React (Base UI / Radix / React Aria / Ark UI); 169 each for Vue / Svelte / Solid |
| examples / charts / hooks / icons | 1,033 / 331 (bklit charts on TanStack Charts) / 35 / 294k+ (222 libraries) |
| DESIGN.md | 500 brands (Stripe / Linear / Apple…), with colors/typography/components |
| theme builder | 8 styles × 7 grays × 18 colors × 5 radii |
| Delivery | *code lives in your repo*, source enters the repo rather than an npm dependency |
| MCP | 38 AI clients, 22 tools (Pro) |
| Visual (from the screenshots) | near-black background + white type, giant sans-serif headlines, grayscale subtext, restrained pill buttons, generous whitespace, fine grid lines; sticky promo bar + a sectioning cadence of "big heading + one sentence + CTA" |

Motion effects (Pro, not introduced here): 35 animated buttons / 97 text effects / 100 backgrounds / 100 WebGPU shaders.

**Boundaries**: which parts were taken is [`views-design.md`](../detail/views-design.md) §2.1's table, not this page's; the observed reasons are the four mutually exclusive frameworks (a second-runtime conflict), the Pro/MCP auto-install chain and the promo bar. The charts' **data types** are the one item with no design entry yet: they can carry the world difference of one arm, never scoring/ranking ([`0017`](../adr/0017-ab-target.md)).

## 2. Marginalia (page self-description + screenshots)

In one line: *distraction-free editor with a dual-layer layout for prose and margin notes*; *cloning puts the source in your workspace*.

| Group | Four features |
|---|---|
| Sentence-level anchoring | Dynamic scroll repositioning / active line highlight / context-aware annotation show-hide / sentence-aware marks |
| Dual-layer workspace | annotation hide toggle / separate margin rail / focus-mode editor / cream paper aesthetic |
| Smart export engine | PDF with annotations / Markdown / plain-text manuscript / metadata exclusion toggle |

**Key boundary**: **local device saving** by default, cross-device sync as a paid feature—a head-on conflict with "UI zero local truth / record everything" (owner: [`../views.md`](../views.md) §2 and [`views-design.md`](../detail/views-design.md) §3), so it was not taken; the borrow decision is [`views-design.md`](../detail/views-design.md) §2.1's. *When to skip* explicitly says it is unsuitable for real-time multi-person collaboration, short content, **data-heavy dashboarding**, **kanban-style project management**—the same exclusion for Assay / Brief is in that §2.1 table. Visuals: cream paper + large serif type + inkwell photography on the right + double-layer manuscript/margin rail—the taken part is the two-column + anchoring shape, not the palette (preference owner: [`ui-user-preferences`](../detail/ui-user-preferences.md) §3).

**Granularity difference**: the deliberate deviation ("logical line" here vs the source's sentence level, anchors from line-level records on the chain rather than the DOM) is stated once in [`views-design.md`](../detail/views-design.md) §2.1; this page does not restate it.

## 3. Check against ui-user-preferences (reference only, not part of the design audit)

Clause text is owned by [`ui-user-preferences`](../detail/ui-user-preferences.md) §1; this table records only whether each reference site happens to match.

| Clause | shadcn.io | Marginalia |
|---|---|---|
| Restrained layout | generous whitespace, single focus ✅ | dual layer ✅ |
| Soft page / restrained color | grayscale, no blowout ✅ | gentle cream ✅ |
| Very few focal points | one headline + one CTA ✅ | one claim + one primary button ✅ |
| Cursor selection / motion guidance | not shown on the marketing page | not shown |

Neither site offers a checkable cursor/motion implementation—that is delivered by guidelines such as MWG `focus-visible`, outside these two sources.

## 4. Boundaries

Lists external features and audits only; adds no decisions, does not schedule, does not change `views.md`/`ui-user-preferences.md`/`contract.md`, introduces no dependencies or components, and does not commit screenshots. The per-feature audit against the **concrete design** (`views.md`) is in [`ui-feature-audit.md`](ui-feature-audit.md).
