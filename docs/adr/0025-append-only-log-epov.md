# ADR-0025 Append-only Log：Equivalence / Permission / Ordering / Verification

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

状态：accepted

## 背景

依据：G2 / G3、Non-goal 5；[`0019`](0019-event-instruction-stream.md)、[`0020`](0020-context-in-fs.md)。用户裁定本质：**凡可用 append-only log 复原的，尤其被当作系统内部状态的，都必须能从该 log 复原；外部效应被容忍（入流、重放不擅自再执行）**。因此内核轴心不是中间件/监听器/实体分类，而是这条 log 上的四件事：**Equivalence、Permission、Ordering、Verification**。挂接分类讨论见 [`0024`](0024-port-unification.md)（rejected）。

与 0020 不冲突：消息块可换可删（世界可变）；**复原脊梁**是全局 `instruction`|`event`|`denial` 流。Session 日志 append-only 仍为可选投影。

## 决定

1. **复原脊梁**＝`Monitor` 同序 append-only 流（+ 由其 instruction 物化的子树）。内部状态不得另藏真相；外部只以 `event`（及 `denial`）被容忍。
2. **Equivalence（等价）**  
   - 同一 log 前缀（在相同 Permission 规则下）重放 → 同一内部世界（子树字节）。  
   - 两臂 / 两实现等价＝可比前缀导出同一模式（世界一致；外部只核对已记录的 event/denial 标记，不要求外效应重演）。  
   - A/B 换策略时，不得靠旁路状态制造假等价或假差异。
3. **Permission（权限）**  
   - 谁可 append 何种记录：指令须过 `Registry` + 鉴权；能力外效应须过 `Caps`；拒绝亦 `denial` 入流。  
   - 注册 ≠ 授权；默认拒绝。无「compiler 豁免写」。  
   - `permission_id` 走消息/事件；厂商 API 的 `user_id` 与之**无关**（不得互填）。  
   - Context 构建完后，outbound 只过「是否允许本次调用」：`Caps::Model` + `permission_id`（与厂商 API `user_id` 解耦）。**`CallBinding{permission_id, api_id}`＝目标形，代码尚未落地类型**；现况用 `PermissionId` 走消息/事件。与 transcript `message::Role` 解耦。
4. **Ordering（次序）**  
   - 流上总序＝因果与模式源；instruction 与 event 同序同居，不拆第二时间线。  
   - 完成双同步等固定顺序路径不得打乱相对序语义（见 0020）。
5. **Verification（校验）**  
   - `verify` / replay：按序应用 instruction（用 inverse 可 rewind）；**不得**重放时再执行外部副作用。  
   - 世界与 log 不一致 → 校验失败；带外改写可检测。
6. **禁止**：以实体四类/Port 注册表替代本四元组；内部状态只活在内存/提供商侧；把 event 当可逆 instruction。

## 后果

- 好处：G2 钉在可陈述的四元组；产品三块只是往同一 log 读写的消费者/生产者。  
- 代价：凡新能力必须回答如何入流、如何鉴权、如何排序、如何校验。  
- 覆盖：0019 的「流＝模式源」本 ADR 收成 EPOV；实现仍用现有 Engine/Monitor/指令 Registry/Caps。模块落点见 [`0026`](0026-v1-modules.md)。
