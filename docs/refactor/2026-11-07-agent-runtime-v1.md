# Reassay v0.7：Agent Runtime 重构（精简版）

状态：已确认，实施中　日期：2026-11-07
原则：**less is more**。每加一个概念，必须先说清它替代了什么；说不清就不加。

> **2026-11-08 范围收窄**：模型调用在外部，D2「产品包含 agent runtime」不再作为内核实现目标。本仓库提供执行、记录与 registry。下方原文保留作实施记录。
作用域：`go/` 唯一主干。registry 语义以 `docs/specs/registry-capability-design.md` 为准；本文只定义**执行与记录**。

**进度（2026-11-08 以代码核对，本文其余部分保持当时的原始提案）**

| 块 | 状态 |
|---|---|
| §3.1–3.2 信封与记录 | ✅ `store.go`：`v`/`kind`/`seq`/`prev`；记录 `command` / `call` / `frame` / `grant` / `run` / `conclusion` / `confirm` / `emission` |
| §3.3 ID 与顺序 | ✅ `seq` 定序、`prev` 成链、消息 id 用 HLC；⚠️ `DeltaID` 域名已改 `frame/v3`，但**帧指纹还不含 `run`/`step`** |
| §3.4 Verify | ✅ 断链 / 跳号 / 孤立帧；✅ 逆元回执（`go/inverse_test.go` 逐原子跑正反两个方向） |
| §3.5 v2 → v3 硬断 | ✅ |
| §4.1–4.4 调用时序与授权 | ✅ `go/exec.go`：resolve → authorize → 记指令 → 记许可 → 执行 → 记帧 → 记结论；五态 `permit/deny/fail/ok/closed`；失败按类重试（指数退避 + equal jitter）；`Base` 前置校验。✅ `go/command.go` 把记录的 `backward_cmd` 解析回调用交给同一执行器（undo 走的就是这条路），§4.3 的三层区分因此在运行期成立 |
| §4.5 run 生命周期 / §4.6 planner | ⚠️ 投递状态（`queued`/`in_flight`/`settled`）与死信动作已落地（`go/broker.go`、`/v1/pending`）；仍无 run 对象、无 scripted/human planner |
| §5 registry | ✅ manifest 收窄、builtin 闭表、resolve、层级校验；⚠️ 用户 manifest 仍落 `registry.json`，不进 journal |
| §6 重放与实验 | ✅ 反事实重放（`/v1/replay`，两臂过门、逐步比世界）与配对回测（`/v1/backtests`）都在；实验仍产出**对照表**，不是「跑缺口」 |
| §7 API 最小集 | ⚠️ 有 `/v1/health` `/v1/snapshots` `/v1/runs` `/v1/variants` `/v1/backtests` `/v1/pending` `/v1/commands` + `/ui/*`；仍无 token、无 grant 端点、无 `reassay run` / `reassay verify` |
| §8 UI 四件 | ⚠️ 只删了 `static/index.html`；fixtures 与 stubs 栏还在（`REASSAY_FIXTURES=off` 可关）；无 swap 入口、无文本 diff、无 run/step 分组 |
| §9 删除清单 | 已删：`static/index.html`、`ErrNotReplay`；未删：`variants.go`、`fixtures.go`、`H5Redact`、`SeedDemoGrants`、`Report.Summary`、`joinKeys`、`Level`——因为 `/v1/backtests` 这条闭环还在用它们 |
| M1 | ✅ |
| M2 / M3 | ⚠️ executor、记录、registry 解析已落地；`call`/`result` 合成了一条 `call` 记录 + 五态；无 run 命令 |

`/v1/backtests` + `variants.go` + `fixtures.go` 没有按 §7/§9 退场，是**当前唯一在跑的闭环**仍然依赖它们，不是遗漏。真动手前先决定这条闭环是否随 M2 一起退场。

---

## 0. 结论

**一句话**：把「agent 的一次运行」做成一等对象——每次工具调用先授权、再执行、后记录；整条轨迹可重放；可以在第 k 步换掉一个工具版本继续跑，并用轨迹 diff 归因。

三条架构事实：

