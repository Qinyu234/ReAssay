# UI Design Language (Pinned)

> **Status**: The visual/interaction port. Functional truth lives in [`api_contract.md`](api_contract.md) and [`frontend.md`](frontend.md); **craft truth lives here**. Design polish that disagrees with this document is wrong; changes are explicit revisions.
> **Evaluation**: aesthetics has no automated arbiter — acceptance is a screenshot loop with the owner. This document exists so every agent invents the *same* aesthetic.
> **Copy sources**: **Zed** (restraint, chrome-minimal, typographic hierarchy over decoration) · **Linear** (motion discipline: fast, purposeful, never blocking) · **Raycast** (palette/keyboard-first command surfaces) · **GitKraken** (lane color grammar) · **Cursor/Claude Code** (tool-card information design). Do not copy any product's *look* wholesale; copy their *discipline*.

## 1. Principles (ranked)

1. **Density is the feature.** This is a professional instrument. Information per square centimeter beats friendliness. Target: comparable row density to VS Code's SCM panel, not a chat app.
2. **Motion explains causality, never decorates.** Animation exists to show *where something went* (a new lane sliding in below its fork origin; the head pointer moving FORWARD on rollback). Anything that doesn't explain a state transition is cut.
3. **One accent, many neutrals.** The UI is monochrome-nordic except: tier colors (grey/blue/red) which are *semantic* (authority), lane colors (identity), and taint badge. Color never appears without meaning.
4. **Keyboard is primary.** Every mouse affordance has a visible keyboard equivalent; focus states are as designed as hover states.
5. **Honesty over polish.** Loading = hatched ghost regions, never fake content; empty states name the reason; irreversible is visually harder than reversible everywhere it appears.

## 2. Tokens

```ts
// Nord-derived, dark default (light theme = mechanical inversion, no redesign)
bg:        { base: '#2E3440', raised: '#3B4252', overlay: '#434C5E', inset: '#242933' }
fg:        { primary: '#ECEFF4', secondary: '#D8DEE9', muted: '#7B88A1', faint: '#4C566A' }
accent:    '#88C0D0'   // interactive affordance only (links, focus rings, active rail)
tier:      { read: '#7B88A1', write: '#81A1C1', destructive: '#BF616A' }
taint:     '#B48EAD'   // tainted_private badge, nothing else
lanes:     ['#88C0D0','#A3BE8C','#EBCB8B','#B48EAD','#81A1C1','#D08770']  // branch identity, assigned by fork order
status:    { ok: '#A3BE8C', warn: '#EBCB8B', err: '#BF616A', running: '#88C0D0' }

font: {
  ui:   'Inter, system-ui',          // 13px base, 1.45 line-height
  mono: 'JetBrains Mono, Consolas',  // 12.5px; ALL commands, paths, hashes, durations, diffs
  scale: [11, 12.5, 13, 15, 18]      // no other sizes
}
space: [2, 4, 6, 8, 12, 16, 24]      // px, nothing else
radius: { card: 6, chip: 4, dialog: 8 }
elevation: overlays only (1 shadow token: 0 8px 24px rgb(0 0 0 / .35)); no raised-card shadows
```

**Density modes**: `comfortable` (default, 28px rows) / `compact` (22px rows, SCM/transcript/tree views remember per-panel choice). No third mode.

## 3. Motion Spec

| Trigger | Animation | Duration / easing |
|---|---|---|
| Panel open/close, collapse | height/opacity | 120ms `ease-out` |
| New lane / fork edge appears | slide-from-origin + fade | 200ms `ease-out` |
| Head pointer advance (commit, rollback) | translate along lane to new node | 250ms `ease-in-out` — **the one indulgence**, it IS the product metaphor |
| Hover states | color/underline only | 80ms |
| Streaming tokens | none (text appears; no fade per token) | — |
| Approval card dock/undock | slide from composer edge | 150ms `ease-out` |
| **Forbidden** | spring/bounce, skeleton-shimmer loops, parallax, anything >300ms, animation that blocks input | |

Reduced motion: respect `prefers-reduced-motion` → all of the above become instant cuts except head-pointer advance (250ms → 0ms + brief highlight ring).

## 4. Component Craft Directives

**Activity rail & status bar (Zed discipline).** Rail icons monochrome, active = accent left-border + label; no badges except Approvals (count, red dot only when destructive pending). Status bar 24px, mono font, cursor segments separated by `·`, pin/follow lock icon 12px — the most information-dense 24 pixels in the product.

**ToolCallCard (Session view).** Header row: status dot · mono tool name · duration right-aligned (tabular-nums, always visible). Input rendered as a mono block with syntax-muted punctuation; output truncated at 12 lines with a real expander (not "..." that lies). Merged cards show `×N` chip; expanding reveals individual rows, each with its own duration. Error state: left border `err` red, output head+tail preserved, middle elided with line count.

