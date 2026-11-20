# 我不满意什么

2026-11-20。证据来自 `research/` 里六个参考库（`pi`、`mini-swe-agent`、`cordis`、`agentfs`、rewind 一簇、durable-exec 一簇）与 v1 归档文档。标「推断」的是我从结构推的，没在源码里看到实证。

## 结论

**不是能力缺口，是控制权缺口：状态能重放，世界不能重放。**

我见过的每个开源架构都在这条缝上做了一半。左边的（Temporal / LangGraph / DSH 账本）能恢复执行，右边的（agent-rewind / dsh-turn-rewind / checkpoint-rewind）能恢复文件。中间那条——「这次改动确实发生了、确实撤回了、并且可以证明」——没有人缝上。

日常被卡住的四件事：**看不见 / 删不掉 / 拦不住 / 搬不走。**

## U1 回退只到对话，或是只到文件

- `agent-rewind` 回退整棵文件树（含删除、含效应屏障），但**完全不碰对话**：MCP 只暴露 `checkpoint/list/rewind/replay`（`research/overlap-2026-11-11/agent-rewind-src/packages/mcp/src/server.ts:6`）。
- `dsh-turn-rewind` 回退一条 user message 加选定路径，git 的 index/分支/HEAD/stash 一律不动（`.../dsh-turn-rewind/README.md:76`）。
- `dsh-checkpoint-rewind` 是**覆盖式**回滚，明确「绝不删除」检查点之后新建的文件（`.../dsh-checkpoint-rewind/README.md:349`）。
- `pi` 把外部效应排除在会话事务之外（`research/pi-docs/pi-mono/packages/durable/docs/spec.md:68`）——所以只能幂等重放，不能撤销。

代价：回退之后我仍然不确定世界是不是我要的那个世界，于是必须自己再读一遍 diff。回退没有省下我的注意力，只省下了敲命令。

## U2 回退不可验证，「成功」不等于「干净」

- `agent-rewind` 恢复后不回读，直接 `return { restoredTo: id }`（`.../agent-rewind-src/packages/core/src/world/git-backend.ts:381`）；并且主动排除 `.env`、密钥、`node_modules`（`:29`）——报告成功，但这些文件仍是新值。
- checkpoint-rewind 的 git provider 里 `restored` 是**恢复前**算出的预测值（`.../dsh-checkpoint-rewind/lib/providers/git.mjs:309`）。
- 只有 turn-rewind 真的回读（`.../dsh-turn-rewind/src/engine.ts:1113`，不符抛 `RESTORE_VERIFY_FAILED`）；但它的校验字段集就是捕获字段集，README 自己写明不管 xattr / ACL / 时间戳 / 硬链接（`README.md:104`）。

没有一个做到「断言集与捕获集由同一份声明生成」。我害怕的正是这个形态：**框架替我宣布成功。**

## U3 可逆性活在进程里

- `cordis` 的副作用 = 一个 disposer 函数（`research/cordis/packages/core/src/fiber.ts:70`），不可序列化；跨 effect 卸载是 `Promise.all` 并发（`:465`），「逆序」只在单个 effect 内成立；dispose 自己失败只 `logger.error`（`:466`）。

于是重启即不可重放，同一对象被两次包裹时谁后执行谁赢（推断）。我要的正好相反：**撤销是一条记录，不是一次回调。**

## U4 审计靠自觉，不靠结构

- `agentfs` 把 agent 的文件操作收进一个 SQLite 文件（这点好），但 `tool_calls` 审计表与 fs 变更**没有关联列**（`research/agentfs/SPEC.md:26`），要 agent 自己调 `tools.start/record`；`SPEC.md:99` 写 records MUST NOT be updated，实现里却 `UPDATE tool_calls SET result=...`（`sdk/rust/src/toolcalls.rs:174`）；`synchronous = OFF`（`sdk/rust/src/filesystem/agentfs.rs:437`）同时宣称崩溃可恢复。
- DSH 的 `model-visible ⟺ logged`（`research/overlap-2026-11-11/deepseek-harness/AGENTS.md:138`）只保证上下文可重建，不保证世界。

