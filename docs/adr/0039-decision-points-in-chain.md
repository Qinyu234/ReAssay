# ADR-0039 决策点入链：脚本 → plan 表

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

- 状态：接受
- 日期：2026-11-13
- 相关：ADR-0016（逐行执行）、ADR-0028（指令替代）、ADR-0009（世界模型）

## 问题

写指令在 `Engine::execute` 时就冻结成 `Command` 并成对（forward/inverse）入链，所以
**回放链是确定的**。但脚本里的**决策**没有落盘：

- `if` 走了 `then` 还是 `else`；
- `sed -i` 命中了哪几行（命中结果虽以 `Edit` 入链，但「为什么是这几行」没有记录）；
- `grep` 命中多少、`cat` 读到什么。

这些原先只写进 `RunReport.log`——返回给调用方、打印完即丢。于是**回放脚本**不确定：
同一份脚本换个时刻跑，`if` 可能走另一边，`grep` 可能命中另一个集合。

时间旅行的正确性依赖「重放不重新求值」，而不是「重放尽量得到同样结果」。

## 决定

脚本先编译成 **plan**，决策在首次执行时钉死，作为 `decision` 类事件进同一条链。

一条 plan 记录：

```
kind = event, contract = plan/1
payload = header\t{plan_id}\t{step_count}\t{world_sha}
        | step\t{ordinal}\t{path}\t{verb}\t{argv}\t{world_before}\t{decision}\t{effects}
```

- `plan_id`＝脚本 sha256 前 16 位。
- `path`＝嵌套定位（`1.0`＝第 1 步的 then 体第 0 步），不是源码行号——源码行号在解析后不保留。
- `world_before`＝执行**前**世界的内容 hash（只对只读/分支/`sed` 记；写入步不需要）。
- `decision`＝`if=then` / `if=else` / `sed=lines:1,3` / `grep=hits:2` / `denied@{seq}` / `-`。
- `effects`＝这一步产生的**全部**链 seq（`sed Nc` 一步会展开成多条）。
- `world_sha`＝执行前世界 hash；`applicable()` 用它判断 plan 是否还适合当前世界。

两阶段：

1. `plan::compile(script)`：纯语法，不碰世界、不写链。`plan <script>` 即可看到表。
2. 执行时 `machine::run_planned` 收集决策，`plan::record_step` 逐条入链。

时间旅行：`plan::world_at(plan, k)` 取第 k 步 `effects` 的最后一个 seq，
用 `monitor::reconstruct_world_through` 重建世界——**查表，不重跑脚本**。

## 代价

- 每个决策步执行前要做一次世界快照来算 hash，代价 O(世界)。这是为可证性付的钱；
  只对只读/分支/`sed` 收，写入步不收。
- `world_before` **只记不校**；`applicable()` 用 header 的 `world_sha` 比对起点世界，
  `plan-of` 会打印 `applicable`。还缺的是：重放入口在过期时拒绝 plan，而不是默默用新世界继续。
- plan 是「一次执行」的记录，不是可复用的程序：世界变了它就过期。

## 否决的替代方案

- **给每条指令加 `decision` 字段**：指令是 (forward, inverse) 的语义单元，
  混进「为什么这么选」会让 admit/inverse 校验承担不相干信息。
- **单独的 plan 文件（json）**：与链分离就会出现「链在、plan 丢」或反之的不一致；
  同一条 append-only 链是唯一能保证两者同步的地方。
- **重放时重新求值再做一致性检查**：那等于要求求值可复现，而这正是要避免的假设。

## 修正（2026-11-14）：它不是「保证重放确定性」

初稿说「不记录决策就无法确定地回放脚本」。**这句是错的**，撤回。

我们的条件只有 `[ -e ]`/`[ -f ]`，是对世界的纯函数；而世界在第 k 条指令处可从链重建。
所以**分支本来就可复现**，`if=then` 对时间旅行不是必需品。`sed` 命中、`grep` 命中同理。

它原本有两处理由，现在只剩一处：

1. ~~产物不进链~~：**已不成立**。`rustc` 与外部工具的产物经影子合并成 `fs.*` 进链，
   重放时 `if [ -e m ]` 看到的世界是对的。
2. 语义漂移。日志要六个月后还读得懂，而 `sed Nd` 的逆元一周内改过两次。
   靠「用今天的代码重算昨天的脚本」会把旧日志的可解释性绑死在当前实现上。

所以本 ADR 的定位收窄为两条：

- **索引**（硬需求）：`ordinal/path → effects`。时间旅行定位的是原子指令 seq，而 `if` 不占 seq，
  「回到第 3 步」没有这层映射就是歧义。
- **取证**（可选）：`world_before`/`decision` 是「世界不可重建时仍能解释为什么」的备份。

**已知缺陷**：`world_before` 用 `workspace.snapshot()`（磁盘口径），`world_at` 返回链重建的世界；
存在 log 外文件时两者不同域，不能直接比较。修法二选一：hash 改按链算，或在文档里写死口径。
