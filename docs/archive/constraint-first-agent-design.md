# 约束优先 Agent 运行时

Feature Name: constraint-first-agent
Updated: 2026-10-24

## Description

本地运行时。所有作用经过同一 Call / Event 契约。Human、Model、Tool 是 Caller 的三种取值，调用面无差别。自然语言只出现在两处：Human 提交的原文附件，以及熔断后 Human Tool 面对的草稿说明指针。其余边界是 schema 对象。

模块可替换是一等公民。流程是默认接线，权重低。对抗审查对照 Intent，为自然语言意图的成功性上保险。写在快照上并行；交叉路径先走确定性三路合并，仅 unmerged hunk 交给 Human Tool。Isolation 默认 workspace_replicas=0，补丁在进程内算出。Pin 字节优先读 Store blob 附件，缺失时才 git cat-file。N 路交叉按完成顺序两两折叠。补丁停在附件，直到 `workspace.commit` 经 Apply 一次落地。文件与 git 的打开数、inode、pack、index 锁由 Isolation/Apply 计量，越限则后续写排队。审查必须拿到 accept；审查模块熔断后把草稿 tool-call 给 Human。

对齐既有研究：事件即模型可见内容（dsh 不变量）；确定性审查先于生成审查；读钉版本；Assembler 按预算编译请求。

## Architecture

```mermaid
graph TD
    Bus["CallBus: Call in, Event out"]
    Store["Store Module"]
    Meter["Meter Module"]
    Perm["Permission Module"]
    Fresh["Freshness Module"]
    Iso["Isolation Module"]
    Mer["Merge Module"]
    App["Apply Module"]
    Asm["Assembler Module"]
    RevS["Reviewer: schema"]
    RevP["Reviewer: permission"]
    RevF["Reviewer: freshness"]
    RevI["Reviewer: intent-match"]
    H["Caller Human"]
    M["Caller Model"]
    T["Caller Tool"]
    IC["Intent Compiler = Model Call"]
    HT["Human Tool = Call capability human.fill"]
    H --> Bus
    M --> Bus
    T --> Bus
    IC --> Bus
    HT --> Bus
    Bus --> Store
    Bus --> Meter
    Bus --> Perm
    Bus --> Fresh
    Bus --> Iso
    Bus --> Mer
    Bus --> App
    Bus --> Asm
    Bus --> RevS
    Bus --> RevP
    Bus --> RevF
    Bus --> RevI
```

默认接线（可整段替换，不是内核）：

1. 入站 Call 经 schema Reviewer。
2. Store 分配 in-flight id，单写者准备追加位。
3. 读类 Call：Permission 验读 Capability，Freshness 签发 Version Pin，Tool 执行，Event 入 Store。
4. 写/副作用 Call：Permission 验写 Capability；四类 Reviewer 全 accept 后，Isolation 相对发起 Pin 算出补丁附件；Event 入 Store。主工作区保持未改写。
5. Model Call：Assembler 从 Store 投影请求体，Meter 记账，响应按 schema 入 Store。
6. 并行写：write_paths 集合相交则发出前 overlap_warning；各写经 Isolation 在发起 Pin 上算出补丁附件；完成后 Freshness 出 Conflict Record；Merge 按完成顺序两两三路合并；仅 unmerged_hunks 发给 Human Tool。 Reviewer 连续故障缺省阈值 3。
7. 落地：capability `workspace.commit` 的 Call 经全部 Reviewer accept 后，Apply 把指定补丁一次性写入主工作区；落地前以主区当时字节为第三路再 Merge 一次。

Intent 生效路径：Human 原文附件 -> Intent Compiler（Model Call）-> Intent 草稿作为 Call 发给 Human -> Human typed accept -> 会话挂上有效 Intent。

## Components and Interfaces

每个 Module 实现同一绑定：

- `id`、`schema_compat`
- `handle(call, ctx) -> event | fault`
- `meter_keys`：该模块写入 Meter 的字段名

CallBus 只做：校验 Call schema、按 capability 把 Call 交给绑定表、把返回值交给 Store 单写者。接线顺序是一份配置列表，替换列表等于换流程，流程优化停在这份列表上。

