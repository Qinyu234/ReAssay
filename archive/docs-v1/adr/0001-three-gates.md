# ADR-0001 The three review gates are hard gates

Status: accepted

## Context

Continuous change, irreversible drift in provider APIs, growing information entropy in the agent, and capability growth without validation all make "just keep going" more dangerous than stopping to review. The decision points must be fixed in the process, not left to in-the-moment judgement.

## Decision

Adopt three gates:

| Node | Timing | Core question | Output |
|---|---|---|---|
| Requirements review | Before entering scheduling | Is the requirement clear enough to build | Acceptance criteria, priority, scheduling decision |
| Design review | Before development starts | Are the design and interfaces feasible and aligned | Design document, risk list, effort estimate, ADR |
| Delivery review | Before release | Does the result meet the bar and can it be rolled back | Test acceptance conclusion, bug list, rollback plan |

Failing a gate means the next stage is not entered. Design review must leave an ADR.

## Consequences

- Benefit: every change has a clear admission, alignment, and rollback judgement; architecture decisions are traceable.
- Cost: three extra pauses and the associated documents.
- Constraint: a gate cannot leave only an oral conclusion; missing outputs count as not passed.
