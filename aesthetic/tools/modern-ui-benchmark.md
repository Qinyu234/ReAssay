# Modern UI Benchmark for ReAssay

Status: comparison framework for continuous full-page review.
Aesthetic authority: `aesthetic/UI.md`.

## Scope and authority

- The minimum judgment unit is a complete page or site. Review Edit, Brief, and Assay together; color, radius, softness, emphasis, typography, and density are whole-page qualities, not isolated component scores.
- Evaluate only two screen classes: desktop and phone. Desktop may use common laptop and large desktop widths. Phone means narrow touch layout. Do not create tablet or ultra-wide design targets.
- Browser zoom at 200% is an accessibility check inside desktop, not a third layout.
- `aesthetic/UI.md` is the user's aesthetic source. Public sources below are comparison axes, not skins, assets, or prescriptions.
- No user judgments exist in `cases/sites` yet. Do not infer personal taste or fill user-only judgments from this benchmark.
- Every review round requires real server-backed data for Edit, Brief, and Assay on both classes. `SAMPLE` markup may scaffold layout, but cannot be the sole review evidence or support a live/success claim.

## Source comparison

| Source | Primary axis | What ReAssay should borrow | What not to copy | Evidence on a full desktop page | Evidence on a full phone page |
|---|---|---|---|---|---|
| WCAG 2.2 | Perceivable, operable, understandable, robust interfaces with testable AA criteria | Contrast, keyboard access, reflow, visible focus, accessible names, status cues, and reduced motion as release gates | Treating conformance as an aesthetic direction, or an automated pass as a complete review | All three pages through real tasks: contrast readings, logical headings, complete tab order, dialog focus return, readable content at 200% zoom | Narrow-layout contrast, named controls, non-color status, logical reading order, visible focus, and usable touch flow |
| NN/g heuristics | Usability: system visibility, user control, consistency, error prevention and recovery | Honest status, recognizable actions, predictable navigation, recoverable errors, and help at the point of need | Turning heuristic checklists into personal taste scores or adding explanatory chrome everywhere | Real loading, stale, conflict, offline, archived, and recovery states across Edit, Brief, and Assay | The same tasks without hover or precision pointer dependence; clear next action and recovery after errors |
| Apple HIG | Platform-native clarity, deference, hierarchy, and direct manipulation | Native semantics, restrained chrome, clear focus, spatial relationships, and familiar dialog behavior | macOS or iOS chrome, platform-specific navigation, or native skins unrelated to ReAssay's workbench | Coherent desktop hierarchy, keyboard shortcuts, native controls, focus restoration, and restrained state feedback | Touch-sized controls, safe-area handling, predictable back/dismiss behavior, and no hover-only information |
| Material 3 | Adaptive layout, semantic roles, state layers, shape, and motion systems | Semantic color roles, adaptive grouping, explicit interaction states, and motion that explains change | Material palettes, default shapes, component recipes, or marketing-style expressive decoration | Consistent tokens and states across complete pages, including selected, disabled, warning, and critical regions | Compact grouping that preserves task order, clear pressed/focus states, and touch targets without desktop compression |
| GitHub Primer | Developer-tool clarity, typography, density, and documented system behavior | Legible identifiers, strong information hierarchy, compact controls, useful metadata, and accessible component states | GitHub branding, repository-centric navigation, or its exact visual language | Long paths, IDs, histories, configuration values, and status labels remain scannable on Edit, Brief, and Assay | Long content wraps or opens in bounded detail views; navigation and actions remain reachable without horizontal page scroll |
| Vercel Web Interface Guidelines | Web interface quality: semantics, accessibility, interaction detail, and resilience | Native controls, robust focus, keyboard support, responsive fit, clear async feedback, and purposeful transitions | Vercel or Geist branding, monochrome as a mandate, or landing-page visual conventions | Full workflows with no console errors or unexpected same-origin failures; visible focus and stable layout during updates | Touch-first flow, 44px targets, 16px inputs, safe focus under sticky UI, and no clipped content |
| Linear | Focused, dense, keyboard-first operational work | Restrained emphasis, efficient navigation, compact information density, and low-noise motion | Linear's exact layout, palette, icons, shortcuts, or product-specific workflow | Dense Brief and Edit states remain ordered and scannable; selection and keyboard position are understandable | Progressive disclosure replaces desktop density; the primary task remains obvious rather than shrinking the desktop UI |
| Raycast | Immediate, command-driven access and feedback | Fast navigation, searchable recognition, clear shortcuts on desktop, and direct response to commands | A launcher-first information model, macOS styling, or keyboard-only access as the phone interaction | Command palette and quick-switch are discoverable, reversible, focused correctly, and useful with real records | Visible search and navigation provide equivalent access without requiring a physical keyboard or shortcut |
| User aesthetic: `aesthetic/UI.md` | Function determines focus; hierarchy, typography, semantic color, meaningful motion, real state, continuity, and task-driven density | Apply the priorities in the next table as the governing comparison axis | Treating optional Nord or font references as mandatory, or inventing taste from public products | Judge the complete Edit, Brief, and Assay page set against real tasks, states, and whole-site tone | Judge the same page set in narrow touch form, including reflow, disclosure, readability, and continuity |

