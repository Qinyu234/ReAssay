# F16 Edit

| 依赖 | 相关 |
|---|---|
| F06、F08 | [`views.md`](../views.md)、[`0046`](../adr/0046-three-views.md) |

## 能力 · Capability

Immersive production; Marginalia-style two columns + logical-line anchoring; night colours; **the
only regular entry point that writes protected content**. This page describes the Edit view; the
`edit` command verb was deleted ([`0050`](../adr/0050-sed-only-line-edits.md)) and is not a surface
this view relies on.

## 可证伪验收 · Falsifiable acceptance

- **Positive**: open a workspace → read path bytes.
- **Positive**: saving a path goes through the kernel into the chain; running a script belongs to the
  preset card (F27), not the Edit view.
- **Negative**: the UI has no second truth (it writes no local UI map file and stores no state of its own).


需求：[R16](../requirements/features.md)