1. **一条 journal**：世界帧与执行记录同一条全序，`seq` 定序，`prev` 成链。
2. **一个写者**：所有 mutation 进同一个 actor；`seq` 只在 actor 内分配；工具执行在 actor 外，结果回投。
3. **工具来自 registry**：能力 = manifest；实现 = 宿主闭表 `impl.builtin` 或 T1 组合；换工具 = 同能力新版本 + 新授权。

**v0.7 出口**：一条命令跑完「登记 read@v2 → 授权 → 5 步 scripted run → 第 3 步换 read@v2 → trace diff → 重启后 replay 逐字节一致」，且 `reassay verify` 全绿。

---

## 1. 已确认的裁定

| # | 裁定 | 影响 |
|---|---|---|
| D1 | registry = **工具注册**，长期保留 | 从清单变成执行解析入口；`caps` 参与门控 |
| D2 | 产品包含 **agent runtime** | 新增 run / call / result / planner |
| D3 | 允许大重构 | 允许 v2→v3 硬断、允许改旧测试 |

**继承的不变量**（不变）：H1 证据独立于执行、H2 无 grant 即 deny、H3 指认快照、H4 pending 一等、H5 机密不可读（仍是 stub）、H6 内核无绕过、H7 父线不改写。

**新增五条**：

- **I-R1** 一切写经 actor，`seq` 只在此分配。
- **I-R2** 执行即记录：先有 `call`（含授权结论），后有 `result`。
- **I-R3** 重放不触外：replay 不执行、不重新授权、不重发效应。
- **I-R4** 不发明历史：不为通过校验回填时间、授权、结果。
- **I-R5** 提交前观察不入史（详见 §4.2 后半）。

三条时间量按用途分开，不许互相顶替：`seq` 定序（唯一权威）、`at` 只做展示、外部世界的时间戳一律不采纳。

**非目标**：编排框架、统计选优/PASS、云端/多用户、T2 WASM、签名、MCP、真实出网。

---

## 2. 本轮砍掉了什么（相对初版设计）

| 砍掉 | 理由 | 代价 |
|---|---|---|
| 拆 7 个 package | 单包 + 文件前缀够用；省 2–3 天测试搬迁 | 边界靠约定，等文件数真的痛了再拆 |
| `plan` + `decision` 两条记录 | 合并成 `call`（授权结论在记录里），少一种记录、少一次写盘 | 少一个「先计划后授权」的独立时间点；审计仍成立（`result.seq > call.seq`） |
| T1 的 predicate / loop | v0.7 只做顺序 graph + ref；两条原语 v0.8 再加 | 表达力暂时弱，但组合已可用 |
| model planner 实现 | 只留接口；v0.7 = scripted + human | 没有开箱模型，但 runtime 是真的 |
| GC 自动策略、run 分页优化、搜索/回滚 UI | 手动 `gc` 命令 + 简单分页；其余延后 | 大规模历史需要手动维护 |
| 940 行设计文档 | 本文替代 | 细节以代码与测试为准 |

里程碑从 7 个减到 4 个，估时 11.5 周 → **7.5 周**。

---

## 3. 数据模型 v3

### 3.1 信封

```go
type Record struct {                 // 嵌入每种记录
    V     int    `json:"v"`          // 3
    Kind  string `json:"kind"`
    Seq   uint64 `json:"seq"`        // 1..N，actor 内分配
    At    int64  `json:"at"`         // 只做展示，不参与任何判定
    Prev  string `json:"prev"`       // 上一条原始行的 sha256；首条 ""
    Run   string `json:"run,omitempty"`
    Step  int    `json:"step,omitempty"`
}
```

`At` 不参与关联（现状按秒关联已实测串帧）。`Prev` 覆盖上一条**原始行字节**，改任何字段都会断链。

### 3.2 八种记录

