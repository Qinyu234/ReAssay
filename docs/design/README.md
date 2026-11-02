# Design collaboration workspace

**Audience:** external UI/UX designers and design contractors.  
**Product language:** English only (no Chinese UI, no i18n layer).  
**Owner (product / kernel):** Reassay maintainers.  
**Owner (visual / interaction chrome):** design collaborators working in this folder.

---

## Start here

| Doc | Purpose |
|---|---|
| **[brief.md](brief.md)** | Binding product + interaction requirements for design |
| **[faces.md](faces.md)** | Edit · Brief · Assay — what each face is (and is not) |
| **[constraints.md](constraints.md)** | Hard constraints, anti-patterns, what designers must not invent |
| **[deliverables.md](deliverables.md)** | What to hand back, file layout, review loop |
| **[assets/](assets/README.md)** | Drop zone for mocks, exports, tokens |

Read order: **brief → faces → constraints → deliverables**.

Kernel contracts (`docs/01`, `docs/06`) are **not** redesigned here. Design compiles human gestures into existing instruction text; it does not invent a second API.

---

## Working rules

1. Put all design artifacts under `docs/design/assets/` (or linked Figma with a mirror export here).  
2. Do **not** edit `src/reassay/kernel/**` for visual work.  
3. Prototype HTML/CSS may live under `docs/design/prototypes/` (static only; no new product routes without maintainer OK).  
4. Open questions go in `docs/design/questions.md` (append-only).  
5. English UI copy only. Brand name: **Reassay**. Faces: **Edit · Brief · Assay**.  
6. **Assay is the highest-stakes face:** redesign from scratch; do not restyle legacy `/`.

---

## Current product surfaces (reference only — not design targets)

| URL | Meaning for design |
|---|---|
| `/edit` | Early **Edit** engineering spike — usable for flow reference, **not** visual final |
| `/brief` | Early **Brief** engineering spike (project/session/composer/model/browser/files) — **not** visual final |
| `/assay` | Assay v0.1 static exploration (graph lab) — **not** the target IA; owner direction is **surveillance-style step replay** + dimensions / task set / eval / policy (see [brief.md](brief.md)) |
| `/preview` | Heavier Brief-shaped mock — structure hint only |
| `/` | Legacy **ops / snapshot console** — **do not** treat as Assay product direction |

Screenshots of spikes may be outdated; prefer this folder’s brief over live pixels.