| Module | 输入 | 输出 | 可替换实验 |
|---|---|---|---|
| Store | Event 候选 | 单调 seq、附件定位器 | 后端 JSONL / SQLite |
| Meter | 各模块耗时、token、缓存、verdict | 分模块账本 | 价目表、缓存分档 |
| Permission | capability、path | grant / mismatch | 读/写分离策略；caller_kind 不进默认拒绝表 |
| Freshness | Pin、write_paths | Pin、stale、Conflict Record、overlap_warning | 路径相交判定、交叉窗口 |
| Isolation | Pin、write_paths、Call payload | patch 附件、open_fds、git_pack_reads | 纯补丁 / CoW 副本 / 路径锁，默认纯补丁 + Store blob |
| Merge | Conflict Record 三路字节 | merged_patch、unmerged_hunks | 按行三路 / 结构化三路；N 路两两折叠 |
| Apply | 待落地补丁列表、主区当时字节 | 落地 Event、index_lock_wait_ms、files_written | 仅 workspace.commit / 非交叉即落 |
| Assembler | Store 前缀、budget、Intent | 请求体 + 请求哈希 | 档位截断、前缀布局 |
| Reviewer.* | Intent、payload、Pin、capability | verdict + mismatch 码 | 增删审查实现 |
| Intent Compiler | 原文附件指针 | Intent 草稿 | 编译模型、模板 |
| Human Tool | 草稿 + schema_id | Human 填回的 payload | 交互面 |

Human / Model / Tool 无歧视：`caller_kind` 不进入 Assembler 的选取谓词，不进入 Permission 的默认拒绝表。Capability 按资源签发，不按物种签发。Human Tool 是 capability `human.fill` 的 Tool Caller，实现恰好是等 Human。

## Data Models

Call:

```text
call_id, caller_kind: human|model|tool
capability, schema_id, payload
parent_seq, budget, in_flight_id
read_pins: [{path, pin}]
write_paths: [path]
```

Event:

```text
seq, call_id, parent_seq, schema_id
payload, attachment_ptr
pins, verdict, mismatch_codes
request_hash, meter_delta
rank: RCA0|WKL0|ACA0|ATR0|Pi11CA0
```

rank 由产出该 Event 的 schema 声明。Assembler 只读 rank，不重算。

Intent:

```text
goal, constraints[], acceptance[], budget
source_attachment_ptr, accepted_by_human: bool
```

Conflict Record:

```text
paths[], base_pin, ours_pin, theirs_pin
ours_patch_ptr, theirs_patch_ptr
merged_patch_ptr, unmerged_hunks[]
```

Isolation 承压计量（写入 Meter）：open_fds、git_pack_reads、index_lock_wait_ms、workspace_replicas。默认实现把 workspace_replicas 记为 0。

Apply 承压计量（写入 Meter）：files_written、index_lock_wait_ms、commit_count。

Version Pin: 内容寻址 id（git object id 或 blob hash）。读 Event 必带。写补丁相对其发起 Pin。读到的 blob 写入 Store 附件，Isolation 优先读该附件。

自然语言：`attachment_ptr` 指向原文。审查、Assembler、Meter 读结构字段。

## Correctness Properties

