# Per-Language Verification Toolkit (design ruling)

Updated 2026-11-16. Authoritative cross-references: [`decision-plan-build-reuse.md`](decision-plan-build-reuse.md), [`04b-evidence-and-gates.md`](04b-evidence-and-gates.md), [`adr/0033-kernel-zones-registry.md`](../adr/0033-kernel-zones-registry.md), [`features.md`](features.md) F08 / F15, [`open-questions.md`](open-questions.md) groups G / I.

## In one sentence

In five-language development **what matters most is building the verification tools**: there are **common means**, and there must also be **per-language, individually adapted** means. Fixtures see [`../../fixtures/lang-tasks/`](../../fixtures/lang-tasks/) (5×2); this document defines the verification layer, and **does not** pre-emptively implement the F15 wire, **does not** do mixed C ABI.

## Two layers

| Layer | What it is | What it is not |
|---|---|---|
| **Common** | mut + fuzz + CRAP / coverage ordering; formal-methods direction; bit-level; staging contextualisation; lint discipline; registration-script precompilation that pulls effects into FS / SQL; **the most basic checkpoint = performance** (isomorphic with the chain / projection mechanism) | a second test runtime; a unified cross-language SDK |
| **Per-language adaptation** | each language's own runner / assertion shell / prohibition table (one each for Py / Go / TS / Rust / Java) | forcing Java's sweet-spot OOP demonstration into a "no inheritance" boilerplate |

**Tension (already stated)**: Java **sweet spot** = OOP / old-style hierarchy (demonstrating inheritance is allowed); the **verification / registration-script / agent-tool** side may apply a stricter lint (including a ban on inheritance). Two sets of objects, no cross-penalty.

## Common means → BUILD / REUSE

| Means | Ruling | In-repo landing / what is borrowed | Not done |
|---|---|---|---|
| **Mutation** | **REUSE (host)**; per-language **BUILD adaptation (deferred)** | `scripts/mutate.ps1`, `scripts/mutants.ps1` (cargo-mutants); [`04b`](04b-evidence-and-gates.md) §22 | no separate cross-language mutation framework as truth |
| **Fuzz** | **REUSE (host)**; per-language **deferred** | in-repo LCG / `fuzz_*` ([`0042`](../adr/0042-ordering-module-reuse.md) rejects proptest); `tests/property.rs` | no unbounded external fuzzer product |
| **Coverage / CRAP** | **REUSE (host ordering gate)** | `scripts/crap.ps1` + `cargo llvm-cov`; line threshold / CRAP failure conditions see 04b | CI does not wrongly kill "deliberately uncovered branches"; coverage is not treated as a per-language progress chart |
| **Formal methods** | **direction / not scheduled** | [`research/cnl-and-formal-methods.md`](../research/cnl-and-formal-methods.md); open-questions **I / A / G** | do not enter the mechanism layer as a second truth; do not quietly dissolve G1 |
| **Bit-level** | **REUSE comparison domain** | `(path, bytes)` byte by byte; `trial` / `verify` / projection `contents` | no separate "approximately equal" |
| **Staging contextualisation** | **REUSE concept**; the implementation already has a shadow | YoloFS **narrative** ([`0032`](../adr/0032-reuse-boundaries-yolofs-wal-snapshot-sandbox.md)); T0b shadow → diff → `fs.*` | no YoloFS kernel; staging ≠ a second world |
| **Lint discipline** | **BUILD rule table (design)**; executor **per-language adaptation deferred** | see the next section; constrain **registration scripts / agent / verification fixtures** first | no blanket ban on inheritance for the sweet-spot OOP demonstration before a ruling |
| **Registration-script precompilation** | **REUSE direction + fill in STOP / gaps** | [`0033`](../adr/0033-kernel-zones-registry.md) compiler pre-substitution; F08 `admit_compiled`; T0b effects re-expressed into protection | arbitrary shell; side effects outside protection counted as success; **does not pretend** pre-substitution already covers every registered script |
| **Checkpoint (most basic = performance)** | **REUSE, same mechanism**; F15 **wire STOP** | performance / reproducible load ↔ `verify` / instruction-level replay / ideal τ (04b §23); checkpoint **existence** is still F15, and group G is not closed so no work starts | do not secretly encode G1–G5; do not use wall clock as fork truth |

## General lint rules (design, registration / verification / agent side)

Practicality first; **discipline first, automatic gate later** (before the gate is ruled, documentation + fixture self-discipline only).

| Rule | Intent |
|---|---|
| Comments can be deleted entirely | behaviour is defined by code and the chain; comments are not a contract |
| One feature per file (may be stricter: one responsibility per function) | aligns with feature index granularity; lowers CRAP |
| No deep hierarchies / inheritance (verification-script side) | lowers coupling, helps mutation and formalisation; **does not** cover the Java sweet demo |
| (candidate, not ruled) no implicit globals, no bare `eval` | same direction as F08 "effects must be expressible as registered primitives" |

Unruled items (not implemented, not penalised): whether the rules go into CI, per-language parser choice, whether they merge with group I CNL.

## Registration scripts: precompilation and the protection domain

Must watch:

1. **Precompilation / pre-substitution**: fold language-side "operations that look like FS / SQL" into protected primitives (or explicit External events); the effect scope **all** enters `(path,bytes)` / the SQL subset, or denial / observation — same criterion as F08 / T0b.  
2. **Capabilities outside the registry**: reject at the entrance (compile failure or capability gate), not silently.  
3. **The whole script inside the protection domain**: isomorphic with F15's third clause; **git ignore rules ≠ the F15 registration gate** ([`contract-protection.md`](contract-protection.md) §2).  
4. **Current state**: the host Rust surface + T0b shadow merge is partly delivered; the **complete "source → pre-substitution" compiler adapter for each of the five languages** still follows the 0033 narrative, and **this cut does not expand the implementation**.

## Checkpoints and performance

The user's framing: **the most basic checkpoint is actually a performance test, and it is almost identical to this repo's mechanism.**

Reading:

- Comparison / replay / projection are already "same input → same protected contents / same verify" — performance load is a **time and resource observation** on top of that, and observations entering the chain must be bounded (F04); **must not** use wall clock to manufacture a second truth.  
- "Whether the checkpoint set exists as declared" is still **F15**; whether performance can be the **default checkpoint kind** = **open** (close to G2 granularity), and **no** work starts before group G closes.

## Relation to 5×2

| Task | Role of the verification toolkit |
|---|---|
| sweet | the sweet spot just needs to run; verification means are optionally mountable |
| agent | **must** be watchable by the common means (at minimum: ciphertext rejected, effects into protection, replayable) |
| mixed / C ABI | **deferred** |

## This round's delivery / stand-down

**Delivery**: this document + the decision-plan ruling-table rows; host mut / fuzz / CRAP **continue as REUSE**; acl ciphertext names already exist.  
**Stand-down**: per-language lint executors, productising per-language mut / fuzz, completing precompilation for the five languages, the F15 / performance checkpoint wire, formal-methods toolchain selection.
