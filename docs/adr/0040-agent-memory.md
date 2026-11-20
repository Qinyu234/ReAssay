# ADR-0040 Agent memory: three layers + 4KB records

> **Terminology note (2026-11-16)**: historical wording in the body (e.g. world / 「世界」/「指令」/「记录→视图→操作」) is kept unchanged. Current narration follows the banned-word list and standard-word main column in [../reference-es.md](../detail/reference-es.md) §0; for mechanism truth see [../contract.md](../contract.md).

- Status: accepted (**not implemented yet**; shape only)
- Date: 2026-11-14
- Related: ADR-0019 (event/instruction stream), ADR-0009 (world model), ADR-0039 (decision points into the chain)

## Problem

An agent must "remember" three different kinds of things; mixing them produces "a summary overwrites facts", "retracting a memory retracts the world too", "old memory contradicts the current world":

1. **World**: files, code, products. Must be reversible and diffable.
2. **Events**: who read what when, changed what, why they chose this. Must be append-only and time-travelable.
3. **Working memory**: preferences and conclusions settled in this conversation. Must be cheap, compressible, discardable.

## Three public shapes

Evidence and sources in [`../04c-memory-survey.md`](../archive/04c-memory-survey.md); only three judgments are kept here:

- Compression is only ever "boundary summary" or "truncate at read"; DeepSeek does not compress and errors when too long.
- **No vendor does transactional undo at the API layer**; the only thing close is version history on the ChatGPT consumer side. So "instructions in pairs, invertible" is not replication, it is the differentiator.
- Only Anthropic puts memory on a substrate the caller controls (client files). That supports "memory lives in the world": reversibility is honored by ourselves, not begged from a vendor.

## Decision

### Three layers, each holding one invariant

| Layer | Carrier | Invariant |
|---|---|---|
| L0 world | subtree files | reversible (instructions enter the chain in pairs) |
| L1 chain | Monitor append-only | time-travelable (`plan` decision points already in the chain) |
| L2 working set | product of `context::compile` | discardable: rebuildable from L0+L1 at any time |

**Memory is not a fourth layer; it lives in L0.** Reason: the properties we want (reversible, diffable, greppable, individually retractable) files already have; building another memory API would mean maintaining two semantics over the same data.

### Record format: one memory = one file, ≤4KB

```
memory/<topic>.md
---
id: handoff-protocol
source_seq: 1234      # evidence: the seq on the chain, can jump to the world at that time
updated_seq: 1240
tags: protocol,review
---
body, plain text/Markdown, **a single record must not exceed 4096 bytes**.
```

4KB is not token arithmetic, it is **reviewability**: one memory can be read in a single `cat`, seen whole in a single diff, retracted alone with a single `undo`.
`source_seq` is a hard requirement: a memory without provenance is hearsay.

### Write path: write only at compression boundaries, and write as instructions

```
transcript ──compact──► candidate facts(≤4KB/each) ──► Write instruction ──► chain + world
```

- Compression is the **only** write moment (`session_ops::compact` already exists), avoiding the fragmentation of facts by writing while chatting;
- Facts land as ordinary `Command::write`, naturally invertible: write wrong → `undo`, write duplicate → `rm` (merely invisible);
- Show it to the user once before landing — **memory is a commitment, not a log**.

### Read path: eager cap + on-demand grep

- Eager injection: sorted by `tags`/`updated_seq`, accumulated to the injection budget (default 8KB);
- Everything else is not preloaded, fetched with the existing `grep`/`cat`;
- Conflict detection: if a referenced world path was changed after `updated_seq`, downgrade it to "recorded once, may be stale".

### Forgetting

`rm` only makes invisible, so "forgetting" is naturally recoverable; only `vacuum` truly shortens the recoverable range, and it still goes through five-step dangerous authorization (ADR-0009), adding no semantics.

## Rejected alternatives

- **A standalone memory API / tool**: would create two sets of reversibility semantics alongside FS instructions, and `verify` would have to maintain two worlds.
- **Vector DB first**: no embedding dependency at this stage, grep retrieval suffices; add it when genuinely needed, and it must be a T0b external part.
- **Rewrite the summary in place**: changing in place after compression overwrites history, and time travel to before compression cannot restore the working set of that time. The right way is "new summary = new instruction", with the old summary left in the chain.

## Open

- Is 4KB a **single-record** cap or a **whole-injection-block** cap? This document designs a "single-record cap + separate injection budget"; the two parameters can be configured separately.
- Cross-session sharing: the `memory/` world root is globally visible, `sessions/<id>/` is private; the second layer of permissions can wait until a conflict appears.
