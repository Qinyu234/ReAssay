# 证据、plan 与运行入口（04 续）

更新 2026-11-14。接 [`04-implementation-notes.md`](04-implementation-notes.md)。

**14. `grep` 的「全局」是当前可见世界，不是全量历史。**
搜索只看当前可见快照，不摊平历史版本；不要为「全局」另建历史索引。没有内容寻址对象库；`objects/` 只是无隐藏根时删除的回退。

**15. 坏行＝`Step::Unsupported`，不是解析错误。**
解析期只有结构错误才 `Err`（`if` 不闭合、多余 `fi`）；未知动词降级成 `Unsupported { line, command, reason }`，运行到此才停、写 denial，前序步留在链里。`parse(...)` 对未知动词返回 `Ok`，别断言 `is_err()`；判据看 `report.ok`/`stopped_at`。

**17. plan 只剩匹配与归属，决策事件已停写。**
`decision` 事件曾经入链，现已不写（[`plan.rs`](../src/plan.rs) 只做语法匹配：`ordinal/path/verb/argv`）。`reassay verify` 仍打印 `decisions=`，那是解码旧链遗留的计数器，新链恒为 0。

`if` 分支、`sed` 命中、`grep` 命中都**不需要**记录：条件是对世界的纯函数，而世界在第 k 条指令处可从链重建（[`0039`](adr/0039-decision-points-in-chain.md) 的修正）。plan 现在的用途只有两条：`ordinal/path → 原子调用 id` 的归属，以及表格组装时与 seq 的 join。

执行入口仍必须走 `run_planned`，别用裸 `machine::run`：`run_planned` 配发 `call_id` 并交给 `PlanMap`。

**18. 读也入链（`read/1`）；构建产物不豁免。**
`cat/head/tail/wc/ls/grep/glob` 写 `read/1`：`{what}\t{摘要16}\t{长度}`；只记摘要不存字节。`diff` 目前裸读，不写 `read/1`（补日志时别漏）。不要给 `target/`、`node_modules/` 开豁免：一开 `verify` 的严格相等就崩。

**19. 跑脚本是逃逸口：先扫文件，再决定是否 spawn。**
`python FILE`/`node FILE` 是 gated surface，但脚本能起任意进程；运行前静态扫描进程逃逸 API，命中即拒并写 denial。扫描是 denylist，不是沙箱：`getattr`/字符串拼接能绕过，真正边界仍是进程沙箱。