我要的是：**每个世界差异都能指回一条记录，不需要任何人配合。**

## U5 人的介入是外挂；「改主意 = 异常」

- Temporal 的撤销靠手写补偿（`.../temporal-docs/docs/encyclopedia/workflow/cancellation-and-termination.mdx:19`），倒退 = 新 run + 人工补偿；Reset 只到 Workflow Task 边界（`workflow-execution/event.mdx:104`）。
- LangGraph 的 `interrupt()` 只能向前（`.../langgraph/libs/langgraph/langgraph/types.py:918`）。
- Smithers 产品层直接写死 `no fork or rewind`（`.../smithers/.specs/engineering/research/flows-engine.md:79`）。
- DSH 的 rewind 只能长成插件（`.../dsh-turn-rewind/AGENTS.md:3`）。

写代码的常态就是改主意。这些系统把它当异常处理。

## U6 正确性成本转嫁给用户

Temporal 要数据库 + Worker + SDK（`.../temporal-docs/docs/self-hosted-guide/deployment.mdx:6`）；LangGraph 要 checkpointer + thread_id + LangSmith（`.../langgraph/README.md:42`）；Smithers 自研引擎 + 云 + VibeLang（`AGENTS.md:24`）；DSH 每文件 100% 覆盖（`AGENTS.md:88`）。

它们的单位是「跨机器、跨天的事务」，我的单位是「一个下午、一个文件、一次改错」。正确性成本全转嫁给了用户。

## 日常被卡住的地方（v1 实测，带日期）

1. 上下文不完全受控：system message 不可删、按预算丢块、按 endpoint 重写（`archive/docs-v1/detail/open-questions.md:56`）
2. 删一条 assistant 消息做不到，因为 `next_seq = max+1`，删一条要连带删后面全部（`:74`）——改主意的代价是重来
3. 十格共用一个世界，先跑的语言写的文件被后跑的 `glob` 看见（`:155`）
4. `.env` 在世界里根本不存在（点号路径段被拒），于是「跳过密文」这条契约连测都测不了（`:154`）
5. 本地模型只能伪装成 DeepSeek：`Endpoint` 是 23 项封闭枚举，没有 `Local`（`:57`）
6. 工具链：变量整块缺失（`echo $HOME` 原样打印），`make/npx/pnpm/gradle` 直接拒（`archive/docs-v1/detail/06-tools.md:232`、`:222`）
7. `python` 是 WindowsApps 存根（exit 9009），内核分不清「能装东西的 python」和「能跑的 python」（`archive/docs-v1/detail/open-questions.md:150`）
8. 项目会话只有脚本框，没有多轮对话（`archive/docs-v1/detail/roadmap-history.md:10`）

## 哪些是真约束，哪些是我的心理

这一节决定承诺表。

**真的：**
- 可验证的回退。U2 里 `.env` 被静默排除，正是我不能接受的形态。
- 改主意要便宜。第 2 条痛点，和第 1 条是同一个东西的两面。
- 旁路必须不存在。不是「审计更全」，是「没有第二条路」。
- 拒绝和没做都要留痕。U1 的镜像。

**可能不是：**
- 「世界与对话同一条链」的强形式。只要分叉时世界跟着走，影子可以分开存。
- 「语法不可表达」作为全局立场。只对写入口必要，别处是负担（v1 A6 我自己就说过 complexity 太高）。
- A/B、评分、多视图、SQL 写入、语言矩阵：能力缺口，不是控制权缺口。
- 审计 UI：链能重算就够了，视图不算承诺。

## 所以「解决」的判据

1. 一条写落下去，必须能**证明**撤得回：回退是可判定的后置条件，不是状态标记。
2. 捕获集与校验集由同一份声明生成——turn-rewind 没跨过的那道坎。
3. 被拒、没做、撤销，各留一行。
4. 没有第二条写入口。

下一步：[`02-promises.md`](02-promises.md)。
