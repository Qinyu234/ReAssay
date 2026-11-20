# Feedback spec

The form you fill while using the app. One block = one item; the fields exist so an item can be
turned into a requirement row and a witness without a second conversation. Do not write prose around
the block — the block is the whole report.

```
id:          (leave blank; the kernel assigns R## / W##)
date:
build:       channel / stage / commit     # three fields from dist/alpha/manifest.json
did:         the smallest reproduction — exact clicks, or the commands in order
expected:    one sentence: what should have happened
actual:      paste verbatim output, error text, or the state you saw; screenshots allowed
class:       defect | decision | freeze
promise:     none | pre-alpha | alpha | beta | rc
reproduce:   always | flaky (n of m) | once
data:        none | world lost | chain != disk | verify red
blocking:    unusable | annoying | idea
```

`?` is a valid answer. `?` becomes a question back to you; it never becomes my guess.

## The promise field decides the class

A stage name is a promise, not a feature count ([`desktop/README.md`](../../desktop/README.md)). The
promise field is what separates a defect from a wish:

| promise | A defect is | Not a defect |
|---|---|---|
| `none` | — (nothing is promised yet) | everything: write it as `decision` or `freeze` |
| `pre-alpha` | it does not start, cannot write the chain, or `verify` disagrees with the disk | rough edges, missing features |
| `alpha` | the sandbox world cannot be reset or is silently kept | losing data across launches is expected |
| `beta` | accounts or chains do not survive a restart or an in-place update | new features |
| `rc` | a new event kind appears, or an older build reads a newer chain without refusing | cosmetics |

`promise: none` + `class: defect` is contradictory: with no promise, nothing can be violated.

## What happens to each class

| class | Lane | Output |
|---|---|---|
| `defect` | reproduce, then write the red witness **before** touching the code | one `[R##]` row + one test that fails on the current build; fix; gate |
| `decision` | I bring two shapes with cost and reversibility, you pick | an ADR, or a `[P##]` row if it is a process rule |
| `freeze` | registered, not built | a `W##` entry in [`open-questions`](open-questions.md) with the condition that would unfreeze it |

An item that changes the event vocabulary is never `defect`-shaped: adding a `StoredEvent` variant is
a compatibility event (`rc` forbids it, `beta` allows it only with a migration witness). Say so in
`actual` if the item implies a new instruction kind.

## Field → artifact

| Field | Becomes |
|---|---|
| `did` / `expected` / `actual` | the `[R##]` sentence: `When <did>, the <component> shall <expected>` |
| `promise` | the requirement's component and its severity; `none` forces `decision`/`freeze` |
| `reproduce` | the witness: `always` → a test; `flaky`/`once` → investigation first |
| `data` | which acceptance criterion the witness asserts (`verify`, replay, restart) |
| `blocking` | ordering only — it never changes the class |

## Example (a real one, closed as R30 / F30)

```
id:
date:        2026-11-19
build:       alpha / pre-alpha / c3ae08c
did:         write a.txt (hello) -> undo 1 -> write a.txt (again) -> list
expected:    a.txt is visible, read returns "again", verify matched
actual:      list prints nothing; read says "path is not visible"; verify matched=false
class:       defect
promise:     none
reproduce:   always
data:        chain != disk
blocking:    unusable
```

That is the whole report; it was enough to write `green_write_after_undo_makes_the_path_visible_again`
first, then fix `write_bytes` to clear the hidden marker.

## Shapes that are rejected

- "optimise it", "make it faster", "clean this up" without a reproduction: no sentence can be
  formalised from it, so it lands in `freeze` until it has a `did`.
- A fix proposal inside `actual`: `actual` is observation only. The proposal belongs in `decision`.
- Several items in one block: split them. One block, one `[R##]`.
- A screenshot with no `did`: the picture shows the state, not the path to it.

## PR shape

An accepted item is a PR with this skeleton, also in
[`.github/pull_request_template.md`](../../.github/pull_request_template.md):

```
## Requirement
When <did>, the <component> shall <expected>.        # the R row, verbatim

## Change
the smallest touch; files and why nothing smaller works

## Witness
test: <name> in <file>     — red before, green after (paste the red line on main)
```

The template also asks for the event-kind and chain-compatibility answer, because those decide
whether the change can land in `beta`/`rc` at all.
