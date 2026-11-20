# F04 Bounded observation in the chain

| 依赖 | 相关 |
|---|---|
| F01 | [`0047`](../adr/0047-equivalence-and-observation.md) |

## 能力 · Capability

Reads / external observations record only a digest; they do not enter protected content and do not
constitute truth.

## 可证伪验收 · Falsifiable acceptance

- **Positive**: an observation action does not change protected content.
- **Positive**: replay can consume the same observation without re-running the external side effect.

## Boundary

Acceptance status for the digest-only observation is tracked in
[`features-modules.md`](../detail/features-modules.md) §5.1.


需求：[R04](../requirements/features.md)
