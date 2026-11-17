# 内核契约 · 回测与记录形状

更新 2026-11-16。从 [`../contract.md`](../contract.md) §3–§5 拆出，**机制真相仍以 contract 索引为入口**。本文不是决定、不排期。未决见 [`../open-questions.md`](open-questions.md)，术语见 [`../reference-es.md`](reference-es.md) §0。

## 1. 回测单位与重放

来源：[`../adr/0048-command-level-replay.md`](../adr/0048-command-level-replay.md) §1。

本仓回测单位是 **stored event**（代码类型名过渡期仍可能叫 `Command`——≠ 标准 Command）。`apply(e, S)` / `apply(inverse(e), S)` 在链前缀上 backward 到分叉点、forward 走另一条臂；**不重新执行程序**。比较域仍是 `trial::first_difference` 的 **`(path, bytes)` 快照首差**（ADR-0017），三禁不变。换配置＝换事件序列本身，故另一条臂的序列必须可引用为链上对象（见 [`../open-questions.md`](open-questions.md)）。

[`../adr/0047-equivalence-and-observation.md`](../adr/0047-equivalence-and-observation.md) 的程序级回测分析由该文顶部口径限定为「本仓不取的路径」。

## 2. 记录形状：每步 before/after 片段快照

来源：ADR-0048 §2。

链上每条 stored event 落的是 `(forward, inverse)` 一对：`src/engine.rs:107` 先 `inverse(&self.workspace)` 现算，`:114` `monitor.instruction(&command, &inverse)` 用 `encode_pair` 落链，`undo` 在 `:175-183` `decode_pair` 取逆元再 `execute`。`inverse` 的值里编进**旧字节**，forward 带新字节。本质是**每步 before/after 片段快照**，不是全量受保护树；`checkpoint::save` 的全量物化可丢。

**浪费是自足性的价款**：事件级重放不依赖 cargo / cwd / 网络。当前不做增量/去重；代码类型 `trial::PathBytes`（`BTreeMap<String, Vec<u8>>`）＝ **`(path, bytes)` 快照**（见 `reference-es.md` §0）。

`undo` 是**追加补偿**，不是截断历史。

**现状**：`inverse(&self, workspace)` 从**当下真实盘**读前像，不是 `fold(tip)` 派生快照；盘被 out-of-band 改过时前像可能与链不一致。曾设想的修法＝ append 时刻 tip／盘一致断言。**用户裁决（2026-11-16）**：磁盘修改信任 **OS 内核拦截**；本仓**不做** tip／盘一致断言，也不当架构缺口（`open-questions.md` B2 **STOP**；[`../decision-plan-build-reuse.md`](decision-plan-build-reuse.md)）。

## 3. 塌缩原子化

来源：ADR-0048 §3。

非确定性（模型输出、外部工具、人的判定）**一步落成一个 fact**：(path, bytes) 字节，确定性、带 F/B；之后全部当作确定性事件。仓内实证 `src/complete.rs:114-131` 两次 `engine.event` 只记 `user_bytes=N` / `assistant_bytes=N` + `permission_id`（不含内容），`:137 message::append_block(..., Role::Assistant, assistant)` 把塌缩全文写进 dialogue 文件＝ (path, bytes) 字节，`:133 apply_assistant` 编译出的脚本全是确定性指令。

- 事件＝表面层：仍 append（ADR-0046「全部记录」不破），不进 `fold` / 比较域 / 判定域，不承担可复现契约。
- 并发＝表面层：只保留 `seq` 全序（append 序＝执行序）。
- 「够重放」只要塌缩结果；「够解释/归因」才需要 prompt/context hash、model id、参数、seed —— 按需追加的 B→A 搬运，不给每条记录强加字段（P6）。

**A/B 硬判据**：塌缩结果落链后不可重抽。两臂共享同一 assistant fact 才可比；各自重抽＝两个随机源，差异里混进抽签噪声 ⇒ `incomparable`。**分叉点必须在塌缩 fact 之后**。每次新的非确定性交互都必须再封一次，不是全局一步。塌缩 fact 无逆元且不需要（ADR-0047 的 `denial` / `irreversible` 一并收编）。

一处已知时序倒挂（不影响重放、影响归因）：`complete.rs:133` 先执行脚本、`:135-137` 才落对话文本；脚本执行失败走 `?` 提前返回时 assistant 全文根本不落盘，只剩 `assistant_bytes=N`。
