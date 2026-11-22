# core/ —— 规约层导航

这一层回答「系统应该是什么样」：边界、语义、服务契约、界面契约、效果、路径。
它不回答「现在代码长什么样」——那在 [`../go/README.md`](../go/README.md)；
两者对不上的地方，在 [`OVERVIEW.md`](OVERVIEW.md) §8 与 [`GAPS.md`](GAPS.md) 里。

## 先读哪一篇

| 你想知道 | 读这个 | 权威性 |
|---|---|---|
| 整体怎么切、现在到哪了 | [`OVERVIEW.md`](OVERVIEW.md) | 总览（派生，先读） |
| 内核/用户态的分界、K1–K6、里程碑 | [`DESIGN.md`](DESIGN.md) | 规约（目标态） |
| 指令语义、可逆性、攻击模型、不变量 | [`SEMANTICS.md`](SEMANTICS.md) | 规约（语义） |
| 已经定了什么、为什么 | [`DECISIONS.md`](DECISIONS.md) | 规约（决议） |
| 两个微服务的端点、幂等、座位 | [`SERVICES.md`](SERVICES.md) | 规约（服务） |
| 界面与运行时的唯一一层 | [`HOST-API.md`](HOST-API.md) | 规约（API） |
| 三个界面模式与 V1–V13 | [`GUI.md`](GUI.md) | 规约（界面） |
| 伪装根、路径规则 | [`NAMESPACE.md`](NAMESPACE.md) | 规约（路径） |
| 世界外效果怎么记 | [`EFFECTS.md`](EFFECTS.md) | 规约（效果） |
| `.reassayignore` 为什么必须有 | [`IGNORE.md`](IGNORE.md) | 提案（D22 未决） |
| 分发壳为什么选系统浏览器 | [`SHELL.md`](SHELL.md) | 提案/实测记录 |
| 缺什么、哪些好测、哪些能静态验 | [`GAPS.md`](GAPS.md) | 快照 |
| 2026-11-22 的现状评估、C1–C7 | [`ASSESSMENT.md`](ASSESSMENT.md) | 快照 |
| 交接：做完的、要裁的、在跑的 | [`NEXT.md`](NEXT.md) | 快照 |
| 子代理的行业考察 | [`research/README.md`](research/README.md) | 考察 |

## 阅读路线（三条）

**A. 第一次接触（约 40 分钟）**

```
OVERVIEW §0–§2   →   DESIGN §0–§1   →   SEMANTICS §3–§5   →   OVERVIEW §8
```

**B. 要改代码（按改动面）**

- 改世界/指令/撤销：`SEMANTICS` §3–§6 → `DESIGN` K1–K3 → `OVERVIEW` §3–§5
- 改服务：`SERVICES` → `DESIGN` §1 → `HOST-API`
- 改界面：`GUI` → `HOST-API` → `NAMESPACE`（路径显示）
- 改效果/外部程序：`EFFECTS` → `SEMANTICS` §4.6 → `DESIGN` K6

**C. 做审查（按不变量）**

```
SEMANTICS §10（I1–I8） + OVERVIEW §5.3（C1–C10） + OVERVIEW §3.3（R1–R7）
```

## 状态与权威

文档会过时。判断一份文档能不能当依据，先看它属于哪一类：

| 类别 | 例子 | 能不能当依据 |
|---|---|---|
| 规约 | `SEMANTICS`、`DESIGN`、`DECISIONS`、`SERVICES`、`HOST-API` | 能；与代码冲突时先改代码或先记决议 |
| 总览 | `OVERVIEW` | 能定位，不替代规约 |
| 快照 | `ASSESSMENT`、`GAPS`、`NEXT` | 只能当历史；数字与结论都可能过期 |
| 提案 | `IGNORE`、`SHELL` | 不能当依据；先看是否已裁 |

已知的过期点集中列在 [`NEXT.md`](NEXT.md) §1 与 `OVERVIEW` §8，不在各篇里逐条
维护——那会变成第四份副本。

## 这一层不放什么

- 不放入门教程（在根 [`../README.md`](../README.md)）。
- 不放代码结构（在 [`../go/README.md`](../go/README.md)）。
- 不放证明清单（在 [`../spec/README.md`](../spec/README.md)）。
- 不放检查器用法（在 [`../tools/README.md`](../tools/README.md)）。
