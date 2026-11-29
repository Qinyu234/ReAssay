# Judgment Execution Graph

2026-11-20

The judgment execution graph is the final artifact of the aesthetic layer. Nodes are decisions, edges are executions; decision, tool, and case interleave rather than form a static list.

Carrier: Mermaid is a transitional carrier only — its information ceiling is too low. The final form moves to **n8n**. Artifact language: **English**.

```mermaid
flowchart TD
    input[UI design object] --> scope{Scope check}

    scope -->|UI subtype| core[Core path]
    scope -->|Industrial element| edge[Edge path]
    scope -->|Non-UI| reject[Out of scope]

    core --> bench{Compare against aesthetic bench}
    bench -->|Personal samples| d1[Decision: personal preference]
    bench -->|Bench samples| d2[Decision: bench judgment]

    edge --> d3[Decision: Pacific Rim industrial tradeoff]

    d1 --> t[Tool: execute judgment]
    d2 --> t
    d3 --> t

    t --> rewrite[Rewrite the whole changed unit]
    rewrite --> c[Case: decision landing]
    c --> verify{Verify}
    verify -->|Valid| done[Admit to graph]
    verify -->|Invalid| d1
```

## Structure

- **Entry**: every UI design object passes a scope check; non-UI is rejected — "only the UI design subtype matters".
- **Two paths**: core (UI design) and edge (Pacific Rim industrial elements), the latter a limited addition at most.
- **Two sources**: personal taste and the existing aesthetic bench enter decisions in parallel — "not only mine; the bench is absorbed too".
- **Execution**: a changed unit is rewritten wholesale before it lands as a case; obsolete branches are not preserved.
- **Loop**: a case that fails verification returns to a decision node — the graph is an execution loop, not a one-off judgment.
