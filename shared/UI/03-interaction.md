# 03 — Interaction

Two interaction surfaces carry almost everything: the path tree and the card. Get
these right and the rest is arithmetic.

## The path tree

Copy VS Code, exactly. Users already know it; every deviation is a small tax paid
on every session.

- Build a real hierarchy from flat paths (`a/b/c.txt` implies `a` and `a/b`).
- Sort: folders before files, then case-insensitive alphabetical.
- Geometry: 22px rows, 8px indent per depth, a 16px reserved chevron slot on file
  rows so names align.
- Clicking a folder row or its chevron toggles it. Clicking a file row opens it.
- Opening a path auto-expands all its ancestors and scrolls the row into view.
- Focus is **roving**: exactly one row has `tabindex="0"`; arrow keys move focus
  and the tabindex follows.

Keyboard map — this is the contract, not a suggestion:

| Key | On a folder | On a file |
|---|---|---|
| ↑ / ↓ | previous / next visible row | previous / next visible row |
| → | expand; if already expanded, to first child | nothing |
| ← | collapse; if already collapsed, to parent | to parent |
| Enter | toggle | open |
| Space | toggle | open |
| Home / End | first / last visible row | first / last visible row |

Expansion state lives in memory only. It is view state: losing it on reload costs
nothing, so it is not recorded.

## Cards

One template, one command. A card is a form over a single chain write.

| Template | When it appears | What it writes |
|---|---|---|
| `ask` | a decision is missing | the chosen option, or a new requirement |
| `permit` | the caller's rights are in question | the new rights list |
| `run` | something must be executed | an execution plus its acceptance verdict |
| `inspect` | nothing — read-only | nothing |

Rules:

1. **Every enabled action appends exactly one thing** and then re-reads the fold.
   The card shows the new position (e.g. `seq 27`), not a success animation.
2. **A refusal is shown verbatim.** The domain refuses with a reason; the card
   prints that reason. It does not translate a refusal into "Something went wrong".
3. **No optimistic rendering.** After a write, the card re-reads; while it reads,
   the footer shows the pending write, not a guessed result.
4. **Close returns focus** to the element that opened the card.
5. **Esc closes.** Always. In every card.

## Focus and escape

- `Esc` closes the card; it never closes a view or loses a selection.
- Focus returns to the opener, or to the row that replaced it if the opener is
  gone.
- No focus trap: the card is a workspace, not a modal.
- Focus rings are always visible; `:focus-visible` styling is not suppressed
  anywhere in the stylesheet.

## Empty, disabled, blocked

Three different states, three different treatments. Conflating them is how UIs
start lying.

| State | Meaning | Treatment |
|---|---|---|
| Empty | the fold produced nothing | plain sentence: "nothing in the chain" |
| Blocked | the fold produced a blockage, with a reason | a row with a reason + the card that can clear it |
| Disabled | the action is not available yet, for a stated reason | disabled **and** tooltipped with the reason, or removed |

A disabled control with no reason is a bug report waiting to happen.

## Errors

The interface has no vocabulary of its own for failure. If the chain refused, the
denial record's reason is the message. If a command failed, the error string is
the message. Nothing is paraphrased, nothing is softened: a paraphrase is a second
story about what happened.
