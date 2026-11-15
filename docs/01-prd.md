# PRD

更新 2026-11-15。本文只做背景 / 范围 / 术语 / gate；目标只在 [`00-goal.md`](00-goal.md)，功能排序只在 [`02-priority.md`](02-priority.md)，结构决定见 [`adr/0045-projection-first.md`](adr/0045-projection-first.md)。

## 背景

**Fast · Trial and Error · From Zero** 不变；评价见 [`12-evaluation-criteria.md`](12-evaluation-criteria.md)，取舍见 [`adr/0015-build-or-reuse.md`](adr/0015-build-or-reuse.md)。

结构＝「记录 → 视图 → 操作」三层：

| 层 | 定义 | 性质 |
|---|---|---|
| 记录 | append-only 链（`instruction` / `event` / `denial`、`seq` / `prev_hash` / `hash`） | 唯一真相 |
| 视图 | `V = fold(chain)` | 纯函数、可丢、可重算、不落自身状态 |
| 操作 | 唯一能改世界的东西 | 权限 = `can(op, V)` |

三段论：**model server / context worker / MCP（用户新义：从模型返回后处理出 session、指令等）＝仓内既有词 `CommandCompiler`**；PI 可能被参考（只借格式 / 契约，不搬包结构）。三层即 **Event Sourcing + CQRS** 标准内核（写侧 append、读侧纯派生投影），只借结构不借名词，详见 [`reference-es.md`](reference-es.md) §0。

## 范围

1. **投影先行**：先 `reassay model`（只读、纯函数派生；四字段 `tip` / `world` / `verbs` / `denials` + 无逆元动词静态清单；砍 `plans`、降级 `irreversible`）→ 再分叉。权限本轮不接 `Engine`，只输出可判 / 不可判。验收＝冷启动续跑（只用投影信息续跑，最终世界逐字节相同）。见 [`adr/0045-projection-first.md`](adr/0045-projection-first.md)。
2. **A/B 策略性冻结**：架构动态性过强、厂商持续极端变更，不是能力缺口；解封前置＝投影。A/B 解封与分叉在投影通过冷启动续跑验收前冻结（见 `adr/0045-projection-first.md`）。
3. **单机为简化条件**：单机无 model 只是当前简化条件；扩多 model / 多人 / 多平台只需账号管理 + 并发，不列为范围外。
4. **顺序**：投影 → 分叉；三段论接缝形状、多 model 扩展排在投影之后。
5. **指令面**：指令脚本＝一道 bash 形面，两臂跑同一面、不另设夹具语法。**三句判据**（仍成立）：可逆性优先 → 在此前提下还原 bash 能力 → 目前只做 FS 命令；答不出正逆配对的操作拒在入口（[`02-priority.md`](02-priority.md) T0）。**可逆性是约束不是目标**（「可逆性从来不是问题」；够用即可，不以极致可逆为目标），见 [`00-goal.md`](00-goal.md) 约束小节。
6. **Warp**：不拉代码（MIT vs AGPLv3 Terminal + 专有 control plane、local-first 结构冲突），暂不接；方向只留「回 `(chain, first-difference, verify matched)` 不回分数」。投影是观察物不是比较器。
7. **输出**：只看命令行与 log；可读面以 `records` / `verify` / `trial` 为准，不以图形界面为交付。
8. **排除**：CloudEvents 信封、Aggregate / Saga / Process Manager、读写库物理分离与消息中间件、渲染层（[`0038`](adr/0038-delete-render-layer.md)）、第二运行时（Electron / Wails / Node 壳）、评分选优闭环（评分是可适配层，预设只有账单与时间；三禁只在 [`adr/0017-ab-target.md`](adr/0017-ab-target.md) 的 A/B 靶心层）。**CQRS 读写职责分离不排除**（2026-11-15 修正，见 [`reference-es.md`](reference-es.md) §0）。

## 术语

实体意义与交互只在 [`05-entities.md`](05-entities.md)；下表**只做仓内词消歧**。标准词 ↔ 仓内词映射、借 / 不借清单与部件接线状态见 [`reference-es.md`](reference-es.md)。

