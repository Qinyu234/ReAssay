# 证据、plan 与运行入口（04 续）

更新 2026-11-14。接 [`04-implementation-notes.md`](04-implementation-notes.md)。

**14. `grep` 的「全局」是当前可见世界，不是全量历史。**
搜索只看当前可见快照，不摊平历史版本；不要为「全局」另建历史索引。没有内容寻址对象库；`objects/` 只是无隐藏根时删除的回退。

**15. 坏行＝`Step::Unsupported`，不是解析错误。**
解析期只有结构错误才 `Err`（`if` 不闭合、多余 `fi`）；未知动词降级成 `Unsupported { line, command, reason }`，运行到此才停、写 denial，前序步留在链里。`parse(...)` 对未知动词返回 `Ok`，别断言 `is_err()`；判据看 `report.ok`/`stopped_at`。

**17. 决策点已入链（`plan/1`），时间旅行查表。**
`if` 走向、`sed` 命中行、`grep` 命中数、读前世界 hash 都写成 `decision` 事件。header 带 `world_sha`；`applicable()` 判断起点世界是否仍匹配，`plan-of` 打印 `applicable`。缺口：没有重放入口在 plan 过期时拒绝。`world_before` 只记不校。执行入口必须走 `run_planned` + `record_step`，别用裸 `machine::run`。

**18. 读也入链（`read/1`）；构建产物不豁免。**
`cat/head/tail/wc/ls/grep/glob` 写 `read/1`：`{what}\t{摘要16}\t{长度}`；只记摘要不存字节。`diff` 目前裸读，不写 `read/1`（补日志时别漏）。不要给 `target/`、`node_modules/` 开豁免：一开 `verify` 的严格相等就崩。

**19. 跑脚本是逃逸口：先扫文件，再决定是否 spawn。**
`python FILE`/`node FILE` 是 gated surface，但脚本能起任意进程；运行前静态扫描进程逃逸 API，命中即拒并写 denial。扫描是 denylist，不是沙箱：`getattr`/字符串拼接能绕过，真正边界仍是进程沙箱。
