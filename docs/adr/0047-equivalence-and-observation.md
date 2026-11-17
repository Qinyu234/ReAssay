# ADR-0047 等价信息、观察与内部指令流（反例攻击后的 ES 边界）

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

状态：接受（设计约束；未排期实现，不改代码）

> **口径限定（2026-11-15 后续，用户澄清「准确来说」）**：本仓回测的**单位是 `Command`**——`forward`/`backward` 是指令级的 `apply(c,W)` / `apply(inverse(c),W)`，在链前缀上 backward 到分叉点、forward 走另一条臂，**不重新执行程序**；比较域仍是 world 首差（`ADR-0017`），故 backtest 与 A/B 是同一台指令级重放机。因此本文 §2 的等价信息定义、§3「backtest＝换配置重新执行程序 ⇒ 程序等价性不可判定」、§4 的重跑反例、§6 的观察↔指令绑定，描述的都是**另一条（本仓不取的）程序级回测路径**：分析仍成立，但**不构成本仓回测的约束或前置**。事件与并发按用户口径为**表面层**：仍 append（`ADR-0046`「全部记录」不变），但不进 `fold`、不进比较域、不进判定域、不承担可复现契约；并发只保留 `seq` 全序这个表面事实（append 序＝执行序）。此限定不撤回 §5「observation 不作真相」，反而收窄其职责；也不是「以后要补」的债务，是明确的范围外。 本仓口径的正面陈述见 [`0048`](0048-command-level-replay.md)；语法层与形式化验证分工见 [`0049`](0049-grammar-and-proof.md)。

## 背景

用户 2026-11-15 要求用反例攻击「ES 本质＝schema + appendonly」框架，问四件事：等价信息是什么；event 在架构中的时序怎么办；event 是对现有世界的观察还是描述内部指令流；若是流，是否需要程序等价信息证明。本 ADR 记录攻击结论、撤回与修正后的边界。

## 1. 撤回上一轮三句

| 说法 | 判定 |
|---|---|
| 「外部调用返回值写成链内 fact，重放时用记录值作替身」 | 撤回：不足，且无时序绑定 |
| 「不存在重放专用代码路径」 | 撤回，**仅限程序级回测**：那种 backtest 是 **fold + 一次新执行**；本仓 `Command` 级回测不重新执行程序，见顶部口径限定 |
| 「`event` = 不可逆外效应」 | 撤回其为架构定义：仓内四类混装 |

## 2. 等价信息的定义

**等价信息＝为让 `fold` 在重放时产出同一世界，链上必须补齐的最小输入集合**，即「下游所有读操作的可观察结果」，不是「调用返回了什么」。

| 下游会读的 | 返回值覆盖 |
|---|---|
| 返回值本体 | 是 |
| 返回时序、失败／超时／部分返回 | 否 |
| 调用同时落盘的文件 | 否 |
| 调用时的世界前像、cwd / env / 随机源 | 否 |

仓内实证：`src/external/{cargo,git,go}.rs` 的产物走 `engine.execute(Command::redirect(...))`，而 `src/machine.rs:2523` 的 `net/get` 只发 `EventKind::External`、无 instruction。同一个 `EventKind::External`，一条路径伴随世界写入、一条不伴随 ⇒ **event 语义取决于调用点，不能当输入替身的契约**。

## 3. fold 与 backtest 的分野（最要紧）

| | 对象 | 需要程序等价性证明吗 |
|---|---|---|
| `fold` / replay | 只 `apply(instruction)`，固定纯函数 | **不需要**，链足够 |
| backtest | 换配置**重新执行程序** | **需要，且不可判定** |

「同 schema、同 tip 起、换配置再 append」里的「再 append」掩盖了前面那次执行。解法不是去做等价性证明，而是**取消需要证明的对象**：把程序对链外的读收窄到一个可枚举、可记录的接口，等价性从「整个程序」降到「这个接口」。

## 4. 反例：内部流型 event 不可判定

`if grep -q X f; then A; else B; fi`，链里记 `Decision: 命中 X → A`。换配置后 `f` 不同 ⇒ 程序会走 B：按链走则 backtest 退化成复读历史；重跑则需证明「程序 P 在输入 I 下的全部可观察行为＝记录 R」，属程序等价性（Rice 定理层面不可判定），且把历史决定喂给重放＝look-ahead bias。**内部流型 event 对 backtest 无用、对 A/B 有害。**

