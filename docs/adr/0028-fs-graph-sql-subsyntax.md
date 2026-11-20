# ADR-0028 FS graph SM (instruction substitution) and SQL sub-syntax

> **Terminology note (2026-11-16)**: historical terms in the body (e.g. world / 「世界」 / 「指令」 / 「记录→视图→操作」) are preserved as-is. Current narration follows the §0 banned-term list and canonical-term column of [../reference-es.md](../detail/reference-es.md); for the actual mechanism see [../contract.md](../contract.md).

Status: accepted

## Context

G3, [`0019`](0019-event-instruction-stream.md), [`0022`](0022-light-mcp.md), [`0027`](0027-sql-event-log-profile.md). The user ruled the **division of syntax**: ① SQL instructions = a **sub-syntax** (allowlisted statement shapes); ② FS instructions = a **graph-type state machine** + **restricted instruction execution**, the latter implemented as **instruction substitution** (surface step → frozen `Command` forward/inverse pair), not a real shell and not another runtime.

## Decision

1. **Two dialects entering the model (dispatchable within the same script, semantics not mixed)**  
   - **SQL sub-syntax**: `sql_subset`; only generates/validates revertible SQL; attaches to a pre-registered database (sqlite/pgsql) for execution.  
   - **FS graph SM**: nodes = restricted leaves + `if/else/fi` branches; edges = sequential and conditional. Parsing yields a graph (the current implementation is a nested `Step` tree, equivalent to an expandable graph).
2. **FS restricted leaves**: write/read/list and reversible extensions (`echo>`/`>>`/`cat`/`rm`/`cp`/`mv`/`ls`/`touch`/`edit`/`insert`/`restore`); **read-only** `grep` / `glob`. Rejects pipes, substitution, `&&`/`||`, real shell.  
   **History / log**: essentially **assembling SQL on the spot** against `log_record` (DQL; see [`0027`](0027-sql-event-log-profile.md)), with no preset query scenarios. When SQL is not attached, jsonl may have a thin `logq` fallback; business scenarios such as `for timeline { grep/glob }` are written once they become explicit.
3. **Instruction substitution (the only implementation of the FS write path)**: every FS leaf that **changes the world** `substitute` → one `Command`; then `Engine::execute` registers `forward`+`inverse`. Read/search leaves are not substituted into instructions. Modifying the subtree directly, bypassing substitution, is forbidden.
4. **Non-FS**: `rustc`/`./NAME` still bypass through Cap::Rust; `sql` goes through the SQL sub-syntax and **does not** go via FS instruction substitution.
5. **Supersedes 0022**: the surface can still look like bash; semantics are pinned to this item's "graph SM + instruction substitution". 0022's "sql is always rejected as an SM verb" is changed by 0027/this item to "sql = another sub-syntax entrance".

## Consequences

- Benefit: the syntax boundary is clear; FS rollback = instruction stream; SQL rollback = sub-syntax inverse.  
- Cost: FS never promises general bash; SQL never enters the FS graph as ordinary leaf semantics.