| kind | 作用 | 关键字段 |
|---|---|---|
| `call` | 一次能力调用，permit 与 deny 同型 | `call_id`, `user_id`, `capability`, `manifest`, `paths`, `effect`, `rule_id`, `grant_id`, `detail` |
| `frame` | 世界差分帧；`call_id` 指回产生它的调用 | `id`, `parent`, `origin`, `instruction`, `forward`, `backward`, `call_id` |
| `run.start` | 一次运行的开始 | `run_id`, `task`, `planner`, `budget`, `base_frame`, `grants`, `base_run`/`swap_step` |
| `run.end` | 终止 | `run_id`, `status`, `reason`, `final_frame`, `steps` |
| `grant` | 授权（含配额） | `grant_id`, `user_id`, `capability`, `manifest`, `paths`, `max_uses`, `issued_by`, `issued_at`, `expires_at`, `revoked_at` |
| `effect` | T3 效应 | `call_id`, `template`, `channel`, `target`, `auth_ref`, `rule_id`, `permit`, `scope` |
| `conclusion` | 实验结论 | `run_id`, `claim`, `diff`, `attribution`, `schedule` |

一条 `frame` 必须能回指一个 `call_id`（编辑帧除外：编辑本身就是一次 `write` 调用）。**deny 没有 frame**，因为它没有改变任何文件；它进历史是因为它改变了下一次决策的输入。

**配额不存。** `max_uses` 是上限，已用量由折叠 call 日志得出（`Σ permit`）。存计数器会与花掉它的调用分歧，届时无从判断谁对。

### 3.3 ID 与顺序

| 对象 | 规则 |
|---|---|
| `run_id` | `run-<run.start 的 seq>`（无时钟依赖，天然唯一） |
| `call_id` | `<run_id>-s<step>` |
| `step` | run 内从 1 递增；组合子步骤用 `node_path`（如 `3/2/1`）表达 |
| `frame.id` | `H(parent, run, step, files)` / `H(parent, run, step, instruction, forward, backward)`（v3 把 run/step 纳入承诺） |
| `frame.parent` | 上一条 **frame** 的 id（不是上一条记录） |
| `grant_id` | `g-<grant 的 seq>` |
| `prefix_hash` | 到 swap 点为止的日志链哈希，配对指纹 |

### 3.4 校验（Verify）

在现有 9 项之外加 4 项（少而硬）：

| 码 | 判据 |
|---|---|
| `seq_gap` | 连续递增（已在加载时强制） |
| `chain_break` | `prev` 等于上一条原始行哈希（已在加载时强制） |
| `orphan_result` | 每条 `result` 都有更早的 `call` 引用同一 `call_id` |
| `effect_without_permit` | 每条 `effect` 都有 permit 的 `call` |
| `frame_without_call` | 每条带 `call_id` 的 `frame` 都能找到 `status=ok` 的 `result`（§4.3） |
| `should_have_been_observed` | 只读调用的 `result` 不携带 `frame`（§4.3） |

校验只读、不执行、不修复。**加载即校验**：断链/跳号直接 `ErrBadRecord` 拒绝启动，胜过事后 Verify。

### 3.5 v2 → v3：硬断

不做 in-place 迁移：v2 的 run 是批次汇总，转成 v3 只能发明历史（违反 I-R4）。提供 `reassay export -from <v2root>` 导出文件与 run 摘要；新状态根用 `import-files` 写入一条 seed 帧。v3 二进制打开 v2 根 → `ErrFormat` + 提示。

存储布局不变：`format.json` / `journal.jsonl` / `objects/` / `registry.json` / `settings.json` / `server.json`（token，0600）。

---

## 4. 执行模型

### 4.1 Invocation

```go
type Invocation struct {
    Origin string   // ui | script | model | worker
    Actor  string   // human | model
    Thread string   // run id
    Caps   []string // 沿调用链传递；子 ⊆ 父
    Object string   // 路径 / manifest id
    Action string   // read | write | edit | control.* | emit_external
    Params string   // args blob id
    Pin    string   // 编辑用：提交时 head
}
```

### 4.2 调用时序

```
planner.Next(trace) → call{capability, args, instruction}
  → 解析 manifest（registry）
  → 授权（纯函数，输出 rule_id）
  → 写 call（含 effect=permit/deny）
  → actor 释放；executor 执行
  → 写 frame（仅当世界真的变了）
```

