# Version B Static Evidence — Round Five

Captured on 2026-11-29 after the round-four delta was addressed. Same build and
method as `../static-round4/README.md`, with one layout correction: the short
landscape Edit grid now gives the Trace and Evidence Book rows enough height,
so their status lines are fully visible at 844x390 instead of clipping.

22 PNGs cover desktop 1280x800, desktop-large 1920x1080, phone portrait 390x844
and phone landscape 844x390, in Light and Night where captured, plus Brief Tape
and Lineage states. `metrics.json` records the exact viewport, document size,
overflow flags, resolved theme and scheme, page title, and capture-time console
errors. Console errors and failed same-origin requests are zero. Desktop and
landscape captures have no page-level overflow; portrait uses the intended
single-column body scroll.

These remain tokenless preview states. The local token is deliberately absent,
so every page shows an honest unauthorized notice rather than invented records.
This evidence supports static-direction review only. Real-data desktop and
phone acceptance, keyboard and dialog runtime checks, 200% zoom, reduced
motion, and long-content behavior are separate gates recorded in
`docs/architecture/WEB.md` §7 and `aesthetic/tools/ui-review-loop.md`.
