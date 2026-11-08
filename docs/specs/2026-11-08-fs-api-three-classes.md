# FS API 三类边界（设计草案）

状态：**执行中**（第一切片）　日期：2026-11-08　作用域：`go/` 唯一主干
上游：`docs/00-product.md`（定位）、`docs/01-requirements.md`（判据）、`docs/03-kernel.md`（现状真值）

## 1. 意图与为什么

产品是**外部 agent 工作的平台 + 实验内核**。agent 不内置在本仓库；它通过 fs API 操作世界。内核消费历史，做 AB 实验、回测、历史回放、按逻辑时刻产出 snapshot。

当前代码把三类东西混在同一个 `Capability` / `Registry` 里：内部可逆指令、只读时间旅行、外部实体（`exec` 硬编码，T3 的注册与身份字段沉睡）。改代码前先把边界立起来，再谈能力。

## 2. 目标 / 非目标 / 反目标

**目标**
1. 代码里显式三类：`internal`（内部注册指令）、`query`（timetravel 只读投影）、`external`（注册外部实体）。
2. `internal` 必须可逆：注册时缺逆元即失败；帧同时维护 `forward` / `backward`；`Admit` 只收 `internal`。
3. `query` 只读：任意 `seq` / 帧 → snapshot；不写 journal、不授权、不产生帧。
4. `external` 必须带注册 + 身份字段（`auth_ref` / `channel`）；形式化记录，不代发真实网络请求。
5. 删掉不属于这三类的代码。

**非目标**
- 不实现 `model.call` / `tool.fetch` 的真实请求；不实现 planner。
- 不做持久分叉树、不做统计选优。
- 不改 `/v1` 线格式版本策略。

**反目标**（技术上做成了也算失败）
- 把 timetravel 做成一条写指令（`checkout` 污染父线历史）。
- 给外部实体开真实网络，或让 `Admit` 接受外部实体名。
- 为「以后可能用」保留组合 / plan / T2 沙箱骨架。

## 3. 约束

- H1 证据独立于执行；H2 无 grant 即拒绝；H3 写必须指认 `Base`；H6 五类内核语义无绕过；H7 父线不改写。
- 单 package、纯标准库、无构建步骤；`bash go/quality.sh` 是唯一全量入口。
- 内部指令文法不变：`<prefix> <path> [args] [@key=value] [@manifest=<id>]`。

## 4. 方案

**选定：三类在类型上显式，先删后立。**

- `Capability` 增加 `Class`（`internal` / `external`）；`query` 不是 `Capability`，是 `Server` 的只读方法组（`WorldAt(seq)` / `FilesAt(seq)`），因为它不参与指令解析与授权。
- `Admit` 只解析 `internal`；`external` 有独立注册入口，必须带 `auth_ref`。
- 删减与边界同一批做：先删没有消费者的抽象，再让编译器和测试逼出新边界。

**为什么不是另外两条**
- 只删不重构：删完仍是混在一起的 `Capability`，下次还会长回来。
- 只加不改：保留 `exec` 特判和 T3 双轨，外部实体会有两套语义。

## 5. 删减清单（候选，实施时逐项核对调用点）

> **执行修订（2026-11-08）**：第 1 项（组合 / plan）已完成——`Emit` 复合入口删除，T3 只走 `EmitTemplate`；`Node` / `Loop` / `Pred` / `RunComposite` / `authGate` 及对应测试删除。#2 也已删。

| # | 候选 | 依据 | 判断 |
|---|---|---|---|
| 1 | `registry_skel.go` 的组合 / plan 机制：`Node` / `Loop` / `Pred`、`RunComposite`、`Graph` 分支及相关测试 | ROADMAP 2026-11-08 已裁定「组合 / plan 不做」；只剩 T3 发射在用 | **删**；T3 的 `Emit` / `auth_ref` / `channel` 保留，作为外部实体的注册与身份核验种子 |
| 2 | `brief.go` 的 `/ui/brief/model` 与 `renderBriefModel` | 页面自己写着 Delegation is not wired in this build；没有 agent 后端 | **删**；Brief 的只读视图保留 |
| 3 | `backtest.go` 里的 `Variant` / `LookupVariant` / `SeedDemoGrants` | 唯一在跑的闭环 `/v1/backtests` 依赖 | **保留**，等闭环是否退役再判 |
| 4 | `H5Redact` / `Stub` | `/v1/health` 显式声明 H5 未实现，是可见的诚实标记 | **保留**，删了等于假装做了 |
| 5 | `exec` 的硬编码 `External: true` 路径 | 外部实体需要统一注册 + 身份字段 | **改造**，不直接删 |
| 6 | `registry.json` 用户 manifest | 外部实体注册面 | **保留** |

## 6. 第一切片（批准后按 plan 拆成可勾步骤）

1. ✅ 删第 5 节 #1、#2；`go test ./...` 绿。
2. ✅ `Capability.Class` 落地；外部实体缺 `AuthRef` 启动失败；`Admit` 拒绝非 `internal` 仍待下一步（`exec` 目前仍需指令入口）。
3. ✅ 只读 `GET /v1/at/{seq}`：返回该逻辑时刻的文件表；测试断言 journal 长度不变。
4. ✅ `exec` 声明 `AuthRef: local:exec`；`GET /v1/externals` 列出注册外部实体；缺身份启动失败。
5. 全量质量门 + `-smoke`。

## 7. 留白（不在这份里定）

- 外部实体身份核验的具体形式（本地 ID / did:key / 签名）——先沿用 T3 的 `auth_ref` 字符串，不发明密码学。
- `snapshot` 的导出路由与文件格式。
- H5 机密带与读取鉴权。
