# PRD

更新 2026-11-16。本文只做背景 / 范围 / 术语 / gate；目标只在 [`00-goal.md`](../00-goal.md)，功能排序只在 [`02-priority.md`](../02-priority.md)，结构决定见 [`adr/0045-projection-first.md`](../adr/0045-projection-first.md)。

## 背景

**Fast · Trial and Error · From Zero** 不变；评价见 [`12-evaluation-criteria.md`](12-evaluation-criteria.md)，取舍见 [`adr/0015-build-or-reuse.md`](../adr/0015-build-or-reuse.md)。

结构＝ **Event store → Projection → Command path**（[`reference-es.md`](reference-es.md)）：

| 层 | 定义 | 性质 |
|---|---|---|
| Event store | append-only 链（stored event / observation / `denial`） | 唯一真相 |
| Projection | `V = fold(store)` | 纯函数、可丢、可重算、不落自身状态 |
| Command path | 写入受保护 FS+SQL 内容的意图路径 | 权限 = `can(op, V)` |

三段论：**model server / context worker / MCP（用户新义）＝ `CommandCompiler`**；PI 可能参考格式/契约。内核＝ ES + CQRS；**叙事用业界名词**，见 [`reference-es.md`](reference-es.md) §0。

## 范围

1. **投影先行**：先 `reassay model`（只读；revision / FS+SQL 内容快照 / verbs / denials；砍 `plans`）→ 再分叉。验收＝冷启动续跑（仅凭投影续跑，终态 `(path, bytes)` 逐字节相同）。见 [`adr/0045-projection-first.md`](../adr/0045-projection-first.md)。
2. **A/B 策略性冻结**：非能力缺口；解封另需接缝形状。投影冷启动已过其一。
3. **单机为简化条件**：扩多 model / 多人 / 多平台只需账号管理 + 并发。
4. **顺序**：投影 → 分叉；接缝形状、多 model 扩展在后。
5. **指令面**：bash 形脚本面；可逆性优先 → 还原 bash → 目前 FS 命令；无正逆配对拒在入口（[`02-priority.md`](../02-priority.md) T0）。可逆性是约束不是目标。
6. **Warp**：不拉代码；方向只留「回 `(chain, first-difference, verify matched)` 不回分数」。投影不是比较器。
7. **输出**：命令行与 log；`records` / `verify` / `trial`。
8. **排除**：CloudEvents / Aggregate / Saga / Process Manager、读写库物理分离、渲染层、第二运行时、评分选优闭环。CQRS 读写职责分离**不排除**。

## 术语

实体意义与交互只在 [`05-entities.md`](05-entities.md)。**标准词主栏 + 禁词**只在 [`reference-es.md`](reference-es.md)。下表是速查；与标准冲突时以 `reference-es` 为准。

| 词 | 含义 | 不是 / 禁 |
|---|---|---|
| **Event store** | append-only 链；唯一真相 | 可改写快照；第二真相 |
| **stored event** | 已落盘、带 forward/inverse 的 difference 事实 | 标准 Command（意图） |
| **observation** | 有界观察；重放输入替身，不构成 FS+SQL 真相 | 标准 Event；旧仓内词 `event` |
| **Command path** | 意图 + `can(op,V)`；意图**不**当真相存储 | 仓内类型名 `Command` 直接等同 |
| **`denial`** | 拒入也入流（唯一自造格之一） | 静默丢弃 |
| **Projection `V`** | `V = fold(store)` | 落盘状态 |
| **`can(op, V)`** | 权限＝对投影的纯函数判定（唯一自造格之一） | 静态 `Rights` |
| **revision**（字段可仍名 `tip`） | 末条 `seq`+`hash`；起点 seal | 把 seal 当成内容快照哈希 |
| **FS+SQL 受保护内容** | gitignore 形保护面下的混合结构；随可 A/B 注册脚本扩充 | **`world` 一等名**（禁） |
| **塌缩 fact** | 非确定性一步落成确定性 `(path, bytes)` 内容 | 可重抽采样 |
| **语法层 / 准入层 / 事后层** | 不可表达 / append 前 `can` / 写完再查 | 见 [`contract.md`](../contract.md) §7 |

**禁词（新文档不得当一等名）**：`world` / `World` / 「世界」品牌化；把仓内 `Command` 叫「命令」而不加「stored event」限定；把 observation 叫标准 Event。全文见 [`reference-es.md`](reference-es.md) §0。

**MCP 五义收敛**：MCP（用户新义）＝ CommandCompiler；请求/工具面另称 MCP 请求面。

## Gate

需求 → 设计（ADR）→ 交付（[`0001`](../adr/0001-three-gates.md)）。排期见 [`../ROADMAP.md`](../../ROADMAP.md)。ADR 是事后决定记录，历史 ADR 正文不重写，由另一代理加标注。
