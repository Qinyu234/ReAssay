# 实体与交互

更新 2026-11-16。**本文是实体意义与交互的唯一权威**；术语禁词见 [`reference-es.md`](reference-es.md) §0，消歧见 [`01-prd.md`](01-prd.md)，排序见 [`02-priority.md`](../02-priority.md)，机制见 [`contract.md`](../contract.md)。

## 三层与底层事实（已分化）

实体按 **Event store / Projection / Command path** 归位。三条底层事实见 [`contract.md`](../contract.md) §2：**不起 `world` 名**——受保护内容＝gitignore 形面下的 FS+SQL 混合结构。

一句话：**受保护内容只有 `(path, bytes)`（及 SQL）；真相只有 event store；其余都是 projection。** 快照可丢；读入链为 observation；stored event 落 `(forward, inverse)`；`undo`＝追加补偿。

## 实体（不增不减，面单调）

| 实体 | 是什么 | 不是什么 | 写它 | 读它 |
|---|---|---|---|---|
| **FS+SQL 受保护内容** `FsWorkspace` | `(path, bytes)` 全集；隐藏集在状态根外 | **`world` 抽象**；磁盘镜像品牌 | stored event 的 `apply` | 读路径、`verify`、影子合并 |
| **Event store** `Monitor` | append-only 流 | 数据库；可改文件 | `Engine` | `verify`、`timetravel`、`records` |
| **stored event**（类型名过渡：`Command`） | 11 种原子，成对 forward/inverse | 标准 Command；observation | `Engine::execute` | 回放、`undo` |
| **observation** | 有界观察；不构成 FS+SQL 真相（[`0047`](../adr/0047-equivalence-and-observation.md)） | 标准 Event | `Engine::event`、`log_read` | 取证 / 重放输入 |
| **拒绝** `denial` | 入口拒绝入链 | 静默丢弃 | `deny()` | `verify` 计数 |
| **plan** | 语法匹配表 | 执行结果 | `plan::compile` | 取证 |
| **PlanMap** | `plan_id → call id` | seq 区间 | `run_planned` | join |
| **原子调用** `AtomCall` | 一条 stored event + `τ` + 逆元 | 脚本行 | 分解器 | 调度器 |
| **τ** | 声明瞬时 | 执行时刻 | 分解器 | `order()` |
| **调度** `order()` | 按 τ 与可交换性分层 | 执行器 | — | 未来并发 |
| **Kernel** | 服务表 / 门 / HLC / 危险授权 | 受保护内容；另一条链 | `Engine` | — |
| **影子**（T0b） | 受保护内容的副本，外部命令在此跑 | 真相本身 | 合并前临时 | 合并且 |
| **VCS 状态**（T0b） | `<state>/vcs/` | 受保护内容 | git | git |
| **预替换** | 换成已注册原子 | 交互审批 | `kernel::compilers` | 执行 |
| **危险授权** | 不可逆五步 | T0b 准入 | `kernel::danger` | — |

## 入口身份检查（不再是权限来源）

[`0044`](../adr/0044-registration-is-a-role.md) 的四角色 / `Rights` 退化为**入口身份检查**（防伪造来源）：只答「这条操作能否由当前 `V` 判定」，不再答「组件属于什么、注册条件是什么」。权限由 `can(op,V)` 定，不由角色定。

| 角色 | 能写受保护内容 | 能产 stored event | 能发 observation | 谁 |
|---|---|---|---|---|
| **Kernel** | 否 | 否 | 是 | 内核自身，唯一 |
| **Primitive** | **是** | 是 | 是 | `fs`、`sql` |
| **Adapter** | 否 | 是 | 是 | `compiler.{rust,go,py,ts}`；以后 git/cargo |
| **Endpoint** | 否 | 否 | 是 | `emitter`、`listener` |

**适配器永远拿不到写权**：它把外部动作换成 `fs.*` 指令，真正写受保护内容的是原语。上表是入口身份检查，不是权限表。

## 术语消歧

只借结构，不借名词。

| 词 | 仓内义 | 标准 / 旧义 |
|---|---|---|
| `event` | 有界观察（[`0047`](../adr/0047-equivalence-and-observation.md)）；四类混装，非「不可逆外效应」 | 标准 ES Event＝已发生的状态变更事实 |
| `instruction` | 与 `Command` 是同一物的两面（记录 kind / 类型名），带 forward/inverse，≈ 标准 Event + 显式逆元 | 标准 ES Event |
| `MCP 请求面（旧义）` | 收敛为**请求 / 工具面**（[`0022`](../adr/0022-light-mcp.md)） | 五义作废；不再指「模型返回后处理」 |
| `MCP（用户新义）＝CommandCompiler` | 模型返回后处理的既有词 | 顶替上列旧义 |