`call` 先于执行落盘，理由只有一个：**执行可能崩溃，授权结论必须先落盘**。这是 ReAssay 与 Temporal 的实质差别——Temporal 有服务端内存存中间态，`ActivityTaskStarted` 直到活动关闭才入史；ReAssay 没有内存态可依，journal 是唯一载体，所以必须落盘，否则重启后无法区分「没做」与「做了一半」。

**只记一次，不拆 result。** 执行成功与否写回同一条记录的下游（frame 有无、detail 内容），不另立一种记录：拆开会多一次 fsync、多一种记录、多一个 `orphan_result` 校验，而它换来的中间态在 v0.7 里没有消费者。

### 4.3 三层区分：意图 / 调用 / 已提交指令

「指令调用」与「真正落入 `forward`/`backward` 的指令」不是一回事。三层：

| 层 | 是什么 | 载体 | 可回退 |
|---|---|---|---|
| 意图 | planner 说要做什么 | 无（内存里的字符串） | — |
| 调用 | 已授权、已执行、已归属的运行事实 | `call` | 否 |
| 已提交指令 | 实际进入 `forward`/`backward` 的变更 | `frame` | 是，双向存储就是为它存在 |

**规则：调用成功且改变了世界，才产生 `frame`。**

| 情况 | `call.effect` | frame |
|---|---|---|
| 只读调用成功（`read`） | `permit` | 无 |
| 写调用成功但内容未变 | `permit` | 无（`nochange`） |
| 写调用确实改变了世界 | `permit` | 有，且 `Backward` 恰为 `Forward` 的逆 |
| 被拒绝 | `deny` | 无 |
| 执行失败 | `permit` + `detail` | 无 |

由此得到 **I-R5 提交前观察不入史**：

- 世界因两种事而变：① 一条已授权、成功、`before != after` 的 `call` 产出一条 `frame`；② 人工编辑帧（`origin=edit`）。
- **读取实时世界（acquire）不改变世界，也不写 `frame`**。它产生 `call` 里的 `object` 引用，不是帧。
- **`-world` 挂载只读**。外部改动不进入世界，必须先有一次显式 `import` 调用吸收。
- 不采纳外部世界的时间戳：`seq` 定序、`at` 只展示、对方系统时钟一律不采。

**崩溃窗口只有一个**：`call` 已落盘、`result` 尚未落盘之间。此时世界未变（`frame` 还没写），世界天然一致；重启后凭「`call` 无 `result`」判定 `interrupted`，不需要任何内存态。不改写、不补写（I-R4）。

`frame` 的逆校验直接复用现有 Verify：`len(Backward) == len(Forward) == 1` 且 `Backward[0] == Forward[0].Invert()`。

### 4.4 授权规则行（6 条，命中即返回）

| 序 | rule_id | 条件 | 效果 |
|---|---|---|---|
| 1 | `caps.child_le_parent` | `inv.Caps ⊄ parent.Caps` 或 `manifest.Caps ⊄ inv.Caps` | deny |
| 2 | `manifest.unavailable` | 不存在 / 墓碑 / tier 不支持 | deny |
| 3 | `veto.external` | `settings.ExternalVeto` 命中 | deny |
| 4 | `policy.growth_requires_human` | 动作 ∈ {register, grant, waive} 且非 `ui+human` | require_confirm |
| 5 | `grant.match` | capability + manifest 精确匹配 ∧ 路径在 globs 内 ∧ 时效有效 | permit |
| 6 | `default.deny` | 其余 | deny |

- `context=live`：`grant.issued_at <= now`；`context=experiment`：`<= experiment_at`（允许晚于 checkpoint，显式记 `counterfactual=true`）。
- 没有 `history` context：历史 decision 已记录，重放只读。
- `require_confirm`：不自动批准；人确认写 `confirm`，生成**新 call_id** 重试。
- 控制动作（register/grant/tombstone）同样走 call，不藏在 handler 里。
- 每个组合节点单独匹配 grant；不存在「父 grant 顺带授权子节点」。

### 4.5 run 生命周期