| 词 | 含义 | 不是 |
|---|---|---|
| **Record / 记录** | append-only 链：`instruction` / `event` / `denial` + `seq` / `prev_hash` / `hash`；唯一真相 | 可改写快照；第二真相 |
| **`event`** | **有界观察**：记录「读到了什么」，只作重放的输入替身，**不构成世界真相**；`EventKind` 四类混装待拆（[`0047`](adr/0047-equivalence-and-observation.md)） | 标准 ES Event（已发生的状态变更事实）——语义错位；也不是「内部指令流」 |
| **`instruction`** | 带 forward / inverse，经 `Engine` 改世界；已落盘状态变更原语 | 标准 Event |
| **`Command`** | 仓内 `Command`＝`src/instruction.rs` 已落盘 FS 原语（11 变体、带 forward/inverse）≈ 标准 Event | 标准 Command＝可被拒绝、从不存储的意图；**同名反义**，引用标准词须注明所指、不得直接等同 |
| **`denial`** | 拒入也入流；负空间是模型一部分 | 静默丢弃 |
| **Projection / 视图 `V`** | `V = fold(chain)`；纯函数、可丢、可重算、不落自身状态 | 落盘状态 |
| **Operation / 操作** | 唯一能改世界的东西 | 组件静态属性 |
| **`can(op, V)`** | 权限＝判定结果；因 `V` 纯而可重放 / diff / A/B / backtest | 注册时的静态 `Rights`（[`0044`](adr/0044-registration-is-a-role.md) 退化为入口身份检查） |
| **`tip`** | 末条 `seq` + `hash`；起点 seal 是 `tip` 不是 world 哈希 | world 内容哈希 |
| **CommandCompiler** | 模型返回后处理出 session / 指令的组件；已有词（[`0029`](adr/0029-kernel-compilers-draft.md) / `bus.rs`） | 新造词；MCP 请求面 |
| **MCP（用户新义）＝ CommandCompiler** | MCP（用户新义：从模型返回后处理出 session、指令等）＝仓内既有词 CommandCompiler | 请求 / 工具面（另称「MCP 请求面」）；外部协议 Roots（[`0009`](adr/0009-subtree.md)） |
| **塌缩 fact** | 非确定性交互一步落成 world 字节，之后当作确定性事件；两臂共享同一 fact 才可比（[`contract.md`](contract.md) §5） | 可重抽的采样过程；事件流 |
| **语法层** | 让非法形状**不可表达**：`Command` 变体、`KindSet`、预替换、`world=(path,bytes)` | 运行时 denylist；自然语言禁令 |
| **准入层** | append 前、状态/历史相关的 `can(op,V)`；语法层剩余部分的判定 | 静态 `Rights` 权限表；事后检查 |
| **事后层** | 写完再查（`verify_chain`、静态扫描、prompt 禁令）；对内部产物最差，仅外部输入完整性校验必要（[`contract.md`](contract.md) §7） | 正确性判定机制 |
| **已知缺口** | 上下文绝对控制、本地推理兼容、自由 `argv`/`bash_template` 的登记处（[`open-questions.md`](open-questions.md) §E） | 已排期任务 |

**MCP 五义收敛**：仓内 MCP 曾指薄请求面（[`0022`](adr/0022-light-mcp.md)）、MCP server（[`0019`](adr/0019-event-instruction-stream.md)）、产品三块之一（[`0018`](adr/0018-agent-three-blocks.md)）、外部协议 Roots（[`0009`](adr/0009-subtree.md)）、模型返回后处理五义；MCP（用户新义：从模型返回后处理出 session、指令等）＝仓内既有词 CommandCompiler；请求/工具面另称 MCP 请求面。

### 标准词 ↔ 仓内词（已分化）

标准词映射表、借 / 不借清单、一手来源、部件接线状态与术语警告全文见 [`reference-es.md`](reference-es.md)。**只借结构不借名词**：引用标准词须附该表。最要紧的一处——仓内 `Command` 与标准 Command **同名反义**，见 [`reference-es.md`](reference-es.md) §3；引用标准词不得直接等同仓内词。

## Gate

需求 → 设计（ADR）→ 交付（[`0001`](adr/0001-three-gates.md)）。排期见 [`../ROADMAP.md`](../ROADMAP.md)。ADR 是事后决定记录，历史 ADR 正文不重写，由另一代理加标注。
