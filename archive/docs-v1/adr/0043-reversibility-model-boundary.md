# 0043 Model boundary of reversibility

> **Terminology note (2026-11-16)**: historical wording in the body (e.g. world / 「世界」/「指令」/「记录→视图→操作」) is kept unchanged. Current narration follows the banned-word list and standard-word main column in [../reference-es.md](../detail/reference-es.md) §0; for mechanism truth see [../contract.md](../contract.md).

- Status: accepted
- Date: 2026-11-14
- Related: [`0009`](0009-subtree.md) (world model) · [`0034`](0034-dangerous-operation-auth.md) (five steps) · [`02b`](../detail/02b-t0b-external-tools.md) (T0b admission)

## Problem

The system says "reversibility first". But external tools (`cargo`/`git`/`rustc`) execute arbitrary processes, access the network, and write outside the subtree. The shadow workspace can produce file diffs — can it honor that promise?

## Decision

**Reversibility is a property inside the model, not a property of the command.**

The world models only "(path, bytes) inside the subtree", so reversibility holds only within that scope. Three tiers:

| Side effect | In the model | Disposition |
|---|---|---|
| file writes inside the subtree | yes | merged into `fs.*`, **reversible** |
| writes outside the subtree / clock / environment variables | no | record an `external` event, **declared not guaranteed** |
| process / network | no | deterministically close what can be closed; what cannot goes through the 0034 five steps first |

## Two corollaries

**1. The shadow is observation, not isolation.**
The shadow gives a copy, runs, and diffs out the differences; it cannot constrain the process — the process still writes absolute paths, spawns children, and accesses the network. Claiming "the shadow guarantees reversibility" is wrong. Only the OS can isolate, and the Windows sandbox has been settled as simplified, so that tier does not exist.

**2. The criterion uses structure, not content scanning.**
"Does this crate have `build.rs`", "is this dependency a proc-macro" is definite in vendored source and decidable offline. Scanning the code of `build.rs` is a denylist — the same mistake was already made on [`langrun`](../../src/langrun.rs) (`getattr` can bypass it); do not make it a second time.

## By mechanism

- **git**: `-c core.hooksPath=`, `--no-verify`, `-c protocol.ext.allow=never`. The entry point for external code is declarative and **can be deterministically closed**, so most git commands are file-level.
- **cargo / rustc**: if `build.rs` or a proc-macro appears in the dependency tree, it **cannot be closed** (closing it means no `openssl-sys`, no `serde`). Anything judged this way goes through the [`0034`](0034-dangerous-operation-auth.md) five steps.
- **Network**: closed with `--offline`; `Cargo.lock` must exist inside the world.

## Cost

`serde` is a proc-macro, so most real Rust projects will be judged non-file-level and can only go through five-step authorization by default. This is not a design failure; it is the real price of "reversibility first" in this ecosystem.

**Do not secretly downgrade on the grounds that "most people don't mind anyway".** Downgrading requires amending this ADR.
