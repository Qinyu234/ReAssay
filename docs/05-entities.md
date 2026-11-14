# 实体与交互

更新 2026-11-14。**本文是实体意义与交互的唯一权威**；术语消歧见 [`01-prd.md`](01-prd.md)，功能排序见 [`02-priority.md`](02-priority.md)，决定见 [`adr/`](adr/README.md)。

写这份是因为 `plan` 被砍成匹配表、`decision` 事件停写、`AtomCall`/`τ` 上线、T0b 又改成预替换——实体之间的关系已经和 2026-11-13 的文档不一致了。

## 三条底层事实

1. **世界只有字节。** 世界＝有序的 `(相对路径, 字节)`；没有目录、没有 mode/owner/链接、没有 cwd、没有点开头路径。
2. **链只有记录。** 一条 append-only 记录流：`instruction` / `event` / `read` / `denial`。
3. **其余都是这两者的投影。** 时间旅行是「按链重建世界」，验证是「重建的世界 == 盘上的世界」，plan 是指向链的索引。

## 实体

| 实体 | 是什么 | 不是什么 | 写它 | 读它 |
|---|---|---|---|---|
| **世界** `FsWorkspace` | `(path, bytes)` 全集；隐藏集在状态根、子树外 | 磁盘镜像；目录树 | 指令的 `apply` | 读命令、`verify`、影子合并 |
| **链** `Monitor` | append-only 记录流 | 数据库；可改文件 | `Engine` | `verify`、`timetravel`、`records` |
| **指令** `Command` | 11 种原子，**成对**（forward/inverse），逆元取自前像 | 事件；可逆的任意操作 | `Engine::execute` | 回放、`undo` |
| **事件** | 外效应 / 决策 / 读证据；世界不变 | 指令 | `Engine::event`、`log_read` | 取证 |
| **拒绝** `denial` | 入口拒绝的记录 | 静默丢弃 | `deny()` | `verify` 计数 |
| **plan** | 语法匹配表 `ordinal/path/verb/argv` | 执行结果；决策点 | `plan::compile` | 表格组装、取证 |
| **PlanMap** | `plan_id → 原子 call id` 的集合 | seq 区间（乱序/插入会错） | `run_planned` | 组装时与 seq join |
| **原子调用** `AtomCall` | 一条指令 + `τ` + 物化逆元 | 脚本行；plan 步 | 分解器 | 调度器 |
| **τ** | 声明瞬时：发出 / guard 启用 / 解除阻塞 | 执行时刻 | 分解器 | `order()` |
| **调度** `order()` | 按 τ 与可交换性分层 | 执行器 | — | 未来并发执行 |
| **Kernel** | 服务表 / 门 / HLC / 危险授权 | 世界；另一条链 | `Engine` | — |
| **影子**（T0b） | 世界的一份副本，外部命令在那里跑 | 世界 | 合并前的临时物 | 合并且 |
| **VCS 状态**（T0b） | `<state>/vcs/`，git 的对象库 | 世界 | git 自己 | git 自己 |
| **预替换** | 把一步换成已注册原子；不合法就拒 | 交互式审批 | `kernel::compilers` | 执行 |
| **危险授权** | 不可逆操作的五步（人类 only） | T0b 的准入 | `kernel::danger` | — |

**读也入链**（`read/1`）：只记摘要与长度，不存字节；世界不变。

## 注册的四种角色

注册不是插件机制，是**声明**：写清你是谁、什么角色、能用哪些能力。角色唯一决定权利，不许自由搭配（[`0044`](adr/0044-registration-is-a-role.md)）。

| 角色 | 能写世界 | 能产指令 | 能发事件 | 谁 |
|---|---|---|---|---|
| **Kernel** | 否 | 否 | 是 | 内核自身，唯一 |
| **Primitive** | **是** | 是 | 是 | `fs`、`sql` |
| **Adapter** | 否 | 是 | 是 | `compiler.{rust,go,py,ts}`；以后 git/cargo |
| **Endpoint** | 否 | 否 | 是 | `emitter`、`listener` |

**适配器永远拿不到写权**：它把外部动作换成 `fs.*` 指令，真正写世界的是原语。

## 一条脚本的生命周期

```
script
  → machine::parse        逐行 → Step（bash 形面；坏行降级 Unsupported）
  → plan::compile         纯语法匹配，不碰世界、不写链
  → run_planned           逐行执行；每一步先配发 call_id 给 PlanMap
  → [T0b] 预替换          外部命令 → 受控形；不合法即拒
  → Engine::execute       registry.admit → inverse(前像) → apply → 入链
  → 链                    instruction / read / denial
  → undo / verify / timetravel
```

`cd` 在 **parse 期**结算成路径前缀，不产生链记录、没有逆元。`if` 的走向**不记录**：条件是对世界的纯函数，而世界在第 k 条指令处可从链重建。

## T0b 插在哪

```
拦截 → 预替换 → 影子 → 合并 → 同一条链
```

外部命令的写入**不直接进世界**：先在世界副本里跑，再把副本与真世界的差异落成 `fs.*` 指令，逆元取真世界前像。所以「外部工具」对链而言与普通写命令没有区别——这是它值得绕一圈的唯一理由。

`git`↔`fs` 映射表（SQL 侧）只做**归属与解释**，不是执行机制。

## 不变量

1. 世界不含目录、元数据、链接、点路径。
2. 每个改世界的指令必有逆元；算不出就在入口拒。
3. 链只追加；`verify` 是严格相等，不是包含。
4. 读也入链，但只记摘要。
5. plan 不承载执行结果，也不承载决策。
6. 没有逆元的操作必过五步授权；不可表示的直接在入口拒。
7. 外部进程不得直接写世界。
8. 任何新动词先问 bash 有没有同名同义；没有就不要造。
9. **可逆性只在模型内成立**：子树内的文件写入可逆；子树外写入、时钟、环境变量只记事件、不保证；进程与网络能关的关、关不掉的先过五步授权（[`0043`](adr/0043-reversibility-model-boundary.md)）。

## 已停写 / 已删

- **`decision` 事件**：停写。`verify` 仍打印 `decisions=`，那是解码旧链的遗留计数器，新链恒为 0。
- **plan 的决策点**：撤回（[`0039`](adr/0039-decision-points-in-chain.md) 修正）。
- **渲染层**：整层删除（[`0038`](adr/0038-delete-render-layer.md)）。
- **旧指令名与旧 kind 值**：`fs.write`/`fs.edit`/… 已全部换掉，且不留别名，旧链不再解码。
