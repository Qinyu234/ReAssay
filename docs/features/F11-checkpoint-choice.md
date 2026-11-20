# F11 Checkpoint selection

| 依赖 | 相关 |
|---|---|
| F01 | [`open-questions.md`](../detail/open-questions.md) group G |

## 能力 · Capability

End to end carries probabilities; a human specifies which checkpoints to use for backtest / A/B
(**no "fact collapse" narrative**).

## 可证伪验收 · Falsifiable acceptance

- **Positive**: after a set is chosen, replay / fork anchors only on those points.
- **Negative**: no checkpoint chosen → no comparison conclusion may be given.
- **Positive**: swap the set → the conclusion set differs and is explicable.


需求：[R11](../requirements/features.md)
