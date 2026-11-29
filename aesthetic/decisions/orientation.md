# Orientation

Status: active aesthetic decision.
Date: 2026-11-29

## Decision

Screen class follows orientation and available height, not device labels. Portrait
is one narrow touch layout; landscape and desktop share the wide workbench.
Tablet and ultra-wide are not separate targets. Desktop 200% zoom is an
accessibility check inside desktop, not a third layout.

## Portrait versus landscape

- Portrait is `(max-width: 900px) and (orientation: portrait)`. One primary task
  column, bottom page navigation, body scroll, safe-area insets, 16px inputs and
  44px targets. Secondary work panels become drawers, never silent content loss.
- Landscape is the wide workbench: slim navigation, three regions, dense
  evidence kept scannable. Short landscape heights (`max-height: 600px`, then
  `420px`) compress padding and chrome but keep the same region order and the
  same ops.
- Do not invent a tablet grid, an ultra-wide grid, or a landscape phone layout
  with different information hierarchy.

## Restored file tree

The Edit tree is a restoration from recorded operation paths in the loaded
window, not a live filesystem browser. "All recorded paths" is the root state.
Show path counts, history-cap and stale/unavailable captions, and a plain
"No paths" state. A restored node is evidence, so do not imply current file
existence, historical bytes, or a workspace baseline that was never recorded.

## Evidence Book

The Edit evidence region is a book of records, not a log console. Its sections
are History, References, Referenced-by, and Evidence limits. State limits as
text: current contents, historical bytes, and initial state are unavailable when
not recorded. Never decorate an empty or unavailable record as if it were data.

## References and Referenced-by

- References are outgoing links from the selected operation: other paths in that
  operation and the original operation for an undo.
- Referenced-by are incoming links to it: referencing undo operations and
  Session events that name the operation.
- Keep the two directions separate and named in plain language. Disable a link
  with an explicit reason when navigation is not configured. State stale,
  unavailable, or empty results as text; never draw an edge that is not recorded.

## Brief Project/Session sidebar

Projects group Sessions. The filter offers All, Unassigned, and project
Sessions with loaded, stale, or unavailable counts. The Session list marks
archived state and next sequence in text, and uses a mark plus `aria-pressed`
for selection, not color alone. In portrait the work panel becomes a dialog
drawer with focus trap, Escape close, and focus return to its invoker; the phone
session picker stays a native `<select>` with explicit option text.

## Rotation continuity

On an orientation media-query change, recompute layout in place. Preserve the
selected Workspace, path, operation, Project, and Session, plus scroll and
disclosure context. Close only drawers that cannot exist in the new orientation
and return focus to the invoker. Do not reload, change route, re-fetch evidence,
flash a full-screen transition, or reset state; the same object keeps the same
state and only changes organization.

## Do-not-copy boundaries

- Do not restore commit `40ea10b` or keep the ADR-0037 "Claude Code surface
  language": warm charcoal `#141413`, raised `#262624`, cream `#faf9f5`, coral
  `#d97757`, brand serif plus UI sans plus mono, and default dark.
- Do not import Anthropic CDN fonts, star SVG assets, or the Claude product
  shell/runtime, and do not imitate a Claude chat product.
- Do not copy logos, illustrations, marketing text, proprietary icons, or exact
  brand palettes from the official reference captures; they are comparison
  artifacts, not runtime assets or taste judgments. Apple interaction behavior
  is an approved source per `apple-interactions.md`; only behavior and
  information structure are borrowed.
- Do not revive the deleted render layer where truth lived in CSS and static
  mocks. Visual truth stays in the chain.
- Do not style ReAssay as a terminal emulator or TUI: no terminal-frame styling,
  square panel corners, or a border around every row.
- Do not promote Version A Quiet Precision to default; it remains an alternate.

## Verification

Rotate each of Edit, Brief, and Assay between portrait and landscape and confirm
selection, focus, disclosure state, and evidence content survive with no page-level
horizontal overflow. Confirm desktop 200% zoom, drawer focus return, and that
every restored node and evidence link states its own provenance and limits.
