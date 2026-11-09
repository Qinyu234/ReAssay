# Design constraints & anti-patterns

## Hard

1. **English UI only** — no Chinese labels, no locale switcher in v1.  
2. Face names fixed: **Edit**, **Brief**, **Assay**.  
3. Do not invent kernel APIs or instruction verbs.  
4. Text is the system of record; do not design a media-centric product.  
5. Accessibility: keyboard paths for Edit; focus rings; contrast AA for text.

## Anti-patterns (explicit)

| Avoid | Why |
|---|---|
| Using legacy `/` ops UI as Assay | Product owner rejects that direction |
| Purple/indigo “AI SaaS” default | Brand/cliché |
| Warm cream + terracotta brochure look | Cliché |
| Dense newspaper / broadsheet layout | Wrong tone |
| Emoji as primary navigation | Noise |
| Dashboard KPI strip in Edit/Brief first viewport | Wrong job |
| Card stacks in the hero | Prefer one composition |
| Dark-only first delivery | Light-first; dark tokens secondary |

## Frontend reality (for handoff)

- **Living product UI:** Go + htmx, embedded from `go/static/` (no npm, no CDN, no client build).  
- Design tokens: `docs/design/assets/tokens/tokens.json` → `go/static/style.css`.  
- Designers may deliver Figma + static HTML prototypes under `prototypes/`.  
- Frozen TypeScript faces: `archive/web-prototype.tar.gz` (reference only).

## Living surfaces

- `/` — **Assay** (history / reuse / paired backtest / registry).  
- `/edit` — **Edit** (tree + auto-recorded instruction edits + trace).  
- `/brief` — **Brief** (vibe dialog + frame reader).  
- Static hi-fi under `docs/design/prototypes/` is visual reference only.
