# core/ —— 设计层

这一层只回答一件事：**ReAssay 应该是什么样。**

它不回答「代码现在长什么样」——那在 [`../go/README.md`](../go/README.md)；
不回答「证明跑到哪了」——那在 [`../spec/README.md`](../spec/README.md)；
不回答「工具怎么用」——那在 [`../tools/README.md`](../tools/README.md)。

## 1 先读哪一篇

| 你想知道 | 读这个 |
|---|---|
| 产品是什么、三个视图、三个内核起点、五条原则 | [`DESIGN.md`](DESIGN.md) |
| 文件、指令、解析、逆元、链、并发 | [`FILESYSTEM.md`](FILESYSTEM.md) |
| git / cargo / docker / curl 怎么跑、怎么记 | [`TOOLS.md`](TOOLS.md) |
| 模型服务、会话、位置、Provider、用量 | [`MODELSERVER.md`](MODELSERVER.md) |
| 界面三视图、视觉规则、V1–V15 | [`UI.md`](UI.md) |
| Host / Setup / 上下文推导服务的端点 | [`API.md`](API.md) |
| 伪装根与路径规则 | [`NAMESPACE.md`](NAMESPACE.md) |

**第一次读**：`DESIGN.md` §0–§3 → `FILESYSTEM.md` §2–§4 → `MODELSERVER.md` §3 →
`UI.md` §0。大约 40 分钟。

**要改代码**：按改动面读——

- 改文件/指令/撤销：`FILESYSTEM.md` §2–§6
- 改外部程序：`TOOLS.md` §1–§6
- 改模型/会话/位置：`MODELSERVER.md` §2–§5
- 改界面：`UI.md` §1–§5
- 改接口：`API.md` §1–§5

## 2 文档契约

1. **一篇只回答一个问题。** 文件系统文档不重复模型服务的细节；模型服务文档不
   重写界面原则。
2. **设计不写现状。** 「已实现 / 未实现」只在必要处用一行标出，不铺成状态矩阵；
   完整差距在 `go/README.md` 的「结构债」。
3. **术语只在这里定一次。** 见 §4；改术语先改这里，再改文档和代码。
4. **不保留第二份副本。** 旧文档里仍然有效的细节已经并进这七篇；其余进
   `archive/`，不再维护。
5. **链接必须能点开。** `go test ./gate` 会扫所有 Markdown 相对链接。

## 3 这次整改删了什么

原来是 19 篇平铺的文档，互相重复「现状、里程碑、术语、决议」，读者无法判断
哪一篇是权威。现在收敛为 7 篇：

| 保留/重写 | 吸收了什么 |
|---|---|
| `DESIGN.md` | 根 `design.md` + 原 `DESIGN.md` 的 K1–K6 + 原 `OVERVIEW.md` 的边界 |
| `FILESYSTEM.md` | 原 `SEMANTICS.md` + `OVERVIEW.md` §3–§5 + `NAMESPACE.md` 的引用 |
| `TOOLS.md` | 原 `EFFECTS.md` + `bash` 的工具链/效果程序说明 |
| `MODELSERVER.md` | 原 `SERVICES.md` + `SETUP-API.md` 的密钥部分 + `WIRE-SPEC.md` 摘要 |
| `API.md` | 原 `HOST-API.md` + `SETUP-API.md` + `SERVICES.md` 的 contextserver 端点 |
| `UI.md` | 原 `GUI.md`，重写 Assay 为控制面 |
| `NAMESPACE.md` | 保留；只修链接 |

移出 `core/` 的：

| 文档 | 为什么 |
|---|---|
| `OVERVIEW.md` | 与 `DESIGN.md`/`FILESYSTEM.md` 重复；现状部分进 `go/README.md` |
| `LAYERS.md` | 分层判据并进 `DESIGN.md` §0；矩阵不再单独维护 |
| `COUPLING.md` | 一次性分析；代码结构债在 `go/README.md` |
| `GAPS.md`、`ASSESSMENT.md`、`NEXT.md` | 快照，过期即误导 |
| `DECISIONS.md` | 已定条目并进 `DESIGN.md`/`FILESYSTEM.md`；未决进 `DESIGN.md` §7 |
| `SERVICES.md`、`SETUP-API.md` | 并进 `MODELSERVER.md` 与 `API.md` |
| `SEMANTICS.md`、`EFFECTS.md`、`GUI.md`、`HOST-API.md` | 被 `FILESYSTEM.md`、`TOOLS.md`、`UI.md`、`API.md` 取代 |
| `WIRE-SPEC.md` | 厂商差异研究；当前必须遵守的差异表已并入 `MODELSERVER.md` §6 |
| `IGNORE.md`、`SHELL.md` | 提案/选型记录；没有进当前设计 |

旧文件在 `archive/core-2026-11-22/`，只作历史，不再维护。**不要从 archive 里
引用来支持当前设计。**

## 4 术语

改术语先改这张表，再改文档和代码；不要造同义词。

