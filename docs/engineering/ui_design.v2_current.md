# UI Design v2: User-Directed Current

Version label: **v2 user-directed current**. Canonical source: `docs/engineering/ui_design_canonical.md`. Baseline: `docs/engineering/ui_design.v1_pinned.md`.

## Current rebuild

- Concrete, browser-viewable, interactive UI in `app/`; mock mode at `http://localhost:5173`.
- Rebuilt from scratch; not copying existing app styles; fresh CSS. Rounded corners. Concise readable surfaces. No games.
- Non-interface app code removed; interface contracts preserved (see `app/src/gateway/`).
- Pinned information architecture preserved: IDE/Read, Agent/Session, Workflow/Experiment; shared bottom time scrubber; secondary `/tree`; routes `/w/files`, `/s/:id`, `/workflow`, `/experiment`, `/tree`, `/approvals`.
- No Chinese repo-wide except `README_zh.md` (not created); no `docs/traceability.md` changes.
- No flash/glare added. No anti-flash requirement created; existing anti-flash wording in protected v1 docs is not removed here.

## Conflicts and precedence

- v1 pinned tokens/styles vs v2 "do not copy existing app styles": preserve pinned IA + pinned tokens in v1 docs; rebuilt app uses fresh styling. No pinned token silently changed. v1 and v2 both preserved.
- v1 anti-flash invariants vs instruction "no anti-flash requirement unless found in current repo; do not add flash/glare": anti-flash exists in current repo (v1); nothing added; no fake reference created.
- v1 protected pre-existing modified docs vs v2 rebuild: protected files are not edited or overwritten; v2 recorded here.