1. 模型可见 => 已记录。Assembler 输出的每一段对应某条 Event。重放 seq 前缀得到同一 request_hash。
2. 副作用 => 全 Reviewer accept。缺 accept 的写/网络/外部 Call 保持未执行。
3. Intent 生效 => Human typed accept。Compiler 草稿单独不能授权副作用。
4. 读钉版本。同一读 Event 的内容可由 Pin 复算。新 git object 只影响新的读 Call。
5. 写并行在快照上。每条写的补丁在落地前只存在于附件。交叉路径先经 Merge 三路合并；N 路按完成顺序两两折叠；unmerged_hunks 才进 Human Tool。
6. Isolation 默认 workspace_replicas=0。Pin 字节优先读 Store blob 附件；缺失时一次 git cat-file 并回填附件。替换为 CoW 实现时，承压指标仍走同一 meter_keys。
7. 主工作区仅经 Apply。默认绑定下，只有 `workspace.commit` 改写主区文件与 git index。落地前以主区当时字节为第三路再 Merge。
8. 熔断终点是 Human Tool。Reviewer 连续故障达阈值后发出 `human.fill`，Human 交回的 payload 通过该次 Call 的 schema 后视为该审查 accept 等价物。
9. 模块替换保持 Call / Event schema。未声明 schema_compat 的实现拒绝装载。
10. Big Five 截断：预算不足时按 RCA₀ -> WKL₀ -> ACA₀ -> ATR₀ -> Π¹₁-CA₀ 从高档丢掉，RCA₀ 观察（测试、诊断、Pin）最后丢。

## Error Handling

| 条件 | 行为 |
|---|---|
| Call 未过 schema | reject Event + mismatch 码，Caller 修订重试 |
| Intent 草稿 Human 未 accept | 会话无有效 Intent，副作用 Call 拒收 |
| Reviewer reject / revise | verdict Event 回原 Caller，Call 未执行 |
| Reviewer fault | 计连续故障；未达阈值可重试该 Reviewer |
| Reviewer 熔断 | `human.fill` 带草稿与 schema；Human 填回后继续 |
| overlap_warning | 仍发出并行写；完成后走 Merge |
| Merge 整份成功 | merged_patch 入 Store，主工作区仍未改写 |
| Merge 留 hunk | 仅 unmerged_hunks 发给 Human Tool |
| N 路交叉 | 按完成顺序两两折叠；任一步留 hunk 即停并给人 |
| Isolation 越限 | 新写 Call 排队；在飞补丁算完 |
| workspace.commit | Apply 以主区当时字节为第三路再 Merge；整份通过则一次写入 |
| Apply 留 hunk | 主区保持原样，hunk 发给 Human Tool |
| Pin 过期的新读 | permission_mismatch 或 stale，要求带新 Pin 重试 |
| 日志格式版本不识 | 拒绝装载会话，报告版本号 |
| 附件超内联限额 | 全文内容寻址，Event 留定位器 |

失败载荷一律 typed。禁止用自由文本当控制信号。

## Test Strategy

模块级：每个 Module 用固定 Call 夹具跑 handle，断言 Event schema 与 meter_keys。替换一个 Module 的假实现，其余不动，跑通一个读回合和一个写回合。

调用面：同一 Call 分别以 caller_kind=human|model|tool 发出，Assembler 投影与 Permission 判定一致。

Intent：Compiler 输出缺字段则 Human 收 revise；Human accept 前副作用 Call 被拒；accept 后 intent-match 对照字段。

并发：两条写路径不交叉，补丁附件入 Store，主区未改；交叉则 overlap_warning + Conflict Record + 三路合并；三条交叉按完成顺序两两折叠；仅残留 hunk 走 Human Tool。Isolation 默认实现下 workspace_replicas 为 0。第二次读同一 Pin 时 git_pack_reads 不再增加。`workspace.commit` 才改主区。

新鲜度：Pin 后另写 git object，旧读 Event 仍复算；新读拿到新 Pin。

审查：四类 Reviewer 任一 reject 则写未执行；伪造 Reviewer 连续故障达阈值，断言发出 `human.fill`，Human 填回后写执行。

重放：对一次 Model Call 存 request_hash，从 Store 重放得到同一哈希。

预算：构造五档 Event 超量窗口，断言 RCA₀ 仍在请求体中。

## References

- 当前工作区 `.monkeycode/docs/open-source-agent-research.md`：开源 harness 对照与 Big Five 分档
- 当前工作区 `.monkeycode/specs/constraint-first-agent/requirements.md`：本特征需求
- dsh 不变量：模型可见内容必须先入日志
- SWE-agent ACI：结构化接口优于自由文本
- Simpson Big Five：RCA₀ ⊂ WKL₀ ⊂ ACA₀ ⊂ ATR₀ ⊂ Π¹₁-CA₀
