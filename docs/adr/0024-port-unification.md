# ADR-0024 挂接物分类（四类 / Port）

状态：rejected

## 背景

依据：G2 / G3、Non-goal 5。曾直觉提出四类注册实体（中间件 / 监听器 / 发信器 / 双流动实体），或压成 Port；备选照抄现有 `Monitor`+`Registry`+`Caps`+三块。

## 决定

**不采用**四类或 Port 作为内核注册轴心。本质已裁定为 append-only log 的 **Equivalence / Permission / Ordering / Verification**（[`0025-append-only-log-epov.md`](0025-append-only-log-epov.md)）。继续沿用现有流与能力门；产品三块仍是模块/边车，不是新实体种类。

## 后果

- 避免叠床架屋；讨论素材保留在本篇历史中。
