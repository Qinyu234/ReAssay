# F20 Requirement ledger

| 依赖 | 相关 |
|---|---|
| F01、F05 | [`requirements/README.md`](../requirements/README.md)、[`research/fret-pipeline.md`](../research/fret-pipeline.md) |

## 能力 · Capability

The requirement set and its verdict enter the chain as `decision` events: `requirement/1` records the
set's digest, its row count, and the ID list;
`requirement-check/1` records the per-item result of one verdict (pass / fail / skip with the
corresponding IDs). Neither of them touches the world.

`req status` reads only from the chain and answers three things: **whether it was recorded** (is there
a `requirement/1`), **whether it is this version** (compare the digest with the current requirement
table), and **whether it passed** (is there a check with the same digest afterwards, with fail=0 and
skip=0).

The only basis for judging "this software has been verified by requirements" is the chain: not what
some session said, but a check record with the same digest, no fail and no skip that follows the
requirement record. **skip does not count as a pass** — a requirement that never fired was simply
never verified.

The ledger's self-check (R20) does not enter the ledger itself: what it judges is this ledger, and
writing itself into its own record would amount to "a record saying it failed". R20 only requires
"there is a record, the digest is the same, there is no fail"; `skip` (not triggered this time) is
not a violation, but it is not a pass either — coverage is reported by `req status` as `passed=n/m`
with the uncovered IDs listed.

## 可证伪验收 · Falsifiable acceptance

- **Positive ①**: after `req record` the chain gains a `requirement/1` whose digest matches the current requirement table.
- **Negative ②**: record the requirements but not the check → `req status` reports unchecked, and R20 is red (there is a record, but no check with the same digest).
- **Negative ③**: the check contains a skip or a fail → it does not count as a pass (`passing=false`, and the offending items are listed).
- **Negative ④**: change the requirement table and query again → the old check's digest no longer matches, `stale=true`, and a re-check is required.
- **Positive ⑤**: after `req check --record`, `req status` reports a pass; repeated checks with the same digest take the last one as authoritative.

## Open

The requirement table itself still lives in documentation (`docs/requirements/features.md`, pulled
into the binary at compile time via `include_str!`) and has not been made a writable object on the
chain; `req add` is not implemented, so adding a requirement still means editing the document and
recompiling.


需求：[R20](../requirements/features.md)
