# Apple Interaction Patterns

Status: active aesthetic decision.
Date: 2026-11-29.

## Decision

The user explicitly authorized borrowing Apple interaction behavior and
crawling Apple feature documentation as design input. ReAssay adopts Apple
Human Interface Guidelines interaction patterns as a primary source for
navigation, modality, controls, gestures, focus and accessibility behavior.
Visual identity remains ReAssay's Nord Night system; only behavior and
information structure are borrowed.

## Sources crawled

- `https://developer.apple.com/design/human-interface-guidelines/modality`
- `https://developer.apple.com/design/human-interface-guidelines/action-sheets`
- `https://developer.apple.com/design/human-interface-guidelines/gestures`
- `https://developer.apple.com/design/human-interface-guidelines/tab-bars`
- `https://developer.apple.com/design/human-interface-guidelines/sidebars`
- `https://developer.apple.com/design/human-interface-guidelines/buttons`
- `https://developer.apple.com/design/human-interface-guidelines/focus-and-selection`
- `https://developer.apple.com/design/human-interface-guidelines/accessibility`
- `https://developer.apple.com/design/human-interface-guidelines/keyboards`
- `https://developer.apple.com/design/human-interface-guidelines/labels`
- `https://developer.apple.com/design/human-interface-guidelines/layout`

## Patterns adopted

1. **Tab bar for top-level navigation.** Phone uses a bottom tab bar with a
   label beneath each icon; desktop places the same three page switches in the
   top bar at the right. Tabs navigate between equivalent sections and preserve
   each section's state. Tabs are never used as action buttons and do not
   occupy a separate left rail.
2. **Adaptable sidebar.** Desktop uses a slim rail; compact widths use the tab
   bar. Secondary panels can be hidden, and critical actions are not placed at
   a sidebar's bottom edge where a window can hide them.
3. **Purposeful modality.** A modal is used only for a focused task. It has a
   clear button dismissal plus a backdrop/dismiss path, and it explains what
   happens to user content if closing could lose it. Modal stacks stay a
   single path through the hierarchy.
4. **Action sheets.** Destructive confirmations use at most four buttons,
   place Cancel last, and label the destructive action explicitly.
5. **Buttons.** Labels start with a verb in title-style capitalization. The
   primary role goes only to a nondestructive action. On phone a primary action
   may span the width; sharing a row means equal heights.
6. **Standard gestures.** Tap activates; swipe reveals actions, scrolls, or
   dismisses; drag moves; touch-and-hold reveals context. A shortcut gesture
   supplements a visible control and never replaces it. Every gesture has an
   onscreen alternative.
7. **Focus stability.** Focus is not moved without user action, except when the
   focused element disappears; then focus moves to the nearest valid target.
   Keyboard-only parity is required, including Full Keyboard Access behavior.
8. **Targets and spacing.** Phone targets are at least 44px with spacing around
   controls; inputs use at least 16px text. Gestures stay simple and avoid
   timed auto-dismiss.
9. **Selectable labels.** Identifiers, paths, HLC values and messages remain
   selectable/copyable so full text is always available.
10. **Confirmation for hard-to-recover actions.** Archive and undo require
    confirmation with an explicit reason; a disabled control explains why.

## Fidelity

The user directed that a borrowed case is copied completely and at pixel
level: spacing, radii, target sizes, alignment and state treatment follow the
reference structure rather than an approximate interpretation. Copy behavior
and measured structure faithfully; do not substitute a nearby value because it
looks close enough. Record any deliberate deviation in this file.

## Boundaries

Do not copy Apple logos, SF Symbols, proprietary icons, Liquid Glass materials,
brand palettes, marketing copy, app chrome, or exact app skins. Official
captures remain comparison artifacts, not runtime assets. Security and
authority rules are unchanged: the server remains the source of truth, all
rendering uses DOM APIs and `textContent`, and no state or delivery evidence
may be inferred for visual effect.

## Verification

Review each adopted pattern against `docs/architecture/WEB.md` §6, the
`reassay-frontend` skill, and the three-model gate. A borrowed behavior that
conflicts with server authority, keyboard access, or honest evidence is not
adopted.
