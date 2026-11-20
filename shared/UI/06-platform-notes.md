# 06 — Platform notes

How to decide *what the platform can do*, kept separate from how it should look.

## Look it up, do not recall it

The web platform moves faster than any model's memory. For any HTML, CSS or
client-side JS question, consult a maintained source first — MDN, or the
Chrome/Edge/Firefox-maintained **Modern Web Guidance** corpus (a searchable set of
action-oriented skills with ids, retrievable as full text).

Workflow that has held up:

1. **Search** with 2–5 words naming one capability and an action
   (`light dismiss dialog`, `focus visible ring`). Drop framework names and
   business nouns — they poison the result set.
2. **Retrieve** the full guide by id. Do not act on a snippet.
3. **Implement with the native primitive** first (`<dialog>`, `:focus-visible`,
   `content-visibility`, `popover`). Reach for a fallback only when the native path
   is genuinely unsupported.
4. **Re-apply the product's own taste afterwards.** Platform guidance answers
   "how", never "what should this look like here".

## What may enter the repo

| Allowed | Not allowed |
|---|---|
| Component **source** copied in, owned and edited | A runtime dependency for a component (another framework, a UI kit's JS) |
| Plain CSS with custom properties | A design system's tokens as the source of truth |
| Platform APIs behind a thin wrapper | A paid block/template whose shape you cannot change |
| A11y and Baseline facts from a maintained corpus | A UI library's defaults as the design |

Rule of thumb: if removing the dependency would force a redesign, the dependency
was the design. Copy the twenty lines instead.

## Verification that is cheap and worth it

- Keyboard-only pass through every reachable control (tab order, focus ring,
  `Esc`, `Enter`).
- `prefers-reduced-motion: reduce` and `prefers-color-scheme: dark` both honoured.
- 200% zoom without horizontal scroll on the primary column.
- Contrast checked on the *actual* rendered colours, not the token table.
- No console error on load; no font fallback flash that changes layout.

## What this product does not do

- No client-side router that becomes a second source of truth for "where you are".
- No service worker caching a projection: the fold is cheap, the cache is a lie.
- No telemetry hidden in the UI layer. If a measurement matters, it is a record.
