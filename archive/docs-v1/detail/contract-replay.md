# Kernel contract · Backtest and record shape

Updated 2026-11-16. Split out of [`../contract.md`](../contract.md) §3–§5; **the mechanism truth still enters through the contract index**. This document is not a decision and does not schedule. Open items in [`open-questions.md`](open-questions.md), terms in [`reference-es.md`](reference-es.md) §0.

## 1. Backtest unit and replay

Source: [`../adr/0048-command-level-replay.md`](../adr/0048-command-level-replay.md) §1.

The repo's backtest unit is the **stored event** (the code type name is `StoredEvent`—≠ standard Command). `apply(e, S)` / `apply(inverse(e), S)` run backward along the chain prefix to the fork point, then forward along the other arm; **the program is not re-executed**. The comparison domain is still the **`(path, bytes)` snapshot first difference** of `trial::first_difference` (ADR-0017), and the three prohibitions are unchanged. Changing configuration = changing the event sequence itself, so the other arm's sequence must be referenceable as an object on the chain (see [`open-questions.md`](open-questions.md)).

The program-level backtest analysis of [`../adr/0047-equivalence-and-observation.md`](../adr/0047-equivalence-and-observation.md) is limited by that document's top reading to "a path this repo does not take".

## 2. Record shape: a before/after fragment snapshot per step

Source: ADR-0048 §2.

Each stored event on the chain persists a `(forward, inverse)` pair: `src/engine.rs:253` first computes `inverse(&self.workspace)` on the spot, `:265-267` `monitor.instruction(…)` persists it via `encode_pair`, and `undo` at `:373-381` uses `decode_pair` to take the inverse and `execute` it. The value of `inverse` encodes the **old bytes**, and forward carries the new bytes. The essence is a **before/after fragment snapshot per step**, not the full protected tree; the full materialization of `checkpoint::save` is disposable.

**The waste is the price of self-sufficiency**: event-level replay does not depend on cargo / cwd / network. No incremental/dedup is done currently; the code type `trial::PathBytes` (`BTreeMap<String, Vec<u8>>`) = a **`(path, bytes)` snapshot** (see `reference-es.md` §0).

`undo` is **append compensation**, not history truncation.

**Current state**: `inverse(&self, workspace)` reads the pre-image from the **current real disk**, not from a `fold(tip)`-derived snapshot; when the disk has been changed out-of-band, the pre-image may disagree with the chain. The fix once imagined = an append-time tip/disk consistency assertion. **User ruling (2026-11-16)**: disk modification trusts **OS kernel interception**; this repo **does not** do a tip/disk consistency assertion, nor treats it as an architecture gap (`open-questions.md` B2 **STOP**; [`../decision-plan-build-reuse.md`](decision-plan-build-reuse.md)).

## 3. Collapse atomization

Source: ADR-0048 §3.

Nondeterminism (model output, external tools, human decisions) **lands as one fact in one step**: (path, bytes) bytes, deterministic, with F/B; everything afterwards is treated as a deterministic event. In-repo evidence `src/complete.rs:114-131`: two `engine.event` calls record only `user_bytes=N` / `assistant_bytes=N` + `permission_id` (no content); `:137 message::append_block(..., Role::Assistant, assistant)` writes the full collapsed text into the dialogue file = (path, bytes) bytes; `:133 apply_assistant` compiles into a script of deterministic instructions.

- Events = surface layer: still append (ADR-0046 "record everything" is not broken), do not enter `fold` / comparison domain / decision domain, and do not carry the reproducibility contract.
- Concurrency = surface layer: only the `seq` total order is kept (append order = execution order).
- "Enough to replay" needs only the collapse result; "enough to explain/attribute" needs prompt/context hash, model id, parameters, seed — an on-demand B→A transfer that does not force fields onto every record (P6).

**A/B hard criterion**: once the collapse result lands on the chain it cannot be resampled. The two arms must share the same assistant fact to be comparable; resampling separately = two random sources, and the difference mixes in lottery noise ⇒ `incomparable`. **The fork point must be after the collapse fact**. Every new nondeterministic interaction must be sealed again; it is not one global step. The collapse fact has no inverse and needs none (ADR-0047's `denial` / `irreversible` are both absorbed).

One known timing inversion (does not affect replay, affects attribution): `complete.rs:133` executes the script first, and only `:135-137` persists the dialogue text; when script execution fails and returns early via `?`, the assistant's full text does not land at all, leaving only `assistant_bytes=N`.
