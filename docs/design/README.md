# Design collaboration workspace

**Audience:** external UI/UX designers and design contractors.  
**Product language:** English only (no Chinese UI, no i18n layer).  
**Owner (product / kernel):** Reassay maintainers.  
**Owner (visual / interaction chrome):** design collaborators working in this folder.

**Authority:** product stance is [`../00-product.md`](../00-product.md). This folder is collaboration material — not the requirements source of truth.

---

## Start here

| Doc | Purpose |
|---|---|
| **[brief.md](brief.md)** | Binding product + interaction requirements for design |
| **[faces.md](faces.md)** | Edit · Brief · Assay — what each face is (and is not) |
| **[constraints.md](constraints.md)** | Hard constraints, anti-patterns, what designers must not invent |
| **[interaction-spec.md](interaction-spec.md)** | **Historical** face-region notes (2026-11-03, `web/` era). Living UI is `go/static/` |
| **[deliverables.md](deliverables.md)** | What to hand back, file layout, review loop |
| **[assets/](assets/README.md)** | Drop zone for mocks, exports, tokens |

Read order: **brief → faces → constraints → deliverables**. Then look at the live faces in `go/static/`.

Kernel contracts (`docs/01`, `docs/06`) are **not** redesigned here. Design compiles human gestures into existing instruction text; it does not invent a second API.

---

## Working rules

1. Put all design artifacts under `docs/design/assets/` (or linked Figma with a mirror export here).  
2. Do **not** edit `go/**` for speculative visual work without maintainer OK — product UI is Go + htmx, `go:embed`.  
3. Prototype HTML/CSS may live under `docs/design/prototypes/` (static only; no new product routes without maintainer OK).  
4. Open questions go in `docs/design/questions.md` (append-only).  
5. English UI copy only. Brand name: **Reassay**. Faces: **Edit · Brief · Assay**.  
6. **Assay is the highest-stakes face:** history / reuse / backtest / evidence — never a metric dashboard.  
7. The frozen TypeScript faces in `archive/web-prototype.tar.gz` are reference only. Do not restore `web/` as the runtime.

---

## Current product surfaces

| URL | Meaning |
|---|---|
| `/` | **Assay** — checkpoint scrub, instructions, paired backtest, registry (`go/static/assay.html`) |
| `/edit` | **Edit** — world tree + auto-recorded edits + instruction trace (`go/static/edit.html`) |
| `/brief` | **Brief** — vibe dialog + session frames + file reader (`go/static/brief.html`) |

Shared tokens live in `go/static/style.css` (ported from `assets/tokens/tokens.json`). No npm, no CDN, no client build.
