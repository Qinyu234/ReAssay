---
name: ui-acceptance
description: >-
  Browser acceptance for a frontend change: golden paths, stream
  reconciliation, anti-flash zero-frame check, screenshots. Use when the
  frontend changed and needs visual/behavioral verification, before declaring
  UI work done, or when the reviewer asks to see it. NOT for checks code can
  answer (unit, types, lint, contract) — those run first, cheaper.
---

# UI Acceptance

Browser verification is the **last gate**, not convenience. Settle what code
can prove first. Use it for what code can't: pixels, motion, timing, reviewer's eyes.

**Concrete values live in project docs, not here** — tokens, colors, banned
palette, durations, capture rate, app-shell path, backend/mock, product/subagent
names, severity labels, routes, exact strings. See project frontend / UI /
schema / backend docs. Don't hardcode them in this skill; if undocumented, say so.

## Modes
1. **Quick** (scoped edit): load surface, screenshot, verify change + no flash
   on touched transition. Minimal; use browser tools directly.
2. **Full** (feature done / pre-commit / review): full checklist. Long run →
   delegate to browser subagent (per host), dedicated context, require screenshots.

## Prerequisites
- Frontend running at known URL; backend = real if built else contract mock.
  **State which used.**
- Missing prereq → say so, **stop**; don't fake acceptance.

## Design subtraction bar (authoring rules)
- **Few focal points:** one primary action / one primary object per surface; everything else recedes.
- **Emphasis is dynamic:** highlight only the active or just-changed element; do not statically highlight all controls.
- **Color only for meaning:** default to neutral tokens; add a hue only when it carries a typed state. No decorative color.
- **Space over density:** generous margins and whitespace; pack density only where it serves scanning.
- **Minimal words:** short labels, no prose help on the surface; convey state by structure.
- **Ruthless cut:** only the retained capabilities appear; speculative panels, toggles, and controls are removed.

## Golden paths (exact names/strings/values per project docs)
- **Boot**: cold load lands default route; all nav entries render documented order + state, incl. disabled placeholders.
- **Streaming**: content appends no layout shift; auto-scroll only while pinned; scroll up disables follow + shows new-content indicator.
- **Reconciliation**: show pending; **hold** buffer; reconcile vs refetched event; gap → explicit marker; **never silent dup or loss**. (No keybinding here.)
- **History/tree**: two-point A/B, connecting trace, density/overview, minimap. (metrics per docs)
- **Approvals**: destructive tier needs typed confirmation (exact token); collapses to persistent one-line audit, **not disappearing toast**; affirm/negative **equal weight**. (labels per docs)
- **Tool calls**: card only when complete; **duration always**; identical consecutive merge with count.

## Anti-flash (hard; exact values per anti-flash doc)
Screen-record at required rate for documented scenarios (cold load, navigation, file open, source/rendered toggle, theme toggle).
- **Render-layer cap:** color/intensity changes are bounded at the render layer. The first paint resolves the theme background; transitions interpolate between two theme tokens, never an unthemed flash; no full-screen brightness swing; an emphasis delta stays inside the theme's light-luminance band.
- **Zero frames** exceed light-luminance threshold outside light theme.
- Boot: **first painted frame** = resolved theme background; banned palette/wrong-theme = **fail**.
- Sandboxed embeds match theme background; wrong-theme/white flash = **highest severity**.
- Cross-fades, documented durations, **no unmount-to-blank**.
- Fallback capture if no tooling; **record method**.
- Static pre-check first (no browser): synchronous theme script in `<head>`, boot background matches theme, `color-scheme` on root, no banned palette; **absent light/dark boot paint = fail**. (exact paths/values per docs)

## Operating rules
- Exclusive-control tab for multi-step; release when done. (verbs per host)
- Never repeat failure w/o new evidence; after N attempts (policy) **stop + report blocker**. Don't brute-force.
- **Don't use browser for what a test answers**; clicking to verify logic → write missing test + flag gap.

## Report (reviewer)
Per item: **pass/fail + evidence**. Inline screenshots for every visual claim. End: mode, backend, method, top-severity. (labels per project)