| 项 | 规则 |
|---|---|
| 并发 | 每状态根 **1 个 active run**；第二个 → 409 |
| 状态 | `running` / `awaiting_human` / `done` / `failed` / `denied` / `expired` / `cancelled` / `interrupted` |
| 预算 | `steps ≤ 200`、`seconds ≤ 600`，超限 → `run.end{budget_exhausted}` |
| 等待人类 | 5min 单一常量；超时 → `result{timeout}`，run 可继续接受新动作 |
| 工具超时 | fs 10s / model 120s |
| 上限 | body 1 MiB、单文件 1 MiB、输出 8 MiB、args 256 KiB；超限报错，不截断 |

### 4.6 planner

```go
type Planner interface{ Name() string; Next(ctx, Trace) (Plan, error) }
```

| planner | 状态 |
|---|---|
| `scripted` | v0.7 实现（任务文件定义动作序列） |
| `human` | v0.7 实现（Brief 输入；run 进入 `awaiting_human`） |
| `model` | 只留接口与 `settings.model`，v0.8 接 OpenAI-compatible 端点 |

`Trace` 只含 task + 每步 `{call_id, capability, instruction, out 摘要}`，不塞整个世界。指令解析是纯函数：`<capability> <path> ["text" | @blob]` 或 `@json {...}`；未知即报错，不猜。

---

## 5. registry（工具注册）

### 5.1 只做这些

| 层 | v0.7 |
|---|---|
| T0 原子 | ✅ 声明 + `impl.builtin` 闭表 |
| T1 组合 | ✅ 顺序 graph + ref（predicate/loop 延后） |
| T3 效应 | ✅ 记录 + 本地 outbox，不真实出网 |
| T2 | ❌ |

### 5.2 manifest 收窄

```go
type Manifest struct {
    ID, Tier, ContractVersion, Store string
    InheritsFrom string
    Caps         []string
    Supersedes   string
    Tombstone    bool
    Body         Body
}
type Body struct {
    Kind string        // atomic | composite | event_template | asset
    Impl string        // builtin 名
    Determinism string // pure | impure | recorded
    IO     *IOSchema
    Graph  *Graph      // nodes / edges
    Channel, Effect, Target, AuthRef, AuthConfirm string
    Params map[string]any
    Text   string      // asset
}
```

注册期 fail-closed：合并冲突、`tier` 与 `body.kind` 不符、`id@vN` 与 major 不符、`impl` 不在闭表、继承环/超深、`caps ⊄ parent`、图有环、ref 不存在、深度/节点预算超限。

### 5.3 builtin 闭表

`fs.read` / `fs.write` / `fs.edit` / `read.echo` / `read.upper` / `read.trim` / `model.call`（未配置即 deny）。用户只能新增**组合**与**数据**，不能上传实现。

### 5.4 解析

`Plan.capability` → 该能力组的 current（pre ∪ user，最高 major，未墓碑）或指定的精确 manifest → `atomic` 走 builtin，`composite` 走解释器，`event_template` 走 effect。

**与 spec 的差距**（登记，不假装）：签名不校验、两版本 shim 不做、完整授权矩阵与 MCP 未落地、统一 5min 只覆盖 human/effect、T2 不做。

---

## 6. 重放与实验

### 6.1 三种模式

| 模式 | 执行工具 | 授权 | 用途 |
|---|---|---|---|
| `replay` | 否 | 否 | time travel、审计 |
| `reproduce` | 仅 pure 的 transform 相 | 否 | 可复现性自检 |
| `counterfactual` | 从 swap 点起 | 是（experiment context） | 反事实回测 |

一次 builtin 调用分两相：**resolve**（路径→blob，需授权，读世界）+ **transform**（纯函数）。`reproduce` 只重跑 transform，输入是记录的 `In` blob，因此不触发能力、不读实时文件系统。

### 6.2 配对条件（任一不满足 → `not_paired`）

同 task blob；`base_run` 已 done；swap step 是 `invoke`；能力组相同、manifest 不同；budget 相同；变体有 experiment grant；`prefix_hash` 可重算。

### 6.3 算法（不复制前缀）

