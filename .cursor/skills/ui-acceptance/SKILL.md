---
name: ui-acceptance
description: >-
  Run ReAssay frontend behavior acceptance in a real browser: golden paths,
  hold/compare/flag stream reconciliation, and the anti-flash 60fps
  zero-light-frame test, with screenshots for the owner. Use when the frontend
  has changed and needs visual/behavioral verification, when the owner asks to
  "see it", or before declaring any UI work done. NOT for checks that code can
  answer (unit tests, types, lint) — those run first and cheaper.
---

# UI Acceptance (ReAssay)

Browser verification is the **last gate, not a tool of convenience**. Anything
answerable from code (types, unit/property tests, lint, RPC conformance) is
settled there first. This skill exists for what code cannot prove: pixels,
motion, timing, and the owner's eyes.

## Modes

1. **Quick check** (after a scoped UI edit): load the affected surface,
   screenshot, verify the specific change + no light flash on the transition
   you touched. One or two browser actions — use the browser tools directly.
2. **Full acceptance** (feature complete, pre-commit, or owner review): the
   full checklist below. Long sequence — delegate to the `browser-use`
   subagent so it runs with dedicated context, and require it to return
   screenshots.

## Prerequisites

- Frontend running (dev server or Wails shell), reachable at a known URL.
- Backend: real `reassayd` if built; otherwise the contract mock
  (`tests/frontend/` fixtures). State which one the run used.
- If anything above is missing, say so and stop — do not fake acceptance
  against a half-running app.

## Golden paths (from `docs/engineering/frontend.md`)

- [ ] **Boot**: cold load lands on Workspace; five rail entries render
      (`Workspace`, `Sessions`, `Time Tree`, `Approvals`, `Workflow`/
      `Experiment` **disabled** with placeholder panel).
- [ ] **Sessions**: open a session; streaming tokens append without layout
      shift; auto-scroll follows only while pinned at bottom; scrolling up
      flips follow off and shows `N new tokens ⌄`.
- [ ] **Hold / compare / flag** (docs/engineering/frontend.md §8.1): at commit, the turn shows
      `committing…` and the buffer is **held**, then reconciled against the
      refetched event; a gap (delta for committed turn / uncovered
      `block_index`) surfaces an explicit **gap marker** — never silent
      duplication, never silent loss.
- [ ] **Time Tree**: A/B selection rings (accent / white), shared-ancestor
      2px trace, density ribbon below zoom 0.35, minimap viewport rect.
- [ ] **Approvals**: destructive tier shows the typed-confirmation card
      (type the endpoint/app name); after decision it collapses to a one-line
      audit row — never a disappearing toast. Allow and Deny are equal-weight.
- [ ] **Tool calls**: card appears only when the call block is complete;
      duration always shown; identical consecutive calls merge with a count.

## Anti-flash acceptance (`docs/engineering/ui_design.md` §5 — hard requirements)

Screen-record at 60fps each of: cold load, route navigation, file open,
source↔rendered toggle, theme toggle.

- [ ] **Zero frames** exceed the light-luminance threshold outside light
      theme, in every recording.
- [ ] Boot: the **very first painted frame** is already the resolved theme
      `bg.base` (default light `#F5F6F8`; dark `#121212` asphalt). Nord `#2E3440` = fail.
- [ ] Sandboxed iframes: the `<iframe>` element itself matches `bg.base`; a
      wrong-theme or white iframe flash is a **P1 bug**.
- [ ] Transitions are cross-fades (120ms content, 200ms theme); no
      unmount-to-blank.

If frame capture tooling is unavailable in the environment, use CDP
`Page.startScreencast` or stepped screenshots, and record the method used.

## Anti-flash static pre-check (fast, do this first)

Before opening the browser, grep `app/index.html` for the invariant's static
half: inline `html,body{background:#f5f6f8}` (light default) **or** dark
`#121212` under `data-theme='dark'`, synchronous theme script in `<head>`,
`color-scheme` on root. Nord `#2E3440` is retired — its presence is a fail.
Absent light/dark boot paint = fail without a browser run.

## Operating rules

- Lock the tab for multi-step runs; unlock when done.
- Never repeat a failing action without new evidence; after ~4 failed
  attempts, stop and report the blocker (login, dialog, missing data) instead
  of brute-forcing.
- Do not use the browser to answer what a test can answer. If you find
  yourself clicking to verify logic, write the missing test instead and flag
  the gap.

## Report format (to the owner)

For each checklist item: pass/fail + evidence. Embed screenshots inline for
every visual claim (boot first frame, approvals card, gap marker, time tree
selection, theme toggle mid-fade). End with: mode used (quick/full), backend
used (real/mock), recording method, and any P1s.
