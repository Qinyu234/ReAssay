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

- Current web stack: TypeScript + esbuild, **no React** in production app today.  
- Designers may deliver Figma + static HTML prototypes.  
- Implementation may later adopt a component library — design tokens should travel.

## Engineering spikes (non-authoritative visuals)

- `/edit` — behavior sketch for Edit human ops.  
- `/brief` — behavior sketch for Brief minimal chrome.  
- `/assay` — **kernel-backed as of 2026-11-03** (replay / dimensions / evidence / eval placeholder); static v0.1 stays under `docs/design/prototypes/` for visual reference only.  
- `/preview` — heavier Brief-shaped mock.  
- `/` — ops console; **not** Assay.