```
prefix_hash = 到 base run step k-1 的链哈希
world_k     = 投影到 step<k 的最后一个 frame
新 run.start{base_run, swap_step:k, grants, budget}
不写 step<k 的记录；trace 视图按 base 前缀 + 本 run 拼接
step k 起用 variant 执行，args 取 base 同 step
终止 → conclusion{claim:"attribution", prefix_hash}
```

### 6.4 divergence（够用即可）

`prefix_mismatch` / `missing_pin` / `output_mismatch` / `world_drift` / `status_mismatch` / `trace_length` / `effect_mismatch`。

### 6.5 纪律（不变）

`claim` 只许 `attribution`，`selection` 直接拒绝；`reproducibility` 四态（verified / prefix_verified / diverged / not_claimed）；前缀不可复现 → 不归因；报告必给 `base_run / swap_step / variant / prefix_hash / budget / grant_id`。

---

## 7. API（最小集）

`Authorization: Bearer <token>`；UI 用 `POST /ui/session` 种 HttpOnly cookie；写请求同源校验。

| 方法 | 路径 |
|---|---|
| GET | `/v1/health` · `/v1/capabilities` · `/v1/grants` |
| POST | `/v1/capabilities` · `/v1/capabilities/{id}/tombstone` · `/v1/grants` · `/v1/grants/{id}/revoke` |
| POST | `/v1/runs` · `/v1/runs/{id}/actions` · `/v1/runs/{id}/cancel` · `/v1/experiments` · `/v1/verify` |
| GET | `/v1/runs` · `/v1/runs/{id}` · `/v1/runs/{id}/trace` · `/v1/experiments/{id}` · `/v1/frames/{id}` · `/v1/frames/{id}/files/{path}` |

删除：`/v1/backtests`、`/v1/variants`、`/v1/snapshots`。

---

## 8. UI（只做四件）

1. **真实文本 diff**：步进面板显示 before/after 文本，不只 blob id。
2. **时间线按 run/step 分组**，可折叠子步骤，简单分页。
3. **swap 入口**：在 result 行上换同能力其它版本。
4. **Brief 接 human planner**：输入即真跑；未配置模型明示。

删除：fixtures、`index.html`、常驻 stubs 栏、假 Eval/Approvals。

---

## 9. 文件与删除

不拆 package。新增文件按层前缀：`exec_*.go`、`run_*.go`、`record_*.go`、`planner_*.go`。

**删除**：`variants.go`、`fixtures.go`、`static/index.html`、`H5Redact`、`Report.Summary`、`joinKeys`、`ErrNotReplay`、`SeedDemoGrants`、`Level` 判定（改 `rule_id`）。

**改**：`World.Current()` 在 `-world` 模式下不再作为「世界当前状态」使用（I-R5）；只读挂载仅供 `import` 调用读取，读取结果经一条 `frame` 才进入世界。

预计生产代码 4.1k → **5.5k 左右**（比初版估的 7k 少 20%）。

---

## 10. 里程碑

| # | 范围 | 出口判据 | 估时 |
|---|---|---|---|
| **M1** 模型与写路径 | v3 信封（seq/prev/链）、actor 接管、大小上限、删秒级关联、grant 不回填 | 全量测试绿；断链/跳号拒绝启动；无按 `At` 关联 | **已完成**（ID 规则随 M2 落地） |
| **M2** 调用与 run | `call`/`result`、executor、scripted/human planner、`reassay run`、replay 一条 run | 5 步 run 可跑；replay 逐字节一致；重放不调用 builtin | 2 周 |
| **M3** registry 接管 | manifest、builtin 表、resolve、6 条规则行、顺序 T1 | backtest 走 registry；未知 manifest deny；子 caps 不超父 | 2 周 |
| **M4** 实验与收口 | swap、trace diff、报告、文本 diff、verify/gc | 第 3 步换版本得到 2 处差异；`reassay verify` 全绿 | 1.5 周 |

**第一批提交**（按序，每步绿）：

