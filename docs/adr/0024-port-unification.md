# ADR-0024 Attachment classification (four kinds / Port)

Status: rejected

## Context

Basis: G2 / G3, Non-goal 5. An intuition once proposed four registered entity kinds (middleware / listener / sender / two-stream entity), or compressing them into Port; the alternative was to copy the existing `Monitor`+`Registry`+`Caps`+three blocks.

## Decision

**Do not adopt** the four kinds or Port as the kernel registration axis. The essence has been ruled to be the **Equivalence / Permission / Ordering / Verification** of the append-only log ([`0025-append-only-log-epov.md`](0025-append-only-log-epov.md)). Continue using the existing stream and capability gates; the product's three blocks remain modules/sidecars, not a new entity kind.

## Consequences

- Avoids redundant layering; the discussion material is preserved in this document's history.
