# F14 Faithful A/A baseline

| 依赖 | 相关 |
|---|---|
| F12、F13 | [`0017`](../adr/0017-ab-target.md) |

## 能力 · Capability

Before every comparison, run one intervention-free empty replay and publish the faithfulness score.

## 可证伪验收 · Falsifiable acceptance

- **Positive**: A/A 100% → the comparison may reach a conclusion.
- **Negative**: A/A not 100% → this comparison is void and produces no difference conclusion at all.


需求：[R14](../requirements/features.md)
