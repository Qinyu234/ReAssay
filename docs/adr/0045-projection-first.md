# 0045 记录 → 视图 → 操作：投影先行

> **术语标注（2026-11-16）**：正文历史用词（如 world / 「世界」/「指令」/「记录→视图→操作」）保留不改。现行叙述以 [../reference-es.md](../detail/reference-es.md) §0 禁词表与标准词主栏为准；机制真相见 [../contract.md](../contract.md)。

- 状态：接受
- 日期：2026-11-15
- 相关：[`0025`](0025-append-only-log-epov.md)（EPOV）· [`0044`](0044-registration-is-a-role.md)（注册＝声明角色）· [`0017`](0017-ab-target.md)（A/B 靶心）· [`0014`](0014-two-arm-trial-slice.md) · [`0043`](0043-reversibility-model-boundary.md) · [`12`](../detail/12-evaluation-criteria.md)（A1）· [`research/warp-factories.md（v3 归档结论版）`](../research/warp-factories.md)

**分化（2026-11-15）**：本文只保留决定与验收。现行机制见 [`../contract.md`](../contract.md)，标准对照与部件接线见 [`../reference-es.md`](../detail/reference-es.md)，未决见 [`../open-questions.md`](../detail/open-questions.md)。原 §8 / §9 节号保留为指针，历史文档对它们的引用仍然有效。

## 问题

从 backtest 与 A/B test 看，缺的不是功能，是**一个视图**：kernel 每天产出的东西是完整的（世界、指令与逆元、拒绝、读、事件、tip hash），但散在 `Engine` / `machine` / `plan` / `capability` / `monitor` 里，没有一处把它们摆在一起。每加一个功能都要先在脑中重建「现在有什么」，重建结果每次不同 → 没有需求信号，只有想象。同时，前一轮把「每个组件属于什么、注册条件是什么」当作待解问题，方向错了。

## 决定

### 1. 三层抽象（用户口径，本文权威）

**决定**：以 append-only 记录为唯一真相、视图 `V = fold(chain)` 纯派生、权限由 `can(op, V)` 判定；[`ADR-0044`](0044-registration-is-a-role.md) 的 `Role`/`Rights` 退化为**入口身份检查**，不再是权限来源；注册条件不必回答「组件属于什么」。三禁仍只在 [`0017`](0017-ab-target.md) 靶心层。

定义表、推论、借 / 不借清单与术语警告见 [`../contract.md`](../contract.md) §1 与 [`../reference-es.md`](../detail/reference-es.md)。**本 ADR 仍是当前结构权威**；历史 ADR 的相关条目以本文为准。

### 2. 撤回前一轮骨架

撤回「把 `Service` 扩成 `(端点, 角色, 允许产出的封闭形状集合)` 三元组 + 六条拒绝项」——它把权限仍钉在**注册时的静态声明**上，与第 1 节冲突。本轮**不改 `Service`、不引入 trait、不新增枚举**（`0044` 第 5 条、Non-goal 5）。

### 3. `reassay model`：只读投影，字段按「能否支撑一次 `can(op,V)` 判定」裁剪

判据不是「看着直观」，是「这一字段能否让下一步操作被判定」。全部纯函数派生，不落新状态。

| 字段 | 来源 | 裁定 |
|---|---|---|
| `tip` | 最后一条 `seq` + `hash` | **保留**。按「记录是主要抽象」，**起点 seal 是 `tip`，不是 world 哈希**——两条不同链可有同一 world |
| `world` | `reconstruct_world_through` / `replay_internal_state` | **保留，但必须给 path + 内容可寻址**（或可从链重算），不能只给 `sha256` 前 16 位；否则冷启动续跑「挑第一段脚本建出的那个文件」做不到 |
| `verbs` | `surface_verbs()` / `FS_VERBS` / `registry::TOOLS` + `Command::inverse` | **保留**。注意 `inverse(&self, &FsWorkspace) -> io::Result<Self>` 依赖当前世界、返回 `Result` 而非 `Option`，须带 `V.world` 求值 |
| `denials` | `DENIAL` 行 + `query_log(from_seq,to_seq)` | **保留**。负空间是模型的一部分；也是 Warp support 违例「只报不可比、不许模拟器补全」的落点 |
| `plans` | — | **砍**。`decision` 事件已停写（见 `04b`）、`EventKind::Decision` 只剩计数、`plan.rs` 分解器未落地、τ/ordinal 无数据源。补它等于先造想象 |
| `irreversible` | `inverse` 形状 | **降级**为「无逆元动词的静态清单」，不得宣称「哪些已做过的事无法撤销」——那需要链级逐条判定，当前无此语义 |

输出两种：默认人读文本树、`--json` 给机器。两者同源，不各写一套。

### 4. 权限本轮不接运行时

