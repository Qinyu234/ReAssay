# Nord Theme

Status: active aesthetic decision.
Date: 2026-11-29

## Decision

Nord supplies semantic color values only. It does not define layout, density,
spacing, radius, motion, or information hierarchy. A theme change swaps token
values; the structure, state model, and interaction rules stay identical.

## Modes

- Night is the primary default direction; the first load resolves to Night.
  System and Light remain selectable: System follows `prefers-color-scheme`
  and updates live while selected, while Light and Night force their resolved
  scheme.
- The control labels are exactly System, Light, and Night; "dark" is the stored
  value for Night, not a user-facing word.
- Apply the resolved scheme before paint through `color-scheme` and the
  `theme-color` meta so native controls and the browser chrome agree with the
  surface. Persist the user's choice, not a resolved guess.

## Role mapping

- Polar Night is the dark slate family. In Night it is canvas and surfaces
  (PN0 background, PN1 surface, PN2 raised, PN3 hover and lines). In Light it is
  primary text, muted text, and faint text.
- Snow Storm is the light neutral family. In Light it is canvas and surface
  (SS1 canvas, SS2 surface). In Night it is text (SS2 primary, SS1 muted,
  SS0 faint).
- Frost is the single accent family. Frost-3 is the Light accent, Frost-0 is the
  Night accent, Frost-1 is the shared strong/selection value, and Frost-2 builds
  quiet lines and hovered surfaces. One accent hue only.
- Aurora is state only: red for danger, orange or yellow for warning, and green
  for success. Aurora purple has no assigned UI role. Aurora never decorates a
  default control or a normal row.

## Native controls

Keep native `<button>`, `<select>`, `<input>`, and `<textarea>` semantics and
native focus behavior. Give `<select>` and `<option>` explicit foreground and
background colors, set `accent-color` and `caret-color`, and let `color-scheme`
drive scrollbars, dialogs, and form widgets. Do not replace native pickers with
drawn lookalikes or remove outlines. Phone inputs stay at least 16px and targets
at least 44px.

## Focus, selection, and state colors

- Focus uses a 2px solid `--accent-strong` outline with a 2px offset, inset
  inside dense panels, tape, composer, and navigation. It is visible and
  unobscured in every mode and under reduced motion.
- Text selection uses Frost-1 background with Polar Night-0 text in both modes.
  Active rows and navigation use raised surface, a shape or mark, and
  `aria-pressed`; color is never the sole selection signal.
- Hover and active states increase contrast; they never reduce it. Disabled
  controls use native `disabled`, reduced opacity, and a not-allowed cursor.
- Success, warning, and danger appear only for recorded state and always pair
  with text or glyph. Empty, stale, and unavailable states stay neutral unless
  the state itself is a real warning or failure.
- No gradients, glass, multicolor chips, or per-theme brand palette swaps. The
  same semantic role keeps the same meaning in every mode.

## Separation from layout

Do not theme the grid. No theme-specific DOM, region order, density, radii,
motion, or disclosure rules; no interaction branch on the active mode. Switching
System, Light, or Night must not reflow the page, move regions, lose focus or
selection, change counts, or alter evidence content. Only color token values may
differ.

## Verification

Check all three modes on desktop and phone: native controls, focus visibility,
selection, state colors, and contrast. Force a live system-scheme change while
System is selected and confirm colors follow without layout shift or state loss.