## ReAssay priorities mapped to full-page criteria

| Priority from `aesthetic/UI.md` | Observable desktop full-page criterion | Observable phone full-page criterion | Evidence required beyond appearance |
|---|---|---|---|
| Function and focus | Edit centers file and traceback work, Brief centers Session work, and Assay centers configuration and experiments; the primary task and next action are evident | The same task is completable without desktop columns or hover; stacking does not hide the primary action | Real task walkthrough, page purpose, heading and landmark structure |
| Hierarchy | Visual order follows task importance; related evidence is proximate; disclosure reveals detail without meaningless cards or borders | Reading order and grouping survive the stack; secondary metadata does not compete with the task | Full-page captures of all three pages plus spacing and grouping inspection |
| Typography | Sans-serif carries prose and controls; monospace and tabular numerals serve IDs, sequences, paths, timestamps, and values | Inputs are at least 16px; long identifiers and messages wrap or have an explicit reveal path | Computed type styles and real long-ID, long-path, and long-message examples |
| Semantic color | Background, surface, text, boundary, accent, and status roles stay consistent across pages; status also uses text or glyphs | Identical meanings survive touch states; color is never the only status or selection cue | Contrast measurements and actual selected, warning, error, blocked, and success states |
| Motion | Motion explains cause, state, or spatial change; reference durations are about 100-150ms micro, 150-200ms panel, and 180-250ms spatial, adjusted to context | Transitions preserve orientation without full-screen flashes or gratuitous movement; reduced motion removes nonessential animation | Transition recording, computed properties and durations, and reduced-motion replay |
| Dynamic emphasis | Passive, Active, Attention, and Critical emphasis follows real events; transient emphasis decays, unresolved issues persist, and user selection retains priority | Attention remains visible after stacking; unrelated active objects do not all highlight together | Event-to-state trace with before/after evidence; no inferred delivery or success |
| Continuity | The same semantics and feedback persist across pages; selection, scroll, expanded state, and URL history preserve work context | Drawers and stacked views return to the invoking control and prior position; the user does not feel moved to another app | Navigation recording, Back/Forward and refresh checks, focus-return evidence |
| Density | Density serves professional work without decorative space; grouping and Compact/Comfortable choices manage complexity where provided | The desktop layout is not squeezed; disclosure and bounded internal scrolling manage complexity | The same real records at laptop and large desktop widths, then at phone width |
| Accessibility | Full keyboard operation, native semantics, clear unobscured focus, AA contrast, reduced motion, and usable 200% zoom apply to every page | Targets are at least 44px, inputs at least 16px, controls have labels, and gestures have keyboard/touch alternatives | Accessibility tree, manual keyboard/focus record, target and input measurements, zoom and reflow checks |

## Hard gates before taste

Record each gate as pass, fail, or not exercised. A fail or missing required evidence blocks aesthetic scoring; not exercised is not a pass.

- No visible or accessible `[object Object]` text.
- No false `SAMPLE` or live claims: mock records are labelled `SAMPLE`; real evidence is traceable to its run; delivery and mutation success are never invented.
- Correct provenance, causal boundaries, immutable history, and Before/After evidence match server-authoritative records.
- No archived mutation controls; undo appears only when the server says the latest finished operation is reversible and not already undone.
- No page-level horizontal overflow on desktop, phone, or desktop at 200% zoom; JSON and other dense evidence may scroll only inside bounded regions.
- Long IDs, paths, messages, errors, and user content remain readable or deliberately revealable without breaking layout.
- Complete keyboard flow works, focus is visible and unobscured, dialogs trap and restore focus, and icon-only controls have accurate names.
- Desktop targets are at least 24px and phone targets are at least 44px.
- Phone inputs use at least 16px text.
- Status, selection, and errors are not communicated by color alone; text and essential UI meet AA contrast.
- No console errors or unexpected failed same-origin requests; credentials are absent from UI and logs, and the client makes no external asset or analytics requests.
- TypeScript is the only hand-written frontend source; `tsc` passes and generated JavaScript matches the source. Missing compiler evidence blocks the gate.