`model --json` 只输出「当前 `V` 下每个 op 可判 / 不可判」，**不替换** `kernel/event.rs` 的 `emit_instruction` 门、不扩 `Engine`。等投影通过验收，再决定是否把 `can(op,V)` 接进入口。

### 5. 验收（唯一，可证伪）

**冷启动续跑**：跑一段脚本 → 杀进程 → 只留链 → 新进程渲染 `model` → **只用投影里的信息**继续下一步 → 最终世界与单进程跑到底**逐字节相同**。

仓内已有 `tests/replay_undo_equiv.rs`、`copy_workspace_at`、`verify` 严格相等，这是把已有验收提升为「投影闭环」，不是从零造。过不了，缺口是具体的（少一条读事件、逆元算错、内容不可寻址）；过了，「模型从 kernel 长出来」才不是一句感觉。

### 6. 顺序与冻结

**先投影，再分叉。** 在此之前：Warp 调研的 B（改 `0014`/`0015` 把 backtest 定为核心）**冻结**；A/B 维持战略性冻结（架构动态性过强、厂商极端变更）；三段论接缝形状、多 model/多人扩展排在投影之后——文法定不下来，并发判定（independence relation）无依据。

### 7. Warp 兼容：不拉代码，暂不接

不拉 Warp 代码：本仓 MIT（`LICENSE`），其 Terminal 为 AGPLv3、control plane 专有；且 control plane 绑 K8s/容器/真机，与单机内核结构性冲突。兼容方向只留一条——把 ReAssay 当 factory 的**验证抓手**，回 `(chain, first-difference, verify matched)`，不回分数，不碰 Scorer / router / self-improvement。**但待投影验收后再议**：当前 `mcp.rs` 是请求面，首差仍在 `trial::first_difference`（比较 `BTreeMap<String, Vec<u8>>` 的 `Option<&Vec<u8>>`），且 `verify matched` 要求严格相等——**投影是派生的观察物，不能当比较器**，否则把观察与判定混在一层。

## 后果

- 好处：需求信号从「想象」变成「投影里缺哪一格」；权限、A/B、backtest 统一到 `fold → V → can` 三层；不新增运行时面。
- 代价：`plans` 与「已发生不可逆」两格本期空着，是有意留白，不是遗漏。
- 边界：本 ADR 只定形状与裁剪，**不含实现**；`reassay model` 开工另计。
- 作废：前一轮「`Service` 三元组 + 六条拒绝项」骨架；Warp 三选一在投影落地前不适用。
- 本 ADR 为当前结构权威；下列历史 ADR 的相关条目以本文为准。

## 8. 标准抽象对照（已分化）

全文见 [`../reference-es.md`](../detail/reference-es.md) §0–§3。**第 1 节三层不是自创，是 Event Sourcing + CQRS 的标准内核；不需要自己造。只有一格没有标准**——`denial` 入链 + `can(op,V)` 本身作一等投影。最严重的一处同名反义是仓内 `Command` ≈ 标准 Event，**只借结构，不借名词**。本节原写「不借 CQRS 双模型（单机不需要）」，已按 2026-11-15 用户口径修正撤回：CQRS 的单数据存储读写模型分离是 foundational level，本仓写侧 append / 读侧 `fold` 正是该形态；依据见 [`../reference-es.md`](../detail/reference-es.md) §0。

## 9. 标准 ES 部件 ↔ 仓内组件（已分化）

全文与接线状态表见 [`../reference-es.md`](../detail/reference-es.md) §4。两处判定不变：① `stream` 边界由 compile + SQL 存关系承接，乐观并发零件（`prev_hash` 链、HLC、`order()`）已写好但**尚未接进 append / command 入口**——不是缺部件，是接线；`crates/reassay-sql/{pg,sqlite}.rs` 为用户尚在编写的代码。② 三元（events / views / commands）作**最小词汇表**够，作 ES 结构不够；差的是 stream 边界与 expected-version 两个部件，不是第四元。本节只钉命名与接线状态，不展开实现；`is_reversible`、`clock` 作 base event 等说法不作为定义保留。

## 10. 修正标注

- **0047 修正**：`event` 四类混装，不能统一定义为「不可逆外效应」；等价信息、fold/backtest 分野与时序绑定见 [`0047`](0047-equivalence-and-observation.md)。
- **0048 / 0049 补充**：本仓当前回测口径、记录形状与塌缩原子化见 [`../contract.md`](../contract.md) §3–§6；语法层 / 准入层 / 事后层重排、形式化验证分工与已知缺口见 [`../contract.md`](../contract.md) §7 与 [`../open-questions.md`](../detail/open-questions.md)。本节只钉命名与接线状态，不因补充而改写。
- **2026-11-15 口径修正（用户）**：ES → **Event Sourcing + CQRS**；撤回「不借 CQRS 双模型（单机不需要）」。§8 结论句已同步，§1 决定与 §5 验收不变。历史 ADR 正文不重写。
