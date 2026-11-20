# 04 — Visual language

Night only. One palette, three typefaces, two durations. The constraint is
deliberate: the product's information is dense and textual, so the visuals stay
quiet and the state colours do the talking.

## Palette

| Token | Value | Used for |
|---|---|---|
| `--bg` | `#12151a` | window |
| `--paper` | `#1a1f27` | editor / card body |
| `--rail` | `#151920` | side columns |
| `--ink` | `#e8eaed` | primary text |
| `--muted` | `#9aa3af` | secondary text, labels |
| `--line` | `#2c3440` | hairlines |
| `--accent` | `#ff6d5a` | the one warm signal (selection edge, focus, refusal) |
| `--accent-soft` | `rgba(255,109,90,.16)` | accent at rest |
| `--teal` | `#04a9b5` | primary action |
| `--ok` | `#5ad67d` | pass |
| `--bad` | `#ff6d5a` | fail, denial |

Rules:

- Near-neutral by default; two accents (warm + teal) and two verdict colours. That
  is the whole budget.
- A colour must answer "which decision does this help make?". No colour, no answer.
- Backgrounds sit within ~8% luminance of each other. Depth is hairlines and
  spacing, not stacked greys.
- Never encode meaning by hue alone: pass/fail also carry a word or a glyph.

## Typography

| Role | Stack | Notes |
|---|---|---|
| Display | Iowan Old Style → Palatino → Georgia → serif | brand and view titles only |
| UI | Segoe UI → Helvetica Neue → sans | everything structural |
| Mono | Cascadia Code → Sarasa Mono → Consolas → monospace | paths, hashes, ids, payloads |

- Body 13–14px; labels 11–12px uppercase, letter-spaced; tree rows 12–13px.
- Line height 1.45 for prose, 1.2 for dense rows.
- Mono for anything a user might copy into a shell, without exception.

## Motion

Two durations, both defined in one place:

| Motion | Duration | Curve |
|---|---|---|
| Colour / border / shadow change | 140ms | linear |
| Movement (card slide, chevron rotate) | 160ms | ease |

- Nothing self-animates. No keyframes, no loops, no shimmer.
- Motion only where a change must be noticed. Everything else is still.
- Movement is the optional half: colour is not (see below).

## Photosensitivity — a hard rule

> **To avoid triggering photosensitive epilepsy, colour changes stay soft: no
> flashing, no blinking, no sudden brightness jumps — every colour change fades
> over at least ~140ms, and nothing on the screen animates by itself.**

Why this is a rule and not a preference: a flash is a physiological trigger, not
an aesthetic choice. Restyling pressure will always favour "snappier"; the body
does not get a vote in that argument, so the threshold is written down and tested.

The concrete form, as implemented:

1. **No flashes.** Nothing changes colour or brightness more than three times per
   second; in practice the product has no repeating animation at all, so the count
   is zero. `@keyframes` and `animation:` are absent from the stylesheet, and a
   test fails if either appears.
2. **Soft switches.** `background-color`, `border-color` and `color` are faded at
   140ms. Hover, selection, focus, pass/fail and blocked states all cross-fade
   instead of cutting.
3. **No brightness jumps.** No full-screen inversion, no white flash, no white
   "loading" overlay. A state change never changes the luminance of the whole
   viewport at once.
4. **Reduced motion keeps the fade.** Under `prefers-reduced-motion: reduce`,
   slides and rotations are dropped immediately, but the colour fade stays:
   removing the fade too would turn a soft switch back into a hard cut, which is
   the opposite of the goal.
5. **Tested, not just written.** A witness test scans the stylesheet: no
   `@keyframes`, no `animation:`, every duration ≥ 120ms, the three colour
   properties present in the fade list, and a reduce-motion branch that drops
   `transform` while keeping `background-color`. Comments are stripped before
   scanning, so a comment that mentions the word does not count as a declaration.

The same reasoning generalises: any signal that affects the body (flash, shake,
auto-scroll, forced zoom) belongs in a test, because prose loses every argument
against a redesign.

## Contrast and focus

- Body text ≥ 4.5:1 against its surface; large text and hairlines ≥ 3:1.
- The focus ring is the accent at 2px with a 1px offset, never `outline: none`
  without a replacement.
- Selection is a filled accent-soft band **plus** a 2px accent edge on the leading
  side, so selection survives a colour-blind viewer and a monochrome screenshot.