**三段论**（用户口径）：`model server` / `context worker` / MCP（用户新义）＝ `CommandCompiler`；请求/工具面另称 MCP 请求面；PI 可能参考。三段是 [`Bus`](../adr/0030-kernel-meta-registry.md) 的 `Endpoint` 标签（`ModelServer` / `ContextCompiler` / `CommandCompiler`，不占服务表），**不是注册项**。接缝 `emits/records` 形状表：[`seam-three-blocks.md`](seam-three-blocks.md)。

## 比较与回退

| 物 | 定位 |
|---|---|
| `trial::snapshot` / `checkpoint` | 比较与回退**支点**，不是数据源；快照可丢，真相仍 append-only log（[`12`](12-evaluation-criteria.md)、[`0032`](../adr/0032-reuse-boundaries-yolofs-wal-snapshot-sandbox.md)） |
| `trial::first_difference` | 比较 `BTreeMap<String, Vec<u8>>` 的 `Option<&Vec<u8>>`，取字典序首个差异；输出「路径 + 两侧存在性」，无分数字段 |
| `verify` | 重建受保护内容 == 盘上快照，严格相等不是包含 |

**投影是观察物，不是比较器**：`V` / `reassay model` 只供观察，不参与 `first_difference` / `verify` 判定。Warp 方向：不拉代码、暂不接；只留「回 `(chain, first-difference, verify matched)`，不回分数」（[`adr/0045`](../adr/0045-projection-first.md) §7）。

## 一条脚本的生命周期

```
script
  → machine::parse        逐行 → Step（bash 形面；坏行降级 Unsupported）
  → plan::compile         纯语法匹配，不碰受保护内容、不写链
  → run_planned           逐行执行；每一步先配发 call_id 给 PlanMap
  → [T0b] 预替换          外部命令 → 受控形；不合法即拒
  → Engine::execute       registry.admit → inverse(前像) → apply → 入链
  → 链                    instruction / read / denial
  → undo / verify / timetravel
```

`cd` 在 **parse 期**结算成路径前缀，不产生链记录、没有逆元。`if` 的走向**不记录**：条件是对受保护内容的纯函数，而内容在第 k 条 stored event 处可从链重建。

## T0b 插在哪

```
拦截 → 预替换 → 影子 → 合并 → 同一条链
```

外部命令的写入**不直接进受保护内容**：先在受保护内容副本里跑，再把副本与真受保护树的差异落成 `fs.*` 指令，逆元取真受保护树前像。所以「外部工具」对链而言与普通写命令没有区别——这是它值得绕一圈的唯一理由。

`git`↔`fs` 映射表只做**归属与解释**，不是执行机制（`<state>/maps/tool_fs.tsv` + schema `tool_fs_map`）。

## 不变量

1. 受保护内容不含目录、元数据、链接、点路径。
2. 每个写入受保护内容的指令必有逆元；算不出就在入口拒。
3. 链只追加；`verify` 是严格相等，不是包含。
4. 读也入链，但只记摘要。
5. plan 不承载执行结果，也不承载决策。
6. 没有逆元的操作必过五步授权；不可表示的直接在入口拒。
7. 外部进程不得直接写受保护内容。
8. 任何新动词先问 bash 有没有同名同义；没有就不要造。
9. **可逆性是约束不是目标**（「可逆性从来不是问题」；[`00-goal.md`](../00-goal.md) G2「够用即可，不以极致可逆为目标」）：可逆性只在模型内成立——子树内文件写入可逆；子树外写入、时钟、环境变量只记事件、不保证；进程与网络能关的关、关不掉的先过五步授权（[`0043`](../adr/0043-reversibility-model-boundary.md)）。

## 已停写 / 已删

- **`decision` 事件**：停写。`verify` 仍打印 `decisions=`，那是解码旧链的遗留计数器，新链恒为 0。
- **plan 的决策点**：撤回（[`0039`](../adr/0039-decision-points-in-chain.md) 修正）。
- **渲染层**：整层删除（[`0038`](../adr/0038-delete-render-layer.md)）。
- **旧指令名与旧 kind 值**：`fs.write`/`fs.edit`/… 已全部换掉，且不留别名，旧链不再解码。
