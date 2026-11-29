# Frontend Review Checklist

Use this after reading the main `reassay-frontend` skill.

## Semantics and accessibility

- [ ] One clear `h1`; headings form a logical hierarchy.
- [ ] Skip link is the first focusable element and works.
- [ ] Landmarks identify navigation, main content, and complementary regions.
- [ ] Every control has a visible label or accurate accessible name.
- [ ] Native buttons/links/selects are used before ARIA.
- [ ] Icon-only buttons have descriptive names; decorative icons are hidden.
- [ ] Focus is visible, high contrast, and never covered by sticky UI.
- [ ] Dialogs trap focus, close with Escape, and restore invoking focus.
- [ ] Full keyboard flow works without pointer-only actions.
- [ ] Drag/swipe gestures have click/keyboard alternatives.
- [ ] Async status is announced politely without stealing focus.
- [ ] Status is not conveyed by color alone.
- [ ] Text and essential UI meet WCAG AA contrast.
- [ ] Reduced-motion preference removes non-essential motion.

## Layout and content

- [ ] Desktop and phone layouts have no page-level overflow; desktop 200% zoom is checked.
- [ ] Inputs are at least 16px on phone.
- [ ] Targets are at least 24px on desktop and 44px on phone.
- [ ] Long titles, IDs, errors, JSON, and messages do not break layout.
- [ ] Empty, loading, sparse, dense, offline, and error states exist.
- [ ] Empty states explain the next action.
- [ ] Errors identify the problem and recovery path.
- [ ] Metadata uses tabular numbers and locale-aware dates.
- [ ] Prose uses curly quotes, `…`, and non-breaking glued units.
- [ ] Structural labels encode real hierarchy or sequence.
- [ ] No dead controls, fake links, or unexplained disabled states.

## Forms and state

- [ ] Submit remains available for validation, then disables while in flight.
- [ ] In-flight controls keep their label and show progress.
- [ ] Double submission is prevented.
- [ ] Session send retries reuse an idempotency key for the same request.
- [ ] Ambiguous network failures never trigger an automatic POST retry.
- [ ] `stale`, `conflict`, `send_active`, and `archived` responses refresh server state.
- [ ] Unsaved Changes warnings protect navigation where needed.
- [ ] Paste is allowed; input is not blocked keystroke-by-keystroke.
- [ ] Correct input types, input modes, autocomplete, and spellcheck are set.
- [ ] Native selects have explicit colors for Windows dark mode.

## Visual system

- [ ] Color, type, spacing, radius, shadow, and motion tokens are defined.
- [ ] Type scale and line lengths support the operational density.
- [ ] Typeface choice is deliberate, not an accidental default.
- [ ] Alignment and spacing follow a consistent rhythm.
- [ ] Radii are concentric and hierarchy-aware.
- [ ] Hover/active/focus increase contrast.
- [ ] No generic gradient/glass/card-kit decoration dominates.
- [ ] One memorable quality is intentional; excess decoration is removed.
- [ ] Motion clarifies cause/effect and uses compositor-friendly properties.
- [ ] `transition: all` is absent.

## Security and resilience

- [ ] API content is rendered with DOM APIs/`textContent`, never `innerHTML`.
- [ ] No external CDN, font, analytics, or image request exists.
- [ ] Tokens and credentials are never displayed or logged.
- [ ] Provider key values are never requested by the UI.
- [ ] Polling pauses when the document is hidden.
- [ ] Failed polling preserves last server data and shows reconnect state.
- [ ] No optimistic UI claims a Workspace mutation succeeded before server proof.
- [ ] Delivery-unknown and failed turns remain visibly distinct from success.

## Verification record

- Keyboard only: pass / fail / not exercised
- Desktop width: pass / fail / not exercised
- Phone width: pass / fail / not exercised
- Desktop 200% zoom: pass / fail / not exercised
- Reduced motion: pass / fail / not exercised
- Long content: pass / fail / not exercised
- Console/network: pass / fail / not exercised
- TypeScript typecheck and generated-asset parity: pass / fail / blocked
- Static visual review: approved / changes requested / pending
- Real-data review: approved / changes requested / pending