仓内实证：`src/monitor.rs:13-19` 的 `EventKind = External/Outbound/Decision/Read`，`src/monitor.rs:158-162` 让四类在 fold 里**全部只计数**；但 `src/plan.rs:286` 用 `EventKind::Read && READ_CONTRACT` 重建 plan/call 关系，`src/kernel/compilers.rs:62` 的 `ExternalRunIntent` 是「不 exec 宿主、仅产出外部 run 意图」。同一 kind 兼作「不可重建的观察」与「内部流数据源」——等价信息边界由此破裂。

## 5. 裁决：event = 有界观察，且不作真相

| | 观察 | 内部指令流 |
|---|---|---|
| 语义 | 读到了什么（**输入侧**） | 为什么这么走（程序内部状态） |
| 入链后果 | 当真相 ⇒ 双真相、违反 P0；只能当**输入替身／断言** | 需等价性证明 ⇒ 不可判定 + look-ahead |
| 对 backtest | 有用 | 无用甚至有害 |

收敛为三类：

```
instruction : 写世界的事实（fold 唯一输入）
observation : 读到了什么（记录的一个字段，不独立成流）
denial      : 被拒的操作（负空间，一等 kind）
```

`ExternalRunIntent` / `Decision` 降为 observation 或删；`Read` 被 plan 当关系数据源，说明它要的是 schema 的新 kind 或 instruction 的 payload，不是 event。「因为 X 所以走 A」不必记：确定性程序自己会算，模型输出则是外部观察。

## 6. 时序与绑定

独立成流的观察，重放时不知道该喂给谁；它和消费它的 instruction 之间可被并发插入别的记录。

仓内已有正解：`execute` 先 `inverse` 再 `apply`，`inverse(&self, workspace)` 读前像并**把前像编进 instruction 的逆元值**（`src/instruction.rs:719` 测试）——观察与写入天然在同一 append 帧内。若观察独立成流，必须由 `expected_tip` 把「观察 → 指令」钉成不可插入的相邻对。**这不是无限回归，而是把不可判定的程序等价性问题换成可判定的绑定正确性问题**（hash + expected_tip 可证）；也是 `expected_tip` 的第二个用途。

## 7. 修正后要坚持的

| | 坚持 | 相对上一轮 |
|---|---|---|
| P0 | 不增第三机制：视图／权限／调度／流水线／UI 都是 fold 或 append 的调用方 | 保留 |
| P1 | 正确性前移 append 入口、`expected_tip`（简单准入） | **降级**：保留准入本身；「钉住观察↔指令绑定」属程序级回测的论证，本仓表面层不需要 |
| P2 | fold 唯一真相＝instruction；observation 不作真相 | **新**，取代「event 是外效应」 |
| P3 | **本仓 backtest＝`Command` 级 forward/backward 重放**（不重新执行程序）；比较域仍是 world 首差（`ADR-0017`） | **改写**；「链外读必须经可记录接口」仅对程序级回测成立，**退出本仓范围** |
| P4 | 判定（批准／拒绝／不可比）是链上纯函数 | 保留，**范围收窄到判定，不外推到执行** |
| P5 | 拒绝可重放（`denial` 一等 kind） | 保留 |
| P6 | 全部记录 ≠ 每条记录带全部字段 | 保留 |

## 8. 边界

不排期、不改代码。A/B 仍策略性冻结；`ADR-0017` 三禁不变；`ADR-0038` 的 STOP 未解除。`ADR-0045` §9、`docs/01-prd.md`、`docs/05-entities.md` 中「`event`＝不可逆外效应」的旧表述由本 ADR 就地修正。`trial::first_difference` 二值与 `incomparable` 缺口仍为未决（`ADR-0046` 未决②）。

## 未决

① observation 是 payload 字段还是独立 kind；② `EventKind` 四类如何拆分／废弃；③ tip／盘一致断言：**已 STOP**——用户裁磁盘修改信任 OS 内核拦截，本仓不做 tip 断言（见 [`../open-questions.md`](../detail/open-questions.md) B2、[`../decision-plan-build-reuse.md`](../detail/decision-plan-build-reuse.md)）；现网仍从盘读前像；④ 另一条臂的指令序列如何被引用为链上对象（分叉起点可复现）。「可记录读接口形状」「外部返回值绑定粒度」已随程序级回测退出本仓范围。
