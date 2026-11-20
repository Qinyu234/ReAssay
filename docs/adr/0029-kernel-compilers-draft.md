# ADR-0029 Kernel and the pipeline's three compilers (draft)

> **Terminology note (2026-11-16)**: historical terms in the body (e.g. world / 「世界」 / 「指令」 / 「记录→视图→操作」) are preserved as-is. Current narration follows the §0 banned-term list and canonical-term column of [../reference-es.md](../detail/reference-es.md); for the actual mechanism see [../contract.md](../contract.md).

Status: accepted

## Context

G1–G4; [`0025`](0025-append-only-log-epov.md), [`0026`](0026-v1-modules.md), [`0027`](0027-sql-event-log-profile.md), [`0028`](0028-fs-graph-sql-subsyntax.md). User rulings: ① the repo is laid out as **`src/` + `data/`**; ② **entity primitives = FS, SQL**; ③ **Agent framework = pre-built entity**; ④ communication is **managed uniformly by the kernel**, with **timetravel and authorization at the same level**.

**Disambiguation**: the "three compilers" in this draft = the **pipeline** context · model · command (product surface 0018). **≠** the **language** `compiler.{rust,go,py,ts}` pre-substitution of [`0033`](0033-kernel-zones-registry.md). Terminology see [`../01-prd.md`](../detail/01-prd.md).

## Decision (draft pipeline)

```
context compiler ──(information-equivalent message blocks)──► model server
                                                                    │ assemble full text → inference → result
                      ┌─────────────────────────────────────────────┴─────────────────┐
                      ▼                                                               ▼
                write log (DB/jsonl)                                    command compiler
                      │                                      parse → shapes allowed per entity
                      └───────────► kernel communication ◄────────────────────────────┘
                                    authorization · timetravel · into world
```

1. **Context compiler**: uses message for sending, information-equivalent. Draft: `context` / `message` / `complete`.  
2. **Model server**: assembles the full text, infers. Draft: `crates/reassay-model`.  
3. **Result double fork**: ① write into the log; ② → command compiler.  
4. **Command compiler**: compiles into shapes allowed by registered entities — FS / SQL. Draft: `machine` / `sql_subset` / `instruction`.  
5. **Kernel**: promotion see [`0030`](0030-kernel-meta-registry.md). Placement: `src/kernel/` + `engine`/`monitor`.  
6. **Entity**: primitives = FS+SQL; Agent framework = pre-built (0018); ≠ the two-arm script surface.  
7. **Layout**: `src/`+`crates/` = code; `data/` = world assets; `docs/` = decisions; `user/` ignored.

## Non-goals (this draft)

A second kernel; a multi-entity plugin marketplace; DDL/DCL rewound by default.

## Consequences

- Benefit: the pipeline is explainable; terminology is separated from 0033's language compiler.  
- Cost: a fully mandatory Bus is still a goal (0030 current state); not all module names have been renamed.  
- 2026-11-12 review: accepted as a **pipeline map** (not proof of implementation completion); language pre-substitution is governed by 0033.