1. ✅ `feat(kernel): seq + hash chain in v3 journal`（`FormatVersion=3`，`Append` 注入 seq/prev，加载即校验；3 条新测试）
2. ✅ `refactor(app): every append goes through the actor`（run/conclusion/emission/confirm/registry 提交均走 `mutate`；`TestRunRecordsGoThroughTheActor`）
3. ✅ `fix(app): evidence by ids`（删授权行、结论按 run→checkpoint 归位、执行证据只认 frame id）；✅ `fix(http): unify size limits`（1 MiB，见 §4.5）；✅ `fix(seed): stop backdating grants`（`IssuedAt == checkpointAt`；`TestSeedGrantsAreNotBackdated`）
4. ✅ `fix(world): -world mount is read-only`（I-R5：`World.Current()` 只返回已提交世界；磁盘经 `ImportSource` 只在**首个**帧时进入历史；`TestCommittedWorldIgnoresDisk`、`TestStartupIssuesNoGrantsForAMount`）
5. ✅ `feat(exec): one door for every capability call`（`exec.go`：resolve → authorize → commit call → execute → commit frame；deny 同样入账；配额从 call 折叠推导，不存计数器；`edit` 改为一次 `write@1` 调用）
6. 下一步：组合原子能力的语法（T1 顺序 graph），随后自举

---

## 11. 测试（先加这些）

- `TestJournalSeqIsContiguousAndChained` ✅
- `TestJournalRejectsTamperedLine` ✅
- `TestJournalRejectsSeqGap` ✅
- `TestAllWritesGoThroughActor`
- `TestEvidenceIsKeyedByIDs`（同秒三帧不串）
- `TestStartupDoesNotIssueGrants`
- `TestReplayNeverCallsBuiltin`
- `TestCounterfactualSwapsExactlyOneCapability`
- `TestPrefixMismatchProducesNoAttribution`
- `TestReadOnlyCallProducesNoFrame`（I-R5：只读调用不写 `frame`）
- `TestExternalWorldChangeDoesNotEnterHistory`（I-R5：`-world` 外部改动不进世界）
- `TestCrashedCallHasNoResult`（§4.3：崩溃窗口只有一条 `call`，世界未变）
- `TestCompositeChildCapsCannotExceedParent`

不追覆盖率；不为私有函数写空断言；model 用 httptest，不出网。

---

## 12. 风险

| 风险 | 缓解 |
|---|---|
| 缩范围后表达力不足（无 predicate/loop） | 顺序组合已能跑真实任务；v0.8 再加两条原语 |
| 无模型，"agent" 被质疑 | 明确 v0.7 = runtime（scripted/human）；模型是 v0.8 的 adapter |
| 单 active run 限制 | v1 明确 409；按 run 分区是 v2 |
| 历史增长（每次编辑一个 blob） | M4 手动 `gc`；自动策略等真实痛点 |
| v3 硬断导致旧状态不可用 | `export` 先跑；v0.6 二进制仍可读旧根 |

---

## 13. 待定（不阻塞 M1）

1. model adapter 协议与密钥来源（v0.8）。
2. `predicate` / `loop` 的取舍（v0.8 看真实任务需要）。

~~`-world` 挂载是否只读~~ → **已定：只读（I-R5）**。外部改动不进入世界；要吸收必须有一次显式 `import` 调用。`-smoke` 的 world-drift 用例随之改写为「外部改动不改变已提交世界」。

---

## 附：与 spec 的对应

| spec | 本文 |
|---|---|
| §4.1 T0 / §5.1 | 5.1–5.3 |
| §4.2 T1 / §5.2 | 5.1（顺序 graph + ref）、5.2 |
| §4.3 T2 | 不做 |
| §4.4 T3 / §5.4 | 3.2 `effect` + 6.1 重放语义 |
| §4.4.2 授权矩阵 | 4.4（6 条规则行，`rule_id` 取代 `Level`） |
| §5.5 / §5.6 actor | 4.2 / 4.4 |
| §5.7 A/B 权衡 | 4.4（5min 仅 human/effect） |
| §5.8 / §5.9 校验 | 3.4 |
| §6 版本 | 5.2（无 shim/签名） |
| §9.2 P2/P3 | 1（子集解禁，已在 spec 记录） |
