# UI canon

Durable notes on building an interface whose only truth is an append-only chain.
Everything here is distilled from a working product (a Rust event-sourcing kernel
plus a Tauri desktop shell), not from a style guide.

The point of keeping it outside the repo's own `docs/` is that this is the part
worth carrying to the next project: the *reasoning* about layout, motion and
interaction survives a rewrite of the code; the code does not.

## How to read this folder

| File | What it answers |
|---|---|
| [01-principles.md](01-principles.md) | What the interface is allowed to believe; what it must never own |
| [02-layout.md](02-layout.md) | Three views, three columns, one card surface |
| [03-interaction.md](03-interaction.md) | Tree semantics, card templates, keyboard map, focus rules |
| [04-visual-language.md](04-visual-language.md) | Palette, type, rhythm, motion — including the photosensitivity rule |
| [05-review-checklist.md](05-review-checklist.md) | Twelve questions before a screen ships |
| [06-platform-notes.md](06-platform-notes.md) | How to look platform facts up, and what may enter the repo |

## Authority order

When two sources disagree, the higher one wins:

1. **The chain.** A screen is a fold over records. If the screen and the fold
   disagree, the screen is wrong.
2. **The requirement tables** (`R##` runtime behaviour, `P##` process rules).
   They are executable: each row names a code site and a witness test, and the
   gate goes red when they drift apart.
3. **This folder.** Design reasoning, layout rules and thresholds that are not
   yet worth a test.
4. **Taste.** Last, and only after the three above.

This folder may restate a requirement in plain language, but never defines one.
A rule that matters belongs in the table, with a test that fails when it is
broken.

## Why the notes exist at all

Three failures kept recurring, and every rule below is scar tissue from one of
them:

- **The interface invented a state.** A "blocked" badge was drawn from the last
  step's position because the chain had no blockage record. That is a second
  truth that silently diverges. Rule: a badge exists only if a fold produces it.
- **A control did nothing.** A `Run script` button sat in a panel whose script
  textarea had already been moved. It looked alive and wrote nothing. Rule: every
  enabled control maps to exactly one command, and every command appends a record.
- **A design note became a preference.** "Pleasant transitions" got faster each
  restyle until a state switch was a jump. Rule: the thresholds that matter to a
  human body are tested, not written down.

## Language

English only. The requirement grammar (`FRETish`) is English, and the requirement
sentences are the specification; mixing languages there costs precision.