| 术语 | 英文 / 代码名 | 定义 | 不要写成 |
|---|---|---|---|
| 视图 | view | 用户态的三个界面：Edit / Brief / Assay | 模式（mode 是 URL 状态） |
| 世界 | world | 世界根下的普通文件；点开头路径不在世界里 | 工作区（仅界面语境） |
| 世界根 | world root / `-root` | 挂载到虚拟根的真实工程目录 | 项目根（歧义） |
| 指令 | instruction / `world.Op` | 一次可逆的世界改动，正逆对入链 | 操作（泛指时可用） |
| 原子指令 | atom | 解析后、执行前的最小指令单位 | 微操作 |
| 指令种类 | kind / `world.Kind` | `fs.*` / `ext.*` 的封闭词表 | op 类型 |
| Context Server | Context Server | 把用户操作解析为原子指令、再执行的文件服务；当前由 `kernel` + `filesystem` 承担 | contextserver（那是上下文推导服务） |
| 上下文推导服务 | `contextserver` | 从会话、链、世界推导 Context 的进程 | Context Server |
| 逆元 | inverse / compensation | 执行前算出的补偿指令；在粒度 `g` 上恢复 | 反操作（口语可用） |
| 补偿定律 | compensation law | `pre ⇒ apply(apply(s,op),comp) ≈_g s` | 近似、尽量还原 |
| 粒度 | granularity | `bytes` / `lines` / `paths` / `tree` | 精度 |
| 残留 | residual | 粒度外显式声明不恢复的东西 | 误差 |
| 注册表 | registry / `OpSpec` | 指令元数据与证据的唯一来源；目标形态 | 登记表 |
| 卡口 | gate | 当前 `go/cases/ops.go` 的测试期检查 | 注册表 |
| 门 | kernel / write gate | 唯一写入口；锁、组原子、先记账后改世界 | 网关（那是 host） |
| 链 | chain / `chain.jsonl` | 只追加的哈希链，记录正逆对 | 日志（会话才是日志） |
| 记录 | record | 链上的一行；含 `seq`/`pairs`/`group`/`call`/`stamp` | 事件 |
| 组 | group | 一次复合执行的分组号，撤销单位 | 批次 |
| 票号 | ticket | 文件管理器内写原子的全序编号 | 序号 |
| 屏障 | barrier | 一次调用开始前等更早的写落地 | 同步点 |
| 会话 | session | append-only 的事件日志；四个操作 new/send/append/kill | 对话、聊天记录 |
| 事件 | event | 会话里的一行 | 记录 |
| 读凭据 | read receipt | 会话里记的 `{path,digest,via,call,lines,bytes}` | 读日志 |
| 上下文 | Context | Configuration 经选择/编译后在某一轮生效的环境；Assay 的对象 | 提示词 |
| 配置 | Configuration | 持久的 Provider/Persona/Instructions/组件版本 | 设置（界面口语可用） |
| Persona | Persona | 针对特定 Provider/Model 的提示词 + 工具组合预设 | 角色卡 |
| Instructions | Instructions | Assay 的配置对象：规则、启用集与作用域；不是 17 种可执行指令的词表 | 提示词、指令表 |
| Composition | Composition | 尚未认证的组件组合 | 配置包 |
| Certified Component | Certified Component | 通过认证、允许正式注册的组件 | 已发布组件 |
| Trace | Trace | 横穿三视图的运行过程记录 | 日志 |
| Bench | Bench | 在历史/指定场景上重跑并比较配置 | 测试 |
| 位置 | seat | modelserver 内部的并发位置；health 只暴露计数，不暴露会话映射 | 座位（口语可用）、槽位 |
| 效果 | effect / `ext.effect` | 世界之外发生的状态变化，只记欠条 | 副作用 |
| 世界外效果 | external effect | 同上 | 外部影响 |
| 微服务 | microservice | 按状态主人切的独立进程 | micro server |
| 中断记号 | pending marker | `.reassay/pending.json` | 事务日志 |

## 5 权威与冲突

| 层 | 谁 | 冲突时 |
|---|---|---|
| 原始设计 | 根 [`../design.md`](../design.md) | 最高；改它要用户确认 |
| 设计规范 | 本目录八篇 | 与根文件冲突时，先改这里 |
| 实现结构 | [`../go/README.md`](../go/README.md) | 与设计冲突时，记进「结构债」，不反向改设计 |
| 证明 | [`../spec/README.md`](../spec/README.md) | 只证明已建模的部分；没建模的必须明说 |

`core/` 里没有「决议记录」这个第四层。已经定的写进规范；没定的写进
`DESIGN.md` §7。不要再用一份 `DECISIONS.md` 和规范并行。

## 6 这一层不放什么

- 不放代码结构、包依赖、行数（在 `go/README.md`）。
- 不放证明清单与 Dafny 细节（在 `spec/README.md`）。
- 不放 fuzz/mutation/检查器用法（在 `tools/README.md`）。
- 不放一次性评估、行业考察、选型过程（在 `archive/`）。
