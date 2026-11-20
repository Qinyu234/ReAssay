# ADR-0050 The surface shrinks: `sed -i` is the only line editor

Status: accepted
Date: 2026-11-19

## Context

The script surface had grown three verbs that each looked independent:

- `edit PATH FROM[-TO] TEXT` — replace a line range;
- `insert PATH AFTER TEXT` — insert one line;
- `truncate -s N PATH` — keep the first N bytes.

Reading the instruction layer settled what they actually are. `edit` and `insert`
were not new mechanisms: [`substitute_fs`](../../src/machine.rs) turned them into
`fs.sed_subst` / `fs.sed_insert` — the *same* instructions `sed -i` produces, with
the same line-scoped inverse. `src/sedscript.rs` already said so in its own
header. What they really covered was a gap in the `sed` subset, not a gap in the
engine.

`truncate` was different: it writes the whole file from the prior image, so its
inverse costs the entire file, and its purpose — make a file shorter — is
already reachable line-wise (`sed -i Nd`) or by rewriting.

## Decision

1. **Delete `edit` and `insert`.** Extend the `sed` subset with range addresses
   instead: `N,Mc` (replace a span, one instruction) and `N,Md` (delete a span,
   one instruction). `edit P 2-3 x` becomes `sed -i 2,3c x P`; `insert P 1 x`
   becomes `sed -i 1a x P`.
2. **Delete `truncate`.** Shrinking a file is `sed -i Nd` or a rewrite; there is
   no verb whose inverse is the whole prior image and no cheaper expression of
   the same intent.
3. **A text command owns the rest of its `-e`.** `2c x = 1;` replaces the line
   with `x = 1;` — the `;` is text, not a command separator. Chaining another
   command after a `c`/`a`/`i` uses `-e`.
4. Unknown verbs still fall to `Unsupported`, which the entry refuses with a
   `denial`. Deleting a verb must not turn a refusal into a silent no-op.

## Consequences

- One line-editing entry, one instruction family (`fs.sed_subst` /
  `fs.sed_insert` / `fs.sed_delete`), one inverse story.
- The command table (`docs/data/commands.json`) loses three rows and gains
  `sed -i c` / `sed -i d`; the parser-vs-docs check keeps them honest.
- Range replacement no longer has a "one verb, one instruction" spelling for
  more than a contiguous span; that was never the case anyway.
- Anything that still wants a whole-file rewrite uses a redirect, whose cost was
  already the whole file — no surprise there.

The witness is
[`green_line_edits_go_through_sed_only`](../../src/machine.rs): the three verbs
no longer parse into steps, and `sed -i 2,3c X` still yields one instruction
carrying `from=2,to=3`.
