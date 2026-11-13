# ADR-0039 决策点入链：脚本 → plan 表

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
