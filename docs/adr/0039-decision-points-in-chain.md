# ADR-0039 Decision points into the chain: script → plan table

> **Terminology note (2026-11-16)**: historical wording in the body (e.g. world / 「世界」/「指令」/「记录→视图→操作」) is kept unchanged. Current narration follows the banned-word list and standard-word main column in [../reference-es.md](../detail/reference-es.md) §0; for mechanism truth see [../contract.md](../contract.md).

- Status: accepted
- Date: 2026-11-13
- Related: ADR-0016 (line-by-line execution), ADR-0028 (instruction substitution), ADR-0009 (world model)

## Problem

Write instructions are frozen into a `Command` at `Engine::execute` and enter the chain in pairs (forward/inverse), so **the replay chain is deterministic**. But **decisions** in a script are not persisted:

- whether `if` took `then` or `else`;
- which lines `sed -i` matched (the matches enter the chain as `Edit`, but "why these lines" is unrecorded);
- how many `grep` matched, what `cat` read.

These previously only went into `RunReport.log` — returned to the caller, printed and dropped. So **replaying a script** is nondeterministic: run the same script at another moment, and `if` may take the other branch, `grep` may hit a different set.

Time-travel correctness depends on "replay does not re-evaluate", not on "replay produces the same result as far as possible".

## Decision

A script is first compiled into a **plan**; decisions are pinned at first execution and enter the same chain as `decision`-class events.

One plan record:

```
kind = event, contract = plan/1
payload = header\t{plan_id}\t{step_count}\t{world_sha}
        | step\t{ordinal}\t{path}\t{verb}\t{argv}\t{world_before}\t{decision}\t{effects}
```

- `plan_id` = first 16 chars of the script sha256.
- `path` = nested location (`1.0` = step 0 of the then body of step 1), not a source line number — source line numbers are not kept after parsing.
- `world_before` = content hash of the world **before** execution (recorded only for read-only/branch/`sed`; write steps do not need it).
- `decision` = `if=then` / `if=else` / `sed=lines:1,3` / `grep=hits:2` / `denied@{seq}` / `-`.
- `effects` = **all** chain seqs produced by this step (`sed Nc` expands into several in one step).
- `world_sha` = world hash before execution; `applicable()` uses it to decide whether the plan still fits the current world.

Two phases:

1. `plan::compile(script)`: pure syntax, does not touch the world, does not write the chain. `plan <script>` shows the table.
2. At execution `machine::run_planned` collects decisions, `plan::record_step` enters them one by one.

Time travel: `plan::world_at(plan, k)` takes the last seq of step k's `effects` and rebuilds the world with `monitor::reconstruct_world_through` — **look up the table, do not re-run the script**.

## Cost

- Each decision step takes a world snapshot before executing to compute the hash, cost O(world). This is the price paid for provability; charged only for read-only/branch/`sed`, not for write steps.
- `world_before` is **recorded only, not checked**; `applicable()` compares the starting world against the header's `world_sha`, and `plan-of` prints `applicable`. Still missing: the replay entry refusing an expired plan instead of silently continuing with the new world.
- A plan is the record of "one execution", not a reusable program: when the world changes it expires.

## Rejected alternatives

- **Add a `decision` field to every instruction**: an instruction is a (forward, inverse) semantic unit; mixing in "why this was chosen" would make admit/inverse validation carry irrelevant information.
- **A separate plan file (json)**: separating it from the chain produces inconsistency — "chain present, plan lost" or the reverse; the single append-only chain is the only place that guarantees the two stay in sync.
- **Re-evaluate at replay and then check consistency**: that amounts to requiring reproducible evaluation, which is exactly the assumption to avoid.

## Amendment (2026-11-14): it does not "guarantee deterministic replay"

The first draft said "without recording decisions you cannot replay a script deterministically". **That sentence is wrong**, withdrawn.

Our conditionals are only `[ -e ]`/`[ -f ]`, pure functions of the world; and the world at instruction k can be rebuilt from the chain. So **branches were reproducible all along**; `if=then` is not necessary for time travel. Same for `sed` matches and `grep` hits.

It originally had two reasons; now only one remains:

1. ~~products do not enter the chain~~: **no longer holds**. Products of `rustc` and external tools are merged through the shadow into `fs.*` and enter the chain, so at replay `if [ -e m ]` sees the right world.
2. Semantic drift. Logs must still be readable six months later, and the inverse of `sed Nd` changed twice within a week. Relying on "recompute yesterday's script with today's code" ties the interpretability of old logs to the current implementation.

So this ADR narrows to two things:

- **Index** (hard requirement): `ordinal/path → effects`. Time travel locates atomic instruction seqs, and `if` occupies no seq, so "go back to step 3" is ambiguous without this mapping.
- **Forensics** (optional): `world_before`/`decision` are the backup for "still explain why when the world cannot be rebuilt".

**Known defect**: `world_before` uses `workspace.snapshot()` (disk basis) while `world_at` returns the chain-rebuilt world; when files exist outside the log the two are different domains and cannot be compared directly. Fix one of two ways: hash by the chain, or pin the basis in the docs.
