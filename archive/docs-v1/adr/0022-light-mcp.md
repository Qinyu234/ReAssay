# ADR-0022 Lightweight MCP: message + intercepting bash state machine

> **Terminology note (2026-11-16)**: historical terms in the body (e.g. world / 「世界」 / 「指令」 / 「记录→视图→操作」) are preserved as-is. Current narration follows the §0 banned-term list and canonical-term column of [../reference-es.md](../detail/reference-es.md); for the actual mechanism see [../contract.md](../contract.md).

> **Amended by [0045](0045-projection-first.md) (2026-11-15)**: MCP once carried five meanings in the repo; it now converges to "MCP = request/tool surface"; the position where post-processing of model returns emits session/instructions uses the existing word `CommandCompiler`. This document's "intercepting bash→reversible FS" is request-surface semantics and remains valid, but must no longer denote the third segment of the triad.
> ADRs are after-the-fact decision records; the body remains as written.

Status: accepted

## Context

Basis: G3, Non-goal 1 / 5, ADR-0018 / 0019. MCP only needs to be lightweight: message + script→SM. User correction: ① **interact with bash syntax, but intercept and implement it yourself** (aligned with the reversible FS / instruction Registry, not a real shell); ② no git; ③ sql/api are not fake verbs of this SM — they go through the External Adapter dialect.

## Decision

1. **MCP = a thin request surface**: `message` lands a block; `run` = script → intercepting SM.
2. **Surface = bash-shaped, semantics = FS graph state machine + instruction substitution** (see [`0028`](0028-fs-graph-sql-subsyntax.md))  
   - Graph: sequential edges + `if [ -e path ]; then` / `else` / `fi` branches.  
   - Restricted leaves→`substitute`→freeze `Command` then `execute` (write path); read leaves do not enter the instruction stream.  
   - **Intercept rejections**: pipes, command substitution, `&&`/`||`, multi-statement `;`, real-shell escapes; **does not** exec the host shell.  
   - `git` / arbitrary `api` are not verbs of this SM; `sql` = **another sub-syntax** entrance (0027/0028), not an FS leaf.
3. **Capability**: `fs` opens the graph SM; `sql` opens the sub-syntax (pre-registered databases); HTTP remains an Adapter.
4. No orchestration/HITL/plugin marketplace; no heavy `rmcp`.  
5. **Model complete is isomorphic to MCP**: executable lines = the FS graph surface or `sql …` sub-syntax; starting another `/reassay` dialect is forbidden.  
6. **`data/fs/tools/{base,append}/*.json`**: MCP Tool shape; append overrides base entries with the same name; after `x-reassay.bash` substitution they enter the same dispatch (FS graph or sql sub-syntax).

## Consequences

- Benefit: still a familiar bash shape for models and people; world changes are reversible and verifiable; tool descriptions can align with MCP clients.  
- Cost: covers only an allowlisted subset; full bash is never promised.