**Approval card.** Sits on `overlay` bg with 1px tier-colored left border (4px for destructive). The command block is the visual center — mono, full width, never truncated, soft-wrapped. Countdown is a thin progress hairline under the command (Linear-style), not a ticking number alone. Destructive dialog: different shape (centered modal, 480px, typed-confirmation input with mono echo of the expected token), so no shared muscle memory with inline cards.

**Global Time Tree.** Lane = 28px horizontal band with 1px lane-color left spine; TxNode = 10px glyph (circle reversible / hard-fill square irreversible), no cards-on-canvas. Zoom <0.35 → density ribbon: 4px bar per lane-minute bucket, opacity ∝ tx count. Selection A/B = accent / white rings; shared-ancestor path = 2px accent trace. Minimap: 160×100 corner overlay, viewport rect 1px accent. Fork edge: 1.5px dashed lane-color curve; the new lane animates in directly below its origin (motion spec).

**Diffs.** GitHub grammar in our tokens: added `rgb(163 190 140 / .12)` wash, removed `rgb(191 97 106 / .12)`, hunk header `inset` bg mono 11px. No syntax highlighting inside diffs in v1 (it lies about context); line numbers `faint`.

**Rendered view.** Content column max 720px centered on `base`, prose in ui font, code blocks mono on `inset`. Source↔rendered toggle keeps scroll anchoring visible: a 120ms cross-fade, never a jump.

## 5. Anti-Flash Invariants (闪光弹 — hard requirements, testable)

**No white or unstyled paint may ever reach the screen, at any moment in the app's life.** Every transition is a smooth cross-fade from a dark state to the next state.

1. **Boot — dark from pixel zero.** `index.html` carries an inline `<style>html,body{background:#2E3440}</style>` and an inline synchronous `<script>` that applies the theme class in `<head>`, before any external CSS/JS. `color-scheme: dark` on the root so native surfaces (scrollbars, form controls, dialog backdrops) can never paint light. First paint is always `bg.base`; content **fades in from dark** (150ms `ease-out`, opacity only — not a white-to-dark correction). This applies equally to the future Wails shell: native window background set to `#2E3440` before the webview loads.
2. **Route / panel switches — never unmount-to-blank.** Previous content stays mounted until the next is ready (`keepPreviousData` discipline from `frontend.md` §5.3); swaps are 120ms cross-fades. dockview panels are kept alive, not remounted.
3. **File opens (source or rendered).** The incoming view starts at opacity 0 over the outgoing one; cross-fade 120ms. A file whose content isn't loaded yet shows the *previous* file with a hatched loading wash — never a blank or light panel.
4. **Sandboxed iframes (rendered view, previews).** The `<iframe>` element itself has `background: #2E3440`; injected documents set `background`/`color-scheme: dark` in their first inline style before any content. Content swaps cross-fade via a double-buffer (new iframe fades in over the old, then the old unmounts). A white iframe flash is a P1 bug.
5. **Editor / diff surfaces.** CodeMirror and diff containers are themed before first paint (background applied via static CSS on the container, not via JS after instantiation). No default-white editor flash on mount or theme toggle.
6. **Theme toggle (dark↔light).** Animated as a 200ms cross-fade of the whole token set (CSS transition on color/background-color), never a class swap that repaints mid-frame; `color-scheme` flips in the same frame as the tokens.

**Acceptance test (behavior-level)**: cold load, route navigation, file open, rendered-toggle, and theme toggle are each screen-recorded at 60fps; **zero frames** may exceed the light-luminance threshold outside the light theme. Boot sequence additionally verified: the very first painted frame is already `#2E3440`.

## 6. Anti-Goals (explicitly rejected)

- Chat-app aesthetics (bubbles, avatars, centered narrow thread as the product).
- Dashboard/widget grids, home screens, marketing-empty-states with illustrations.
- Glassmorphism, gradients, glow, animated backgrounds.
- Per-hunk accept/reject UI, trophy/streak gamification.
- Dark patterns around destructive tiers (e.g., making Allow visually louder than Deny — they are equal-weight; the tier color carries the semantics).

## Changelog
- 2026-12-02: Initial pin.
- 2026-12-02: Added §5 Anti-Flash Invariants (owner directive: smooth transitions everywhere; boot must be dark from pixel zero, fade dark→content; covers boot, routes, file opens, sandboxed iframes, editors, theme toggle; 60fps zero-light-frame acceptance test).
- 2026-12-02: §5 + `frontend.md` §8.1 acceptance codified as executable project skill `.cursor/skills/ui-acceptance/` (golden paths, hold/compare/flag checks, 60fps zero-light-frame recording, static anti-flash pre-check, owner screenshot report). Browser verification is the last gate: code-answerable checks (types/tests/lint) always run first.
