# can(op, V)：一个符号，三种含义

更新 2026-11-17。**澄清条目（wiki page）**：`can(op, V)` 在文档里被当成三样东西用，混用导致它长期被误读为"已实现的机制"。本文把三者拆开、各自命名、标明状态。机制真相入口见 [`../contract.md`](../contract.md)，投影机制见 [`../adr/0045-projection-first.md`](../adr/0045-projection-first.md) §4。

## 三个含义（原本共用一个符号）

| # | 名称 | 它是什么 | 状态 | 代码对应 |
|---|---|---|---|---|
| ① | **`can(op,V)` 目标态** | 权限判定的理想形状：只看投影 `V` + 操作 `op` 就能判，因 `V` 纯函数 ⇒ 判定可重放/可 diff/可 A/B | **未实现**（目标态，非现行机制） | 无 |
| ② | **投影可判性** | `model --json` 输出的「当前 `V` 下每个 op 可判 / 不可判」 | **已实现**（F06） | `src/projection.rs`，字段 `verbs`/`denials` |
| ③ | **权限接入口** | 把判定接到 Engine 的 append 前门，替换/叠加现行门 | **明确未做**（延后） | 无；0045 §4「再决定」、features「仍延后」 |

## 现行权限判定实际上是什么

代码里没有 `can(op,V)` 函数。实际是三个互不相通的判定：

| 函数 | 看的输入 | 不看 V |
|---|---|---|
| `acl.rs::path_op_allowed(permission_id, path, op)` | 身份字符串 + 路径 + 操作 | ✅ |
| `capability.rs::Caps::allows(Capability)` | 进程启动时给的开关 | ✅ |
| `secret.rs::may_use_plaintext(caps)` | `Confidential` 开关 + root | ✅ |

三者都读**调用方现场塞进来的 `caps` / `permission_id`**（`caps` 每次调用新建，`permission_id` 来自对话消息），都不读 `V`、都不在链上 ⇒ **重放历史时无法复现当时的判定**。这正是含义①（目标态）想解决、而含义③（接入口）还没做的事。

## 为什么必须拆开

`00-goal` / `02-priority` / `contract` 把 `can(op,V)` 写成「权限由它判定」的**现行机制**（含义①当现状），但 `0045` / `features` / `decision-plan` 又说「完整 `can(op,V)` 接 Engine 仍延后」（含义③未做）。同一个符号既"是现行"又"未完成"——index 信号互相抵消，读者无法判断它到底存不存在。

拆开后的读法：
- 看到「权限＝`can(op,V)`」→ 读作**目标态**（含义①），不是现状；
- 看到「`model --json` 可判/不可判」→ 读作**已实现的投影输出**（含义②）；
- 看到「接 Engine 延后」→ 读作**含义③未做**。

## 边界

本文只澄清、不实现：不把含义①接进入口（那要用户拍板 D1/接线）、不改现行三个判定、不新增 feature、不排期。是哪个含义已在上方标清；未决的机制落在 `open-questions.md`。
